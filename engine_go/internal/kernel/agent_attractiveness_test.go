package kernel

import (
	"testing"

	"galatea/engine/internal/adapters/storage"
	"galatea/engine/internal/kernel/systems"
)

// Fixture: agent 0 (male, perceiver index perMale) and agent 1 (female,
// observed index 2) are the only agents left; resources are kept.

func insertAgentAttr(t *testing.T, db *storage.DB, obsProto, perProto int64, attr, radius string) {
	t.Helper()
	if _, err := db.Conn.Exec(
		`INSERT INTO attractiveness_agents
		 (environment_id, observed_prototype_id, perceiver_prototype_id,
		  attractiveness_formula, radius_formula) VALUES (1, ?, ?, ?, ?)`,
		obsProto, perProto, attr, radius); err != nil {
		t.Fatal(err)
	}
}

func insertSourceAttr(t *testing.T, db *storage.DB, nutrient, perProto int64, attr, radius string) {
	t.Helper()
	if _, err := db.Conn.Exec(
		`INSERT INTO attractiveness_sources
		 (environment_id, nutrient_id, perceiver_prototype_id,
		  attractiveness_formula, radius_formula) VALUES (1, ?, ?, ?, ?)`,
		nutrient, perProto, attr, radius); err != nil {
		t.Fatal(err)
	}
}

// pairTendency builds the engine, places agent 0 at (10,10) facing the contender
// at (10+dx,10) with the given age, and returns the summed tendency of agent 0.
func pairTendency(t *testing.T, db *storage.DB, dx float64, contenderAge int) (int32, *Engine) {
	t.Helper()
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	w := e.World
	for w.Agents.Count > 2 {
		w.RemoveAgent(w.Agents.Count - 1)
	}
	w.Resources.Count = 0
	a := w.Agents
	a.PosX[0], a.PosY[0] = 10, 10
	a.PosX[1], a.PosY[1] = 10+dx, 10
	a.Age[1] = int32(contenderAge)
	a.Direction[0] = 2
	e.AgentGrid.Rebuild(a.Count, a.PosX, a.PosY)
	ctx := e.testPerceptionContext(e.substrateField, e.dynamicSubstrates)
	systems.Perceive(ctx, 0)
	var sum int32
	for d := 0; d < 8; d++ {
		sum += a.Tendencies[d]
	}
	return sum, e
}

// A dynamic attractiveness that reads the contender's age yields a different
// tendency per age (the constant evaluation with an empty env could not).
func TestAgentAttractivenessDynamicDependsOnContender(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	insertAgentAttr(t, db, protoFemaleID, protoMaleID, "ContenderAge * 2", "10")

	young, e := pairTendency(t, db, 2, 3)
	if e.agentDyn == nil {
		t.Fatal("ContenderAge formula must be classified dynamic")
	}
	old, _ := pairTendency(t, db, 2, 11)
	if young != 3 || old != 11 { // (age*2)/dist(2)
		t.Errorf("tendencies young=%d old=%d, want 3 and 11", young, old)
	}
}

// A dynamic radius is evaluated per pair and the spatial query is wide enough
// for it, even though the constant arrays only hold the default radius.
func TestAgentRadiusDynamicDependsOnContender(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	insertAgentAttr(t, db, protoFemaleID, protoMaleID, "100", "ContenderAge")

	// Far contender: radius (age 25) reaches distance 20 → 100/20 = 5.
	if got, _ := pairTendency(t, db, 20, 25); got != 5 {
		t.Errorf("radius 25 >= dist 20: tendency=%d, want 5", got)
	}
	if got, _ := pairTendency(t, db, 20, 19); got != 0 {
		t.Errorf("radius 19 < dist 20: tendency=%d, want 0", got)
	}
}

// Constant formulas keep the original arrays and single query radius.
func TestAgentAttractivenessConstantStaysPrecomputed(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	insertAgentAttr(t, db, protoFemaleID, protoMaleID, "8", "6")

	got, e := pairTendency(t, db, 2, 0)
	if e.agentDyn != nil {
		t.Fatal("constant configuration must not create dynamic pairs")
	}
	if got != 4 { // 8/2
		t.Errorf("tendency=%d, want 4", got)
	}
}

// Dynamic source attractiveness reads the resource's level.
func TestSourceAttractivenessDynamicDependsOnResource(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	insertSourceAttr(t, db, 1, protoMaleID, "DynamicElementLevel", "10")

	run := func(level int32) int32 {
		e, err := Build(db, DefaultEngineConfig(1))
		if err != nil {
			t.Fatal(err)
		}
		if e.resourceDyn == nil {
			t.Fatal("DynamicElementLevel formula must be classified dynamic")
		}
		w := e.World
		for w.Agents.Count > 1 {
			w.RemoveAgent(w.Agents.Count - 1)
		}
		a := w.Agents
		a.PosX[0], a.PosY[0] = 12, 10 // spring1 is at (10,10): dist 2.
		a.Direction[0] = 2
		w.Resources.Level[0] = level
		ctx := e.testPerceptionContext(e.substrateField, e.dynamicSubstrates)
		systems.Perceive(ctx, 0)
		var sum int32
		for d := 0; d < 8; d++ {
			sum += a.Tendencies[d]
		}
		return sum
	}
	lo, hi := run(20), run(60)
	if lo != 10 || hi != 30 { // level/dist(2)
		t.Errorf("tendencies lo=%d hi=%d, want 10 and 30", lo, hi)
	}
}
