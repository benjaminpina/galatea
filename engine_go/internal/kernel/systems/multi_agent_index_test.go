package systems

import (
	"testing"

	"galatea/engine/internal/kernel/world"
)

// Item 35: the item 33 bug (zeroIfValid compared an ABSOLUTE index into a flat
// per-agent array with a per-agent size) went unnoticed because the tests only
// used agent 0. Every test here puts the subject at index 2 and keeps agents 0
// and 1 as bystanders whose data must not change.

const subject = 2

// threeAgents returns a world with three adult agents (0, 1 and subject=2).
func threeAgents(t *testing.T) (*world.World, world.Config) {
	t.Helper()
	cfg := testCfg()
	w := world.New(cfg)
	addContAdult(w, 5, 5, world.SexMale)
	addContAdult(w, 40, 40, world.SexFemale)
	addContAdult(w, 25, 25, world.SexMale)
	if w.Agents.Count != 3 {
		t.Fatalf("expected 3 agents, got %d", w.Agents.Count)
	}
	return w, cfg
}

// TestChargeBehaviorTouchesOnlySubject covers ChargeNutrients/ChargeBehavior.
func TestChargeBehaviorTouchesOnlySubject(t *testing.T) {
	w, cfg := threeAgents(t)
	nn := cfg.NumNutrients
	costs := make([]int32, cfg.NumBehaviors*nn)
	costs[behaviorMove*nn+0] = 7
	costs[behaviorMove*nn+1] = 3
	w.Agents.Decision[subject] = behaviorMove
	ChargeNutrients(w, subject, costs)
	for i := 0; i < 3; i++ {
		for n := 0; n < nn; n++ {
			want := int32(50)
			if i == subject {
				want = 50 - costs[n]
			}
			if got := w.Agents.Reserves[i*nn+n]; got != want {
				t.Errorf("agent %d nutrient %d: reserve %d, want %d", i, n, got, want)
			}
		}
	}
	// Default cost path (no cost table): 1 per nutrient for a non-rest decision.
	w.Agents.Decision[subject] = behaviorMove
	ChargeNutrients(w, subject, nil)
	if got := w.Agents.Reserves[subject*nn]; got != 50-7-1 {
		t.Errorf("default cost: reserve %d, want %d", got, 50-7-1)
	}
	if got := w.Agents.Reserves[0]; got != 50 {
		t.Errorf("bystander reserve changed: %d", got)
	}
}

// TestUpdateAgentUsesSubjectReserves covers isStarving and atOptimalLevel.
func TestUpdateAgentUsesSubjectReserves(t *testing.T) {
	w, cfg := threeAgents(t)
	nn := cfg.NumNutrients
	// Only the subject is below its minimum.
	w.Agents.Reserves[subject*nn+1] = 0
	for i := 0; i < 3; i++ {
		UpdateAgent(w, i, 1000, []int32{1, 1}, []int32{200, 200})
	}
	for i := 0; i < 3; i++ {
		dead := w.Agents.Situation[i] == world.SituationDead
		if dead != (i == subject) {
			t.Errorf("agent %d dead=%v, want %v", i, dead, i == subject)
		}
	}
	// Optimal level spares only the subject when only it is at optimal.
	w2, _ := threeAgents(t)
	w2.Agents.Reserves[subject*nn+0] = 0
	w2.Agents.Reserves[subject*nn+1] = 0
	w2.Agents.Reserves[0] = 0 // bystander 0 starving, not optimal.
	UpdateAgent(w2, 0, 1000, []int32{1, 1}, []int32{50, 50})
	UpdateAgent(w2, 1, 1000, []int32{1, 1}, []int32{50, 50}) // at optimal: spared.
	if w2.Agents.Situation[0] != world.SituationDead {
		t.Error("agent 0 below minimum and optimum should die")
	}
	if w2.Agents.Situation[1] == world.SituationDead {
		t.Error("agent 1 at optimal level should be spared")
	}
}

