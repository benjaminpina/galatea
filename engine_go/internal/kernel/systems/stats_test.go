package systems

import (
	"testing"

	"galatea/engine/internal/kernel/world"
)

// Item 48: the validation harness reads EventStats. CountDecisions puts each
// decision in its own category (legacy histogram after TAgente.Actua).
func TestCountDecisionsCategories(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	decisions := []int{
		behaviorMove, behaviorRest, behaviorOffsetFeed, behaviorOffsetFeed + 1,
		cfg.BehaviorIdx(world.BehOffFightAttack),
		cfg.BehaviorIdx(world.BehOffFightDefend),
		cfg.BehaviorIdx(world.BehOffFightRetreat),
		cfg.BehaviorIdx(world.BehOffCourtDisplay),
		cfg.BehaviorIdx(world.BehOffCourtEscalate),
		cfg.BehaviorIdx(world.BehOffCourtAccept),
		cfg.BehaviorIdx(world.BehOffCourtReject),
		cfg.BehaviorIdx(world.BehOffOviposit),
		cfg.BehaviorIdx(world.BehOffDie),
	}
	for _, d := range decisions {
		idx := w.AddAgent()
		w.Agents.Decision[idx] = uint8(d)
		CountDecisions(w, idx)
	}
	s := w.Agents.Stats
	got := []int64{s.DecMove, s.DecRest, s.DecFeed, s.DecFightDisplay,
		s.DecFightEscalate, s.DecFightRetreat, s.DecCourtDisplay,
		s.DecCourtEscalate, s.DecCourtAccept, s.DecCourtReject,
		s.DecOviposit, s.DecDie}
	want := []int64{1, 1, 2, 1, 1, 1, 1, 1, 1, 1, 1, 1}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("category %d = %d, want %d", i, got[i], want[i])
		}
	}
}

// Item 48: events are counted where they happen.
func TestEventStatsCountEvents(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	a := w.Agents
	i, j := w.AddAgent(), w.AddAgent()
	a.Decision[i] = uint8(cfg.BehaviorIdx(world.BehOffFightAttack))
	initiateCombat(a, i, j, cfg.BehaviorIdx(world.BehOffFightAttack))
	if a.Stats.CombatsStarted != 1 {
		t.Fatalf("CombatsStarted = %d, want 1", a.Stats.CombatsStarted)
	}
	winCombat(a, j)
	if a.Stats.CombatWins != 1 {
		t.Fatalf("CombatWins = %d, want 1", a.Stats.CombatWins)
	}
	a.Decision[i] = uint8(cfg.BehaviorIdx(world.BehOffCourtDisplay))
	initiateCourtship(a, i, j, cfg.BehaviorIdx(world.BehOffCourtDisplay))
	if a.Stats.CourtshipsStarted != 1 {
		t.Fatalf("CourtshipsStarted = %d, want 1", a.Stats.CourtshipsStarted)
	}
	// Starvation: an immature agent at zero reserves dies and is counted.
	k := w.AddAgent()
	a.StageID[k] = 0
	UpdateAgent(w, k, 100, []int32{5, 5}, []int32{40, 40})
	if a.Stats.DeathsStarvation != 1 {
		t.Fatalf("DeathsStarvation = %d, want 1", a.Stats.DeathsStarvation)
	}
	// Old age: an adult with enough reserves and age beyond longevity.
	m := w.AddAgent()
	a.StageID[m] = -1
	a.Age[m] = 200
	for n := 0; n < cfg.NumNutrients; n++ {
		a.Reserves[m*cfg.NumNutrients+n] = 100
	}
	UpdateAgent(w, m, 100, []int32{5, 5}, []int32{40, 40})
	if a.Stats.DeathsAge != 1 {
		t.Fatalf("DeathsAge = %d, want 1", a.Stats.DeathsAge)
	}
}

// Item 48: LegacySpermRounding reproduces the legacy decay (no floor of 1), so
// a pack remainder below 0.5/rate never depletes; the default keeps the floor.
func TestLegacySpermRounding(t *testing.T) {
	legacy := ReproductionConfig{LegacySpermRounding: true}
	def := ReproductionConfig{}
	if got := legacy.spermStep(3, 0.1); got != 0 {
		t.Errorf("legacy spermStep(3, 0.1) = %d, want 0", got)
	}
	if got := def.spermStep(3, 0.1); got != 1 {
		t.Errorf("default spermStep(3, 0.1) = %d, want 1", got)
	}
	if got := legacy.spermStep(100, 0.1); got != 10 {
		t.Errorf("legacy spermStep(100, 0.1) = %d, want 10", got)
	}
	if got := legacy.spermStep(1, 5); got != 1 {
		t.Errorf("legacy spermStep(1, 5) = %d, want 1 (never above x)", got)
	}
}
