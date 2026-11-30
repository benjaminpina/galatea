package systems

import (
	"testing"

	"galatea/engine/internal/kernel/world"
)

func TestActMoveChangesPosition(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.PosX[idx] = 25
	w.Agents.PosY[idx] = 25
	w.Agents.Direction[idx] = 2 // North
	w.Agents.Speed[idx] = 1
	w.Agents.Decision[idx] = behaviorMove

	// Set tendency: all forward (N).
	tendBase := idx * 8
	w.Agents.Tendencies[tendBase+DirN] = 100

	Act(w, idx, nil)

	// Agent should have moved north (Y decreases).
	if w.Agents.PosY[idx] >= 25 {
		t.Fatalf("expected Y < 25 after moving north, got %f", w.Agents.PosY[idx])
	}
	if w.Agents.State[idx] != world.StateActing {
		t.Fatalf("expected state=Acting, got %d", w.Agents.State[idx])
	}
}

func TestActMoveClampsToBounds(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.PosX[idx] = 0
	w.Agents.PosY[idx] = 0
	w.Agents.Direction[idx] = 1 // NW
	w.Agents.Speed[idx] = 5
	w.Agents.Decision[idx] = behaviorMove

	// Set tendency: forward (NW relative to NW facing = NW absolute).
	tendBase := idx * 8
	w.Agents.Tendencies[tendBase+DirN] = 100

	Act(w, idx, nil)

	// Should be clamped to 0.
	if w.Agents.PosX[idx] < 0 || w.Agents.PosY[idx] < 0 {
		t.Fatalf("position went negative: (%f, %f)", w.Agents.PosX[idx], w.Agents.PosY[idx])
	}
}

// feedRef builds an AgentRef with the given feeding gain and reserve max for
// nutrient 0 (the others default), for feeding tests.
func feedRef(cfg world.Config, gain0, max0 int32) *AgentRef {
	ref := NewAgentRef(cfg.NumNutrients, cfg.NumBehaviors)
	ref.FeedingGains[0] = gain0
	ref.MaxReserves[0] = max0
	return ref
}

func TestActFeedTransfersResources(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.PosX[idx] = 10
	w.Agents.PosY[idx] = 10
	w.Agents.Decision[idx] = uint8(behaviorOffsetFeed) // Feed from resource type 0.
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 20     // Current water reserve.

	// Place resource of type 0 with level 50.
	w.Resources.PosX[0] = 10
	w.Resources.PosY[0] = 10
	w.Resources.TypeID[0] = 0
	w.Resources.Level[0] = 50
	w.Resources.Count = 1

	w.Agents.InteractantIdx[idx] = 0

	// Feeding gain 5, max reserve 100 (plenty of room).
	Act(w, idx, feedRef(cfg, 5, 100))

	// Agent gains exactly the feeding gain (5 units).
	if got := w.Agents.Reserves[idx*cfg.NumNutrients+0]; got != 25 {
		t.Fatalf("expected reserve=25, got %d", got)
	}
	if w.Resources.Level[0] != 45 {
		t.Fatalf("expected resource level=45, got %d", w.Resources.Level[0])
	}
}

func TestActFeedLimitedByResourceLevel(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.Decision[idx] = uint8(behaviorOffsetFeed)
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 0

	// Resource with only 3 units left.
	w.Resources.PosX[0] = 0
	w.Resources.PosY[0] = 0
	w.Resources.TypeID[0] = 0
	w.Resources.Level[0] = 3
	w.Resources.Count = 1

	w.Agents.InteractantIdx[idx] = 0

	// Gain 10 but only 3 units available in the source.
	Act(w, idx, feedRef(cfg, 10, 100))

	// Should only take 3 (limited by resource level).
	if w.Agents.Reserves[idx*cfg.NumNutrients+0] != 3 {
		t.Fatalf("expected reserve=3, got %d", w.Agents.Reserves[idx*cfg.NumNutrients+0])
	}
	if w.Resources.Level[0] != 0 {
		t.Fatalf("expected resource level=0, got %d", w.Resources.Level[0])
	}
}

