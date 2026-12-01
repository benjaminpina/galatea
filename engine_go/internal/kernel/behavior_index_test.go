package kernel

import (
	"fmt"
	"testing"

	"galatea/engine/internal/kernel/systems"
	"galatea/engine/internal/kernel/world"
)

// editorBehaviors is the contract with the editor (interactions_panel.dart,
// physiology_panel.dart, formula_variables.dart): canonical name and offset
// from fb = 2 + number of nutrients. Written out literally on purpose, so a
// change in the engine layout that is not mirrored in the editor fails here.
var editorBehaviors = []struct {
	name string
	off  int
}{
	{"Fight_Attack", 0},
	{"Fight_Defend", 1},
	{"Fight_Retreat", 2},
	{"Court_Display", 3},
	{"Court_Escalate", 4},
	{"Court_Accept", 5},
	{"Court_Reject", 6},
	{"Oviposit", 7},
	{"Egg_Survive", 8},
	{"Egg_Die", 9},
	{"Die", 10},
	{"Court_Copulate", 11},
}

// The names, the editor indices, the name→index map used for behavior_costs and
// the systems helpers must all agree.
func TestBehaviorIndexEditorContract(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	_, cfg, _, _ := builderEnv(t, db)
	fb := 2 + cfg.NumResourceTypes

	if cfg.NumBehaviors != fb+len(editorBehaviors) {
		t.Fatalf("NumBehaviors = %d, want %d", cfg.NumBehaviors, fb+len(editorBehaviors))
	}
	if len(cfg.Names.BehaviorNames) != cfg.NumBehaviors {
		t.Fatalf("len(BehaviorNames) = %d, want %d", len(cfg.Names.BehaviorNames), cfg.NumBehaviors)
	}
	for _, b := range editorBehaviors {
		idx := fb + b.off
		if got := cfg.Names.BehaviorNames[idx]; got != b.name {
			t.Errorf("BehaviorNames[%d] = %q, want %q", idx, got, b.name)
		}
		if got := behaviorNameToIndex(b.name, 0, cfg); got != idx {
			t.Errorf("behaviorNameToIndex(%q) = %d, want %d", b.name, got, idx)
		}
	}
	for n := 0; n < cfg.NumResourceTypes; n++ {
		want := "Feed_" + cfg.Names.NutrientNames[n]
		if got := cfg.Names.BehaviorNames[2+n]; got != want {
			t.Errorf("BehaviorNames[%d] = %q, want %q", 2+n, got, want)
		}
		if got := behaviorNameToIndex("Feed", n, cfg); got != 2+n {
			t.Errorf("behaviorNameToIndex(Feed, %d) = %d, want %d", n, got, 2+n)
		}
	}
	if behaviorNameToIndex("Nope", 0, cfg) != -1 {
		t.Error("unknown behavior name should map to -1")
	}
	if got := systems.EggSurviveBehaviorIdx(cfg); got != fb+8 {
		t.Errorf("EggSurviveBehaviorIdx = %d, want %d", got, fb+8)
	}
	if got := systems.EggDieBehaviorIdx(cfg); got != fb+9 {
		t.Errorf("EggDieBehaviorIdx = %d, want %d", got, fb+9)
	}
}

// Weights written at the editor index of a behavior make the agent take exactly
// that behavior (Oviposit, fight and courtship starts). Columns that are not
// regular decisions never win the roulette, even if they carry weight.
func TestBehaviorIndexDecisionFromEditorWeights(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	e, cfg, _, _ := builderEnv(t, db)
	fb := 2 + cfg.NumResourceTypes
	w := e.World
	a := w.Agents
	nb := cfg.NumBehaviors

	decide := func(weights map[int]int32) int {
		for b := 0; b < nb; b++ {
			a.VDecision[b] = 0
		}
		for b, v := range weights {
			a.VDecision[b] = v
		}
		a.Situation[0] = world.SituationRegular
		a.State[0] = world.StateUndecided
		systems.Decide(w, 0, nil)
		return int(a.Decision[0])
	}

	for _, name := range []string{"Fight_Attack", "Fight_Defend", "Court_Display", "Court_Escalate", "Oviposit"} {
		idx := behaviorNameToIndex(name, 0, cfg)
		for i := 0; i < 20; i++ {
			if got := decide(map[int]int32{idx: 100}); got != idx {
				t.Fatalf("%s: weight at editor index %d produced decision %d", name, idx, got)
			}
		}
	}
	if got := decide(map[int]int32{fb + 7: 100}); got != fb+7 || !systems.IsOvipositDecision(w, 0) {
		t.Errorf("Oviposit weight: decision %d, IsOvipositDecision=%v", got, systems.IsOvipositDecision(w, 0))
	}

	// Matrix-only columns carry weight but must never be chosen.
	for _, name := range []string{"Fight_Retreat", "Court_Accept", "Court_Reject", "Egg_Survive", "Egg_Die"} {
		idx := behaviorNameToIndex(name, 0, cfg)
		for i := 0; i < 200; i++ {
			// Rest has a small weight so the roulette is not all-zero.
			if got := decide(map[int]int32{idx: 1000, 1: 1}); got != 1 {
				t.Fatalf("%s (index %d) was chosen in the regular roulette: decision %d", name, idx, got)
			}
		}
		// With every weight at zero the uniform fallback must skip them too.
		for i := 0; i < 500; i++ {
			if got := decide(nil); !cfg.IsRegularBehavior(got) {
				t.Fatalf("uniform fallback chose non-regular behavior %d (%s)", got, cfg.Names.BehaviorNames[got])
			}
		}
	}
}