// TestActFeedTouchesOnlySubject covers actFeed (reserve index idx*NN+type).
func TestActFeedTouchesOnlySubject(t *testing.T) {
	w, cfg := threeAgents(t)
	nn := cfg.NumNutrients
	addSource(w, 25, 25, 1)
	w.Agents.Reserves[subject*nn+1] = 20
	w.Agents.InteractantIdx[subject] = 0
	w.Agents.Decision[subject] = uint8(behaviorOffsetFeed + 1)
	ref := NewAgentRef(nn, cfg.NumBehaviors)
	ref.FeedingGains[1] = 9
	ref.MaxReserves[1] = 100
	Act(w, subject, ref)
	if got := w.Agents.Reserves[subject*nn+1]; got != 29 {
		t.Errorf("subject reserve %d, want 29", got)
	}
	if got := w.Agents.Reserves[1*nn+1]; got != 50 {
		t.Errorf("bystander reserve changed: %d", got)
	}
	slots := cfg.MemPerceptionSlots()
	slot := cfg.MemSlotSource(1)
	if got := w.Agents.MemoryNumInteracted[subject*slots+slot]; got != 1 {
		t.Errorf("subject interaction count %d, want 1", got)
	}
	for _, i := range []int{0, 1} {
		if got := w.Agents.MemoryNumInteracted[i*slots+slot]; got != 0 {
			t.Errorf("agent %d interaction count %d, want 0", i, got)
		}
	}
}

// TestBehaviorMemoryOfSubject covers updateBehaviorMemory.
func TestBehaviorMemoryOfSubject(t *testing.T) {
	w, cfg := threeAgents(t)
	nb := cfg.NumBehaviors
	for i := 0; i < 3; i++ {
		for b := 0; b < nb; b++ {
			w.Agents.MemoryLastBehavior[i*nb+b] = 5
		}
	}
	w.Agents.Decision[subject] = behaviorMove
	Act(w, subject, nil)
	if got := w.Agents.MemoryLastBehavior[subject*nb+behaviorMove]; got != 0 {
		t.Errorf("subject last move %d, want 0", got)
	}
	if got := w.Agents.MemoryNumBehavior[subject*nb+behaviorMove]; got != 1 {
		t.Errorf("subject move count %d, want 1", got)
	}
	if got := w.Agents.MemoryLastBehavior[subject*nb+behaviorRest]; got != 6 {
		t.Errorf("subject last rest %d, want 6", got)
	}
	for _, i := range []int{0, 1} {
		for b := 0; b < nb; b++ {
			if w.Agents.MemoryLastBehavior[i*nb+b] != 5 || w.Agents.MemoryNumBehavior[i*nb+b] != 0 {
				t.Fatalf("bystander %d behavior %d memory changed", i, b)
			}
		}
	}
}