// TestActFeedCappedByReserveMax verifies feeding is capped by the room left
// below the reserve's maximum (legacy: CantTomada <= Maximos - Reserva).
func TestActFeedCappedByReserveMax(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.Decision[idx] = uint8(behaviorOffsetFeed)
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 95 // Near the cap.

	w.Resources.PosX[0] = 0
	w.Resources.PosY[0] = 0
	w.Resources.TypeID[0] = 0
	w.Resources.Level[0] = 50
	w.Resources.Count = 1
	w.Agents.InteractantIdx[idx] = 0

	// Gain 20, but max reserve is 100 and current is 95 → only 5 fits.
	Act(w, idx, feedRef(cfg, 20, 100))

	if got := w.Agents.Reserves[idx*cfg.NumNutrients+0]; got != 100 {
		t.Fatalf("expected reserve capped at 100, got %d", got)
	}
	// Only 5 units were drawn from the source.
	if w.Resources.Level[0] != 45 {
		t.Fatalf("expected source level 45 (only 5 taken), got %d", w.Resources.Level[0])
	}
}

func TestActCombatRetreat(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	// Initiator retreats.
	idx0 := w.AddAgent()
	w.Agents.Situation[idx0] = world.SituationCombat
	retreatIdx := cfg.BehaviorIdx(world.BehOffFightRetreat)
	w.Agents.Decision[idx0] = uint8(retreatIdx)

	// Opponent.
	idx1 := w.AddAgent()
	w.Agents.Situation[idx1] = world.SituationCombat
	w.Agents.InteractantIdx[idx0] = int32(idx1)
	w.Agents.InteractantIdx[idx1] = int32(idx0)

	Act(w, idx0, nil)

	// Retreater returns to regular.
	if w.Agents.Situation[idx0] != world.SituationRegular {
		t.Fatalf("retreater should be regular, got %d", w.Agents.Situation[idx0])
	}
	// Opponent wins.
	if w.Agents.Situation[idx1] != world.SituationRegular {
		t.Fatalf("winner should be regular, got %d", w.Agents.Situation[idx1])
	}
}

func TestActCourtshipReject(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx0 := w.AddAgent()
	w.Agents.Situation[idx0] = world.SituationCourtship
	courtRejectIdx := cfg.BehaviorIdx(world.BehOffCourtReject)
	w.Agents.Decision[idx0] = uint8(courtRejectIdx)

	idx1 := w.AddAgent()
	w.Agents.Situation[idx1] = world.SituationCourtship
	w.Agents.InteractantIdx[idx0] = int32(idx1)
	w.Agents.InteractantIdx[idx1] = int32(idx0)

	Act(w, idx0, nil)

	if w.Agents.Situation[idx0] != world.SituationRegular {
		t.Fatalf("rejecter should be regular, got %d", w.Agents.Situation[idx0])
	}
	if w.Agents.Situation[idx1] != world.SituationRegular {
		t.Fatalf("rejected should be regular, got %d", w.Agents.Situation[idx1])
	}
}

func TestActRest(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.PosX[idx] = 25
	w.Agents.PosY[idx] = 25
	w.Agents.Decision[idx] = behaviorRest

	Act(w, idx, nil)

	// Position unchanged.
	if w.Agents.PosX[idx] != 25 || w.Agents.PosY[idx] != 25 {
		t.Fatalf("rest should not move agent, got (%f,%f)", w.Agents.PosX[idx], w.Agents.PosY[idx])
	}
}

func TestChargeNutrientsWithCosts(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 50
	w.Agents.Reserves[idx*cfg.NumNutrients+1] = 40
	w.Agents.Decision[idx] = behaviorMove

	// Cost table: move costs 3 water, 2 sugar.
	costs := make([]int32, cfg.NumBehaviors*cfg.NumNutrients)
	costs[behaviorMove*cfg.NumNutrients+0] = 3
	costs[behaviorMove*cfg.NumNutrients+1] = 2

	ChargeNutrients(w, idx, costs)

	if w.Agents.Reserves[idx*cfg.NumNutrients+0] != 47 {
		t.Fatalf("expected water=47, got %d", w.Agents.Reserves[idx*cfg.NumNutrients+0])
	}
	if w.Agents.Reserves[idx*cfg.NumNutrients+1] != 38 {
		t.Fatalf("expected sugar=38, got %d", w.Agents.Reserves[idx*cfg.NumNutrients+1])
	}
}

