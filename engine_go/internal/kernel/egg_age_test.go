package kernel

import (
	"testing"

	"galatea/engine/internal/kernel/world"
)

// An egg must age by itself through Engine.Tick and hatch after exactly
// CyclesRequired ticks (age is never set by hand after the egg is created).
func TestEggAgesAndEclosesThroughTick(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	const cycles = 4
	if len(e.OntogenyCfg.Stages) == 0 {
		t.Skip("test database has no ontogeny stages")
	}
	st := &e.OntogenyCfg.Stages[0]
	st.CyclesRequired = cycles
	st.NutrientReqs = nil
	st.LogicCyclesReqs = true // AND with the (empty) requirements.
	st.LogicReqsConds = true
	st.LogicCond1Cond2 = true
	st.Condition1Key, st.Condition2Key = "", ""

	w := e.World
	agentsBefore := w.Agents.Count
	idx := 0
	w.Eggs.Count = 1
	w.Eggs.Age[idx] = 0
	// Carry the egg on an oviposition site so viability leaves it alone.
	site := w.Resources.Count
	w.Resources.Count++
	w.Resources.PosX[site], w.Resources.PosY[site] = 5, 5
	w.Resources.TypeID[site] = world.ResourceTypeOvipositionSite
	w.Resources.Level[site], w.Resources.MaxLevel[site] = 1, 5
	w.Eggs.CarrierAgentIdx[idx], w.Eggs.CarrierResourceIdx[idx] = -1, int32(site)
	w.Eggs.PosX[idx], w.Eggs.PosY[idx] = 5, 5
	w.Eggs.Sex[idx] = world.SexMale

	for tick := 1; tick < cycles; tick++ {
		e.Tick()
		if w.Eggs.Count != 1 {
			t.Fatalf("egg ecloded too early at tick %d", tick)
		}
		if got := w.Eggs.Age[0]; int(got) != tick {
			t.Fatalf("tick %d: egg age = %d, want %d", tick, got, tick)
		}
	}
	e.Tick()
	if w.Eggs.Count != 0 {
		t.Fatalf("egg did not eclose after %d ticks (age %d)", cycles, w.Eggs.Age[0])
	}
	if w.Agents.Count != agentsBefore+1 {
		t.Fatalf("agents = %d, want %d", w.Agents.Count, agentsBefore+1)
	}
}