// TestPerceptionMemoryOfSubject covers AgeMemory, updatePerceptionMemory and
// World.ResetMemory.
func TestPerceptionMemoryOfSubject(t *testing.T) {
	w, cfg := threeAgents(t)
	slots := cfg.MemPerceptionSlots()
	for i := 0; i < 3; i++ {
		for s := 0; s < slots; s++ {
			w.Agents.MemoryLastPerceived[i*slots+s] = 3
			w.Agents.MemoryLastInteracted[i*slots+s] = 4
		}
	}
	AgeMemory(w, subject)
	for i := 0; i < 3; i++ {
		wantP, wantI := int32(3), int32(4)
		if i == subject {
			wantP, wantI = 4, 5
		}
		for s := 0; s < slots; s++ {
			if got := w.Agents.MemoryLastPerceived[i*slots+s]; got != wantP {
				t.Errorf("AgeMemory agent %d slot %d: perceived %d, want %d", i, s, got, wantP)
			}
			if got := w.Agents.MemoryLastInteracted[i*slots+s]; got != wantI {
				t.Errorf("AgeMemory agent %d slot %d: interacted %d, want %d", i, s, got, wantI)
			}
		}
	}

	ctx := setupPerceptionContext(w)
	resetPerceivedThisTick(ctx, slots)
	markPerceived(ctx, 1)
	updatePerceptionMemory(ctx, subject)
	if got := w.Agents.MemoryLastPerceived[subject*slots+1]; got != 0 {
		t.Errorf("perceived slot not reset: %d", got)
	}
	if got := w.Agents.MemoryNumPerceived[subject*slots+1]; got != 1 {
		t.Errorf("perceived count %d, want 1", got)
	}
	for _, i := range []int{0, 1} {
		if w.Agents.MemoryNumPerceived[i*slots+1] != 0 || w.Agents.MemoryLastPerceived[i*slots+1] != 3 {
			t.Errorf("bystander %d perception memory changed", i)
		}
	}

	w.ResetMemory(subject)
	for s := 0; s < slots; s++ {
		if w.Agents.MemoryLastPerceived[subject*slots+s] != -1 || w.Agents.MemoryNumPerceived[subject*slots+s] != 0 {
			t.Fatalf("ResetMemory did not clear subject slot %d", s)
		}
		if w.Agents.MemoryLastPerceived[s] != 3 && s != 1 {
			t.Fatalf("ResetMemory touched agent 0 slot %d", s)
		}
	}
}

// TestResetVectorsTouchesOnlySubject covers resetVectors.
func TestResetVectorsTouchesOnlySubject(t *testing.T) {
	w, cfg := threeAgents(t)
	for i := range w.Agents.Tendencies {
		w.Agents.Tendencies[i] = 9
	}
	for i := range w.Agents.VDecision {
		w.Agents.VDecision[i] = 9
	}
	resetVectors(w.Agents, subject, cfg.NumBehaviors)
	for i := 0; i < 3; i++ {
		want := int32(9)
		if i == subject {
			want = 0
		}
		for d := 0; d < 8; d++ {
			if got := w.Agents.Tendencies[i*8+d]; got != want {
				t.Errorf("agent %d tendency %d = %d, want %d", i, d, got, want)
			}
		}
		for b := 0; b < cfg.NumBehaviors; b++ {
			if got := w.Agents.VDecision[i*cfg.NumBehaviors+b]; got != want {
				t.Errorf("agent %d vdecision %d = %d, want %d", i, b, got, want)
			}
		}
	}
}

// TestActMoveUsesSubjectTendencies covers actMove and MovementDirection.
func TestActMoveUsesSubjectTendencies(t *testing.T) {
	w, _ := threeAgents(t)
	// Agents 0 and 1 have only a west tendency; the subject only north.
	w.Agents.Tendencies[0*8+DirW] = 100
	w.Agents.Tendencies[1*8+DirW] = 100
	w.Agents.Tendencies[subject*8+DirN] = 100
	w.Agents.Direction[subject] = 2 // facing north
	if got := MovementDirection(w, subject); got != 2 {
		t.Errorf("MovementDirection = %d, want 2 (north)", got)
	}
	w.Agents.Decision[subject] = behaviorMove
	Act(w, subject, nil)
	if w.Agents.PosY[subject] >= 25 || w.Agents.PosX[subject] != 25 {
		t.Errorf("subject moved to (%v,%v), want straight north", w.Agents.PosX[subject], w.Agents.PosY[subject])
	}
}