func TestChargeNutrientsDefaultCost(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 10
	w.Agents.Reserves[idx*cfg.NumNutrients+1] = 10
	w.Agents.Decision[idx] = behaviorMove

	ChargeNutrients(w, idx, nil) // No cost table → default 1 per nutrient.

	if w.Agents.Reserves[idx*cfg.NumNutrients+0] != 9 {
		t.Fatalf("expected water=9, got %d", w.Agents.Reserves[idx*cfg.NumNutrients+0])
	}
}

func TestChargeNutrientsRestNoCost(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 10
	w.Agents.Decision[idx] = behaviorRest

	ChargeNutrients(w, idx, nil)

	// Rest has no cost.
	if w.Agents.Reserves[idx*cfg.NumNutrients+0] != 10 {
		t.Fatalf("rest should not deduct, got %d", w.Agents.Reserves[idx*cfg.NumNutrients+0])
	}
}

func TestChargeNutrientsClampsToZero(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 2
	w.Agents.Decision[idx] = behaviorMove

	costs := make([]int32, cfg.NumBehaviors*cfg.NumNutrients)
	costs[behaviorMove*cfg.NumNutrients+0] = 10 // Cost exceeds reserve.

	ChargeNutrients(w, idx, costs)

	if w.Agents.Reserves[idx*cfg.NumNutrients+0] != 0 {
		t.Fatalf("expected clamped to 0, got %d", w.Agents.Reserves[idx*cfg.NumNutrients+0])
	}
}

func TestUpdateAgentStarvation(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	// Reserve 0 below its minimum (1) -> starvation.
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 0
	w.Agents.Reserves[idx*cfg.NumNutrients+1] = 5

	UpdateAgent(w, idx, 1000, []int32{1, 1}, []int32{50, 50})
	if w.Agents.Situation[idx] != world.SituationDead {
		t.Fatalf("expected dead from starvation, got %d", w.Agents.Situation[idx])
	}
}

func TestUpdateAgentOldAge(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.StageID[idx] = -1 // Adult.
	w.Agents.Age[idx] = 501
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 50
	w.Agents.Reserves[idx*cfg.NumNutrients+1] = 50

	UpdateAgent(w, idx, 500, nil, nil) // Longevity = 500.

	if w.Agents.Situation[idx] != world.SituationDead {
		t.Fatalf("expected dead from old age, got %d", w.Agents.Situation[idx])
	}
}

func TestUpdateAgentSurvives(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.Age[idx] = 10
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 50
	w.Agents.Reserves[idx*cfg.NumNutrients+1] = 50

	UpdateAgent(w, idx, 1000, nil, nil)

	if w.Agents.Situation[idx] == world.SituationDead {
		t.Fatal("agent should survive")
	}
	if w.Agents.Age[idx] != 11 {
		t.Fatalf("expected age=11, got %d", w.Agents.Age[idx])
	}
}

func TestRegenerateResources(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	w.Resources.Level[0] = 50
	w.Resources.MaxLevel[0] = 100
	w.Resources.RegenRate[0] = 1.1
	w.Resources.Level[1] = 95
	w.Resources.MaxLevel[1] = 100
	w.Resources.RegenRate[1] = 1.5
	w.Resources.Level[2] = 0
	w.Resources.MaxLevel[2] = 100
	w.Resources.RegenRate[2] = 1.2
	w.Resources.Count = 3

	RegenerateResources(w)

	// Resource 0: 50 * 1.1 = 55.
	if w.Resources.Level[0] != 55 {
		t.Fatalf("resource 0: expected 55, got %d", w.Resources.Level[0])
	}
	// Resource 1: 95 * 1.5 = 142 → capped at 100.
	if w.Resources.Level[1] != 100 {
		t.Fatalf("resource 1: expected 100 (capped), got %d", w.Resources.Level[1])
	}
	// Resource 2: 0 * 1.2 = 0 → reset to 10 (legacy anti-depletion).
	if w.Resources.Level[2] != 10 {
		t.Fatalf("resource 2: expected 10 (anti-depletion), got %d", w.Resources.Level[2])
	}
}