// The cost configured for a behavior by name (behavior_costs) is charged when
// the agent executes the behavior at that editor index, and only then.
func TestBehaviorIndexCostsChargedToCorrectBehavior(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	_, cfg, _, _ := builderEnv(t, db)
	names := []string{"Move", "Rest"}
	for _, b := range editorBehaviors {
		names = append(names, b.name)
	}
	// Water (nutrient id 1) cost = 10 + position for every behavior.
	for i, n := range names {
		if _, err := db.Conn.Exec(
			`INSERT INTO behavior_costs (behavior, nutrient_id, cost_formula) VALUES (?, 1, ?)`,
			n, fmt.Sprint(10+i)); err != nil {
			t.Fatal(err)
		}
	}
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	w := e.World
	a := w.Agents
	nn := cfg.NumNutrients
	for i, n := range names {
		idx := behaviorNameToIndex(n, 0, cfg)
		for r := 0; r < nn; r++ {
			a.Reserves[r] = 1000
		}
		a.Decision[0] = uint8(idx)
		systems.EvalRefValues(w, 0, e.Registry, e.Eval, e.EnvBuilder, e.agentRef)
		systems.ChargeNutrients(w, 0, e.agentRef.BehaviorCosts)
		if got, want := 1000-a.Reserves[0], int32(10+i); got != want {
			t.Errorf("%s (index %d): charged %d of Water, want %d", n, idx, got, want)
		}
	}
}

// The generic "Feed" cost of a nutrient is charged in that nutrient whichever
// source the agent feeds on (item 51). Before, only the Feed_<n> x n cell was
// set: feeding on one source charged the default cost (1) of every other
// nutrient, which silently starved agents in the validation scenarios.
func TestFeedCostAppliesToEveryFeedBehavior(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	_, cfg, _, _ := builderEnv(t, db)
	if cfg.NumNutrients < 2 || cfg.NumResourceTypes < 2 {
		t.Skip("needs at least two nutrients")
	}
	rows, err := db.Conn.Query("SELECT id FROM nutrients ORDER BY sort_order, id")
	if err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	rows.Close()
	// Nutrient 0 costs 0 and nutrient 1 costs 7; further nutrients have no row.
	for i, f := range []string{"0", "7"} {
		if _, err := db.Conn.Exec(
			`INSERT INTO behavior_costs (behavior, nutrient_id, cost_formula) VALUES ('Feed', ?, ?)`,
			ids[i], f); err != nil {
			t.Fatal(err)
		}
	}
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	w := e.World
	a := w.Agents
	nn := cfg.NumNutrients
	for src := 0; src < cfg.NumResourceTypes; src++ {
		for r := 0; r < nn; r++ {
			a.Reserves[r] = 1000
		}
		a.Decision[0] = uint8(behaviorNameToIndex("Feed", src, cfg))
		systems.EvalRefValues(w, 0, e.Registry, e.Eval, e.EnvBuilder, e.agentRef)
		systems.ChargeNutrients(w, 0, e.agentRef.BehaviorCosts)
		for n, want := range []int32{0, 7} {
			if got := 1000 - a.Reserves[n]; got != want {
				t.Errorf("feeding on source %d charged %d of nutrient %d, want %d", src, got, n, want)
			}
		}
	}
}

// Egg viability weights written by the editor (Egg_Survive / Egg_Die columns of
// the agent matrix) are the ones EvaluateEggViability reads.
func TestBehaviorIndexEggColumnsReadByEggs(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	_, cfg, _, _ := builderEnv(t, db)
	fb := 2 + cfg.NumResourceTypes
	for beh, f := range map[int]string{fb + 8: "3", fb + 9: "5"} {
		if _, err := db.Conn.Exec(
			`INSERT INTO interaction_agents
			 (observed_prototype_id, perceiver_prototype_id, behavior_index, formula)
			 VALUES (?, ?, ?, ?)`, protoMaleID, protoMaleID, beh, f); err != nil {
			t.Fatal(err)
		}
	}
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		idx  int
		want int
	}{{systems.EggSurviveBehaviorIdx(cfg), 3}, {systems.EggDieBehaviorIdx(cfg), 5}} {
		p := e.Registry.Get(systems.InteractionKeyAgent(perMale, perMale, c.idx))
		if p == nil {
			t.Fatalf("no formula compiled for egg column %d", c.idx)
		}
		v, err := e.Eval.RunProgramInt(p)
		if err != nil || v != c.want {
			t.Errorf("egg column %d = %d (err %v), want %d", c.idx, v, err, c.want)
		}
	}
}