// TestGametogenesisTouchesOnlySubject covers the gamete reserve indexing.
func TestGametogenesisTouchesOnlySubject(t *testing.T) {
	w, cfg := threeAgents(t)
	nn := cfg.NumNutrients
	Gametogenesis(w, subject, ReproductionConfig{MaxGametes: 4, GameteCosts: []int32{5, 5}})
	if got := w.Agents.GametesCount[subject]; got != 4 {
		t.Errorf("subject gametes %d, want 4", got)
	}
	for n := 0; n < nn; n++ {
		if got := w.Agents.GameteReserve[subject*nn+n]; got != 5 {
			t.Errorf("subject gamete reserve[%d] = %d, want 5", n, got)
		}
		if got := w.Agents.Reserves[subject*nn+n]; got != 30 {
			t.Errorf("subject reserve[%d] = %d, want 30", n, got)
		}
		for _, i := range []int{0, 1} {
			if w.Agents.GameteReserve[i*nn+n] != 0 || w.Agents.Reserves[i*nn+n] != 50 {
				t.Errorf("bystander %d changed (nutrient %d)", i, n)
			}
		}
	}
	if w.Agents.GametesCount[0] != 0 || w.Agents.GametesCount[1] != 0 {
		t.Error("bystander gametes changed")
	}
}

// TestSpermPackCopiesSubjectGenotype covers NewSpermPackFromAgent.
func TestSpermPackCopiesSubjectGenotype(t *testing.T) {
	w, cfg := threeAgents(t)
	gs := cfg.NumLoci * 2
	for i := 0; i < 3; i++ {
		for k := 0; k < gs; k++ {
			w.Agents.GenotypeCont[i*gs+k] = float64(i*100 + k)
			w.Agents.GenotypeDisc[i*gs+k] = int32(i*100 + k)
			w.Agents.DominanceCont[i*gs+k] = uint8(i)
			w.Agents.DominanceDisc[i*gs+k] = uint8(i)
		}
	}
	pack := world.NewSpermPackFromAgent(w.Agents, subject, cfg.NumLoci, cfg.NumNutrients, nil, 1, "x")
	for k := 0; k < gs; k++ {
		if pack.GenotypeCont[k] != float64(200+k) || pack.GenotypeDisc[k] != int32(200+k) ||
			pack.DominanceCont[k] != 2 || pack.DominanceDisc[k] != 2 {
			t.Fatalf("pack locus %d not copied from the subject: %v %v", k, pack.GenotypeCont[k], pack.GenotypeDisc[k])
		}
	}
}

// filterSetup builds three agents plus a female next to the subject, so the
// subject has a contiguous contender and mate, and a type-0 source on its cell.
func filterSetup(t *testing.T) (*world.World, world.Config, *PerceptionContext) {
	t.Helper()
	w, cfg := threeAgents(t)
	addContAdult(w, 26, 25, world.SexFemale)
	addSource(w, 25, 25, 0)
	return w, cfg, setupPerceptionContext(w)
}

func fillVD(w *world.World, cfg world.Config, idx int, v int32) {
	for b := 0; b < cfg.NumBehaviors; b++ {
		w.Agents.VDecision[idx*cfg.NumBehaviors+b] = v
	}
}