func TestRemoveDeadAgents(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	// Add 5 agents, mark 2 as dead.
	for i := 0; i < 5; i++ {
		idx := w.AddAgent()
		w.Agents.PosX[idx] = float64(i + 1)
		w.Agents.Reserves[idx*cfg.NumNutrients+0] = 50
		w.Agents.Reserves[idx*cfg.NumNutrients+1] = 50
	}
	w.Agents.Situation[1] = world.SituationDead
	w.Agents.Situation[3] = world.SituationDead

	removed := RemoveDeadAgents(w)

	if removed != 2 {
		t.Fatalf("expected 2 removed, got %d", removed)
	}
	if w.Agents.Count != 3 {
		t.Fatalf("expected 3 remaining, got %d", w.Agents.Count)
	}

	// No dead agents should remain.
	for i := 0; i < w.Agents.Count; i++ {
		if w.Agents.Situation[i] == world.SituationDead {
			t.Fatalf("dead agent at index %d should have been removed", i)
		}
	}
}

func TestRemoveDeadNotifiesCombatPartner(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx0 := w.AddAgent()
	idx1 := w.AddAgent()

	// Agent 0 dies while in combat with agent 1.
	w.Agents.Situation[idx0] = world.SituationDead
	w.Agents.Situation[idx1] = world.SituationCombat
	w.Agents.InteractantIdx[idx0] = int32(idx1)
	w.Agents.InteractantIdx[idx1] = int32(idx0)
	w.Agents.Reserves[idx1*cfg.NumNutrients+0] = 50
	w.Agents.Reserves[idx1*cfg.NumNutrients+1] = 50

	RemoveDeadAgents(w)

	// Agent 1 should be freed (won by default).
	if w.Agents.Count != 1 {
		t.Fatalf("expected 1 agent remaining, got %d", w.Agents.Count)
	}
	if w.Agents.Situation[0] != world.SituationRegular {
		t.Fatalf("surviving agent should be regular, got %d", w.Agents.Situation[0])
	}
}

func TestBehaviorMemoryUpdate(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	memBase := idx * cfg.NumBehaviors

	// Set some initial memory values.
	w.Agents.MemoryLastBehavior[memBase+0] = 5
	w.Agents.MemoryLastBehavior[memBase+1] = 3

	w.Agents.Decision[idx] = behaviorMove

	Act(w, idx, nil)

	// Move (0) should be reset to 0 and count incremented.
	if w.Agents.MemoryLastBehavior[memBase+0] != 0 {
		t.Fatalf("expected MemoryLastBehavior[move]=0, got %d", w.Agents.MemoryLastBehavior[memBase+0])
	}
	if w.Agents.MemoryNumBehavior[memBase+0] != 1 {
		t.Fatalf("expected MemoryNumBehavior[move]=1, got %d", w.Agents.MemoryNumBehavior[memBase+0])
	}
	// Other behaviors should have been incremented.
	if w.Agents.MemoryLastBehavior[memBase+1] != 4 {
		t.Fatalf("expected MemoryLastBehavior[rest]=4, got %d", w.Agents.MemoryLastBehavior[memBase+1])
	}
}

// TestUpdateAgentZeroLongevityDiesImmediately verifies the design decision that
// there is NO special immortal sentinel: a longevity of 0 (or negative) means
// the adult dies as soon as its age exceeds it, i.e. right away.
func TestUpdateAgentZeroLongevityDiesImmediately(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.StageID[idx] = -1 // Adult.
	w.Agents.Age[idx] = 0
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 50
	w.Agents.Reserves[idx*cfg.NumNutrients+1] = 50

	UpdateAgent(w, idx, 0, nil, nil) // Longevity = 0 -> dies immediately.

	if w.Agents.Situation[idx] != world.SituationDead {
		t.Fatalf("expected immediate death with longevity 0, got %d",
			w.Agents.Situation[idx])
	}
}

