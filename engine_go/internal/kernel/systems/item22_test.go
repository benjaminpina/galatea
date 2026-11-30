package systems

import (
	"fmt"
	"testing"

	"galatea/engine/internal/kernel/formulas"
	"galatea/engine/internal/kernel/world"
)

// Item 22: copulation charges the Court_Copulate cost to both partners
// (legacy Copula: TerminarCortejoConCopula + CobraNutrimentos with Decision 17).
func TestCopulationChargesCopulateCost(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	male := addAdult(w, 10, world.SexMale)
	female := addAdult(w, 10.5, world.SexFemale)
	a := w.Agents
	nn := cfg.NumNutrients
	for _, i := range []int{male, female} {
		a.Reserves[i*nn] = 50
		a.Reserves[i*nn+1] = 50
		a.InteractantIdx[i] = int32(map[int]int{male: female, female: male}[i])
		a.Situation[i] = world.SituationCourtship
		a.LastOpponentAction[i] = 3
	}
	copIdx := cfg.BehaviorIdx(world.BehOffCourtCopulate)
	reg := formulas.NewRegistry()
	eval := formulas.NewEvaluator(64)
	env := formulas.NewEnvBuilder(eval, cfg)
	ref := NewAgentRef(cfg.NumNutrients, cfg.NumBehaviors)
	if err := reg.Compile(fmt.Sprintf("behavior_cost.%d.0", copIdx), "7"); err != nil {
		t.Fatal(err)
	}
	// Nutrient 1 has no formula: Court_Copulate is free by default.
	n := ResolveCourtshipDynamics(w, 30,
		ReproductionConfig{PacksTransferred: 1, MaxStoredPacks: 5},
		GeneticsConfig{NumLoci: cfg.NumLoci}, reg, eval, env, ref)
	if n != 1 {
		t.Fatalf("copulations = %d, want 1", n)
	}
	for _, i := range []int{male, female} {
		if got := a.Reserves[i*nn]; got != 43 {
			t.Errorf("agent %d nutrient 0 = %d, want 43", i, got)
		}
		if got := a.Reserves[i*nn+1]; got != 50 {
			t.Errorf("agent %d nutrient 1 = %d, want 50 (default cost 0)", i, got)
		}
	}
}

// Court_Copulate is a cost column only: never a regular decision.
func TestCopulateIsNotRegularBehavior(t *testing.T) {
	cfg := testCfg()
	if cfg.IsRegularBehavior(cfg.BehaviorIdx(world.BehOffCourtCopulate)) {
		t.Fatal("Court_Copulate must not be a regular behavior")
	}
	if got := cfg.NumBehaviors - 1; got != cfg.BehaviorIdx(world.BehOffCourtCopulate) {
		t.Fatalf("Court_Copulate must be last on the axis, last=%d", got)
	}
}

// Item 22: the winner of a combat pays the Rest cost (legacy Ganador, Decision 16).
func TestCombatWinnerChargedRestCost(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	loser := addAdult(w, 10, world.SexMale)
	winner := addAdult(w, 10.5, world.SexMale)
	a := w.Agents
	a.Situation[loser] = world.SituationCombat
	a.Situation[winner] = world.SituationCombat
	a.InteractantIdx[loser] = int32(winner)
	a.InteractantIdx[winner] = int32(loser)
	a.Decision[loser] = uint8(cfg.BehaviorIdx(world.BehOffFightRetreat))
	a.Decision[winner] = uint8(cfg.BehaviorIdx(world.BehOffFightAttack))
	Act(w, loser, nil)
	if a.Decision[winner] != behaviorRest {
		t.Fatalf("winner decision = %d, want Rest (%d)", a.Decision[winner], behaviorRest)
	}
	costs := make([]int32, cfg.NumBehaviors*cfg.NumNutrients)
	costs[behaviorRest*cfg.NumNutrients] = 4
	costs[int(cfg.BehaviorIdx(world.BehOffFightAttack))*cfg.NumNutrients] = 9
	a.Reserves[winner*cfg.NumNutrients] = 20
	ChargeNutrients(w, winner, costs)
	if got := a.Reserves[winner*cfg.NumNutrients]; got != 16 {
		t.Fatalf("winner reserve = %d, want 16 (Rest cost 4)", got)
	}
}

// Item 22: Round(Level*Rate) with banker's rounding, cap at Max, 0 -> 10.
func TestRegenerateResourcesLegacyRounding(t *testing.T) {
	w := world.New(testCfg())
	r := w.Resources
	set := func(i int, level, max int32, rate float64) {
		r.Level[i], r.MaxLevel[i], r.RegenRate[i] = level, max, rate
	}
	set(0, 99, 1000, 1.1) // 108.9 -> 109 (truncation gave 108)
	set(1, 5, 1000, 1.5)  // 7.5 -> 8 (half to even)
	set(2, 0, 100, 1.2)   // 0 -> 10
	set(3, 5, 1000, 0.1)  // 0.5 -> 0 (half to even) -> 10
	set(4, 0, 4, 1.0)     // Maximo < 10: legacy still sets 10
	r.Count = 5
	RegenerateResources(w)
	want := []int32{109, 8, 10, 10, 10}
	for i, v := range want {
		if r.Level[i] != v {
			t.Errorf("resource %d = %d, want %d", i, r.Level[i], v)
		}
	}
}