// TestApplyFiltersOnSubject covers every filter in applyFilters (not only the
// contiguity ones, which TestFiltersApplyToAllAgents covers).
func TestApplyFiltersOnSubject(t *testing.T) {
	fight := cfg0().BehaviorIdx(world.BehOffFightAttack)
	fightEsc := cfg0().BehaviorIdx(world.BehOffFightDefend)
	court := cfg0().BehaviorIdx(world.BehOffCourtDisplay)
	courtEsc := cfg0().BehaviorIdx(world.BehOffCourtEscalate)
	ovi := cfg0().BehaviorIdx(world.BehOffOviposit)
	feed0 := behaviorOffsetFeed

	newRef := func() *AgentRef {
		return &AgentRef{
			RefractoryCombat:    5,
			RefractoryCourtship: 5,
			MaxReserves:         []int32{100, 100},
			CriticalReserves:    []int32{5, 5},
		}
	}
	get := func(w *world.World, cfg world.Config, b int) int32 {
		return w.Agents.VDecision[subject*cfg.NumBehaviors+b]
	}

	t.Run("baseline keeps everything", func(t *testing.T) {
		w, cfg, ctx := filterSetup(t)
		ctx.Ref = newRef()
		fillVD(w, cfg, subject, 10)
		applyFilters(ctx, subject)
		for _, b := range []int{fight, fightEsc, court, courtEsc, feed0} {
			if got := get(w, cfg, b); got != 10 {
				t.Errorf("behavior %d = %d, want 10", b, got)
			}
		}
	})
	t.Run("feeding off at maximum reserve", func(t *testing.T) {
		w, cfg, ctx := filterSetup(t)
		ctx.Ref = newRef()
		fillVD(w, cfg, subject, 10)
		w.Agents.Reserves[subject*cfg.NumNutrients+0] = 100
		applyFilters(ctx, subject)
		if got := get(w, cfg, feed0); got != 0 {
			t.Errorf("feed0 = %d, want 0", got)
		}
	})
	t.Run("combat refractory", func(t *testing.T) {
		w, cfg, ctx := filterSetup(t)
		ctx.Ref = newRef()
		fillVD(w, cfg, subject, 10)
		w.Agents.MemoryLastBehavior[subject*cfg.NumBehaviors+cfg.BehaviorIdx(world.BehOffFightRetreat)] = 2
		applyFilters(ctx, subject)
		if get(w, cfg, fight) != 0 || get(w, cfg, fightEsc) != 0 {
			t.Error("fight not zeroed by refractory")
		}
		if get(w, cfg, court) != 10 {
			t.Error("courtship should be untouched")
		}
	})
	t.Run("courtship refractory", func(t *testing.T) {
		w, cfg, ctx := filterSetup(t)
		ctx.Ref = newRef()
		fillVD(w, cfg, subject, 10)
		w.Agents.LastCopulation[subject] = 2
		applyFilters(ctx, subject)
		if get(w, cfg, court) != 0 || get(w, cfg, courtEsc) != 0 {
			t.Error("courtship not zeroed by refractory")
		}
		if get(w, cfg, fight) != 10 {
			t.Error("fight should be untouched")
		}
	})
	t.Run("critical reserves", func(t *testing.T) {
		for _, withRef := range []bool{true, false} {
			w, cfg, ctx := filterSetup(t)
			if withRef {
				ctx.Ref = newRef()
			}
			fillVD(w, cfg, subject, 10)
			w.Agents.Reserves[subject*cfg.NumNutrients+1] = 1
			applyFilters(ctx, subject)
			for _, b := range []int{fight, fightEsc, court, courtEsc} {
				if got := get(w, cfg, b); got != 0 {
					t.Errorf("withRef=%v: behavior %d = %d, want 0", withRef, b, got)
				}
			}
		}
	})
	t.Run("escalate needs display", func(t *testing.T) {
		w, cfg, ctx := filterSetup(t)
		ctx.Ref = newRef()
		fillVD(w, cfg, subject, 10)
		w.Agents.VDecision[subject*cfg.NumBehaviors+fight] = 0
		w.Agents.VDecision[subject*cfg.NumBehaviors+court] = 0
		applyFilters(ctx, subject)
		if get(w, cfg, fightEsc) != 0 || get(w, cfg, courtEsc) != 0 {
			t.Error("escalate kept without display")
		}
	})
	t.Run("negatives clamp to zero and oviposit off for males", func(t *testing.T) {
		w, cfg, ctx := filterSetup(t)
		ctx.Ref = newRef()
		fillVD(w, cfg, subject, 10)
		w.Agents.VDecision[subject*cfg.NumBehaviors+behaviorMove] = -4
		applyFilters(ctx, subject)
		if got := get(w, cfg, behaviorMove); got != 0 {
			t.Errorf("negative weight = %d, want 0", got)
		}
		if got := get(w, cfg, ovi); got != 0 {
			t.Errorf("male oviposit = %d, want 0", got)
		}
	})
}

// cfg0 returns the test configuration (behavior indices do not depend on a world).
func cfg0() world.Config { return testCfg() }