// TestUpdateAgentAgePlusOneIsImmortal verifies the explicit, math-based way to
// make an agent immortal: a longevity that always equals its current age + 1,
// so the "age > longevity" check can never be true.
func TestUpdateAgentAgePlusOneIsImmortal(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)

	idx := w.AddAgent()
	w.Agents.StageID[idx] = -1 // Adult.
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 50
	w.Agents.Reserves[idx*cfg.NumNutrients+1] = 50

	// Simulate several ticks where longevity = age + 1 (evaluated per tick,
	// mirroring EvalRefValues). The agent must never die of old age.
	for tick := 0; tick < 100; tick++ {
		// Longevity is computed BEFORE UpdateAgent increments age, matching the
		// engine's EvalRefValues -> UpdateAgent ordering.
		longevity := w.Agents.Age[idx] + 1
		// Keep reserves topped up so it never starves.
		w.Agents.Reserves[idx*cfg.NumNutrients+0] = 50
		w.Agents.Reserves[idx*cfg.NumNutrients+1] = 50
		UpdateAgent(w, idx, longevity, nil, nil)
		if w.Agents.Situation[idx] == world.SituationDead {
			t.Fatalf("agent died of old age at tick %d with longevity=age+1", tick)
		}
	}
}

// With the default minimum of 0 an agent at 0 reserves does not starve
// (legacy NivelMinimo is a strict "<").
func TestUpdateAgentZeroMinimumNeverStarves(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	idx := w.AddAgent()
	w.Agents.Reserves[idx*cfg.NumNutrients+0] = 0
	w.Agents.Reserves[idx*cfg.NumNutrients+1] = 0
	UpdateAgent(w, idx, 1000, []int32{0, 0}, []int32{50, 50})
	if w.Agents.Situation[idx] == world.SituationDead {
		t.Fatal("agent with minimum 0 must not starve at 0 reserves")
	}
}

// An adult at optimal level is spared even with a reserve under the minimum
// (inconsistent configuration, but it pins the legacy precedence); an adult
// below optimal and under the minimum dies; a non-adult is never spared.
func TestUpdateAgentOptimalLevelSparesAdultOnly(t *testing.T) {
	cfg := testCfg()
	min := []int32{10, 10}
	opt := []int32{5, 5} // optimal below minimum: both conditions hold at 7.
	run := func(stage int32, r0, r1 int32) bool {
		w := world.New(cfg)
		idx := w.AddAgent()
		w.Agents.StageID[idx] = stage
		w.Agents.Reserves[idx*cfg.NumNutrients+0] = r0
		w.Agents.Reserves[idx*cfg.NumNutrients+1] = r1
		UpdateAgent(w, idx, 100000, min, opt)
		return w.Agents.Situation[idx] == world.SituationDead
	}
	if run(-1, 7, 7) {
		t.Error("adult at optimal level must not die from minimum")
	}
	if !run(-1, 7, 4) {
		t.Error("adult below optimal and below minimum must die")
	}
	if !run(0, 7, 7) {
		t.Error("non-adult at optimal level is not spared and must die")
	}
}

// The Die behavior kills the agent when acted, is chosen only with positive
// weight and is never part of the uniform fallback.
func TestActDieKillsAgent(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	idx := w.AddAgent()
	w.Agents.Decision[idx] = uint8(cfg.BehaviorIdx(world.BehOffDie))
	Act(w, idx, nil)
	if w.Agents.Situation[idx] != world.SituationDead {
		t.Fatal("agent that chose Die must be dead")
	}
}

func TestDieNeverInUniformFallback(t *testing.T) {
	cfg := testCfg()
	die := cfg.BehaviorIdx(world.BehOffDie)
	if !cfg.IsRegularBehavior(die) {
		t.Fatal("Die must be a regular behavior")
	}
	for i := 0; i < 2000; i++ {
		weights := make([]int32, cfg.NumBehaviors)
		if got := rouletteRegular(testRng(), weights, cfg); got == die {
			t.Fatal("uniform fallback chose Die")
		}
	}
	weights := make([]int32, cfg.NumBehaviors)
	weights[die] = 10
	for i := 0; i < 50; i++ {
		if got := rouletteRegular(testRng(), weights, cfg); got != die {
			t.Fatalf("positive Die weight not chosen: got %d", got)
		}
	}
}
