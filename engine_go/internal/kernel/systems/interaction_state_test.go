package systems

import (
	"testing"

	"galatea/engine/internal/kernel/spatial"
	"galatea/engine/internal/kernel/world"
)

// addAdult adds a contiguous regular adult at (x, 10).
func addAdult(w *world.World, x float64, sex uint8) int {
	idx := w.AddAgent()
	a := w.Agents
	a.PosX[idx] = x
	a.PosY[idx] = 10
	a.Sex[idx] = sex
	a.Situation[idx] = world.SituationRegular
	a.StageID[idx] = -1
	a.PrototypeID[idx] = 0
	return idx
}

func gridsFor(w *world.World) (agentGrid, resourceGrid *spatial.Grid) {
	agentGrid = spatial.NewGrid(5.0, 64)
	for i := 0; i < w.Agents.Count; i++ {
		agentGrid.Insert(int32(i), w.Agents.PosX[i], w.Agents.PosY[i])
	}
	resourceGrid = spatial.NewGrid(5.0, 64)
	for i := 0; i < w.Resources.Count; i++ {
		resourceGrid.Insert(int32(i), w.Resources.PosX[i], w.Resources.PosY[i])
	}
	return
}

// A stale "accept" (3) left by a previous copulation must not let a new
// courtship end in copulation without mutual acceptance.
func TestCourtshipWithoutMutualAcceptanceDoesNotCopulate(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	male := addAdult(w, 10, world.SexMale)
	female := addAdult(w, 10.5, world.SexFemale)
	a := w.Agents
	courtDisplayIdx := cfg.BehaviorIdx(world.BehOffCourtDisplay)
	a.Decision[male] = uint8(courtDisplayIdx + courtshipEscalate)
	a.LastOpponentAction[male] = 3 // stale from a previous copulation
	a.LastOpponentAction[female] = 3

	ag, rg := gridsFor(w)
	EstablishInteraction(w, male, ag, rg)

	if a.Situation[female] != world.SituationCourtship {
		t.Fatalf("female should be in courtship, got %d", a.Situation[female])
	}
	if got := a.LastOpponentAction[female]; got != 2 {
		t.Fatalf("target should see the suitor's escalate (2), got %d", got)
	}
	if got := a.LastOpponentAction[male]; got != 0 {
		t.Fatalf("initiator should start clean, got %d", got)
	}
	n := ResolveCourtshipDynamics(w, 30, ReproductionConfig{}, GeneticsConfig{}, nil, nil, nil, nil)
	if n != 0 {
		t.Fatalf("copulation without mutual acceptance: %d", n)
	}
}

// Copulation, rejection and victory clear the signals so nothing leaks to the
// next interaction.
func TestInteractionEndClearsLastOpponentAction(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	male := addAdult(w, 10, world.SexMale)
	female := addAdult(w, 10.5, world.SexFemale)
	a := w.Agents
	a.GametesCount[male] = 5
	a.GametesCount[female] = 5
	a.InteractantIdx[male] = int32(female)
	a.InteractantIdx[female] = int32(male)
	a.LastOpponentAction[male] = 3
	a.LastOpponentAction[female] = 3
	Copulate(w, male, female,
		ReproductionConfig{PacksTransferred: 2, MaxStoredPacks: 10, FractionFertilized: 0.5},
		GeneticsConfig{NumLoci: cfg.NumLoci})
	if a.LastOpponentAction[male] != 0 || a.LastOpponentAction[female] != 0 {
		t.Fatalf("copulation should clear signals, got %d/%d", a.LastOpponentAction[male], a.LastOpponentAction[female])
	}

	a.LastOpponentAction[male] = 2
	rejectCourtship(a, male)
	a.LastOpponentAction[female] = 1
	winCombat(a, female)
	if a.LastOpponentAction[male] != 0 || a.LastOpponentAction[female] != 0 {
		t.Fatalf("reject/win should clear signals")
	}
}

func TestCombatStartSetsTargetOpponentAction(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	i0 := addAdult(w, 10, world.SexMale)
	i1 := addAdult(w, 10.5, world.SexMale)
	a := w.Agents
	a.Decision[i0] = uint8(cfg.BehaviorIdx(world.BehOffFightDefend)) // escalate
	a.LastOpponentAction[i0] = 3
	ag, rg := gridsFor(w)
	EstablishInteraction(w, i0, ag, rg)
	if a.LastOpponentAction[i1] != 2 || a.LastOpponentAction[i0] != 0 {
		t.Fatalf("expected target=2 initiator=0, got %d/%d", a.LastOpponentAction[i1], a.LastOpponentAction[i0])
	}
}

// A target that already decided to feed must not be drawn into combat, so its
// feeding never reads an agent index as a resource index.
func TestDecidedTargetNotDrawnIntoCombat(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	attacker := addAdult(w, 10, world.SexMale)
	target := addAdult(w, 10.5, world.SexMale)
	a := w.Agents
	a.Decision[attacker] = uint8(cfg.BehaviorIdx(world.BehOffFightAttack))
	a.Decision[target] = uint8(behaviorOffsetFeed)
	a.State[target] = world.StateDecided

	// A resource of type 0 far from both, with a level that must stay intact.
	w.Resources.PosX[0], w.Resources.PosY[0] = 40, 40
	w.Resources.TypeID[0] = 0
	w.Resources.Level[0] = 10
	w.Resources.Count = 1
	ag, rg := gridsFor(w)

	EstablishInteraction(w, attacker, ag, rg)
	if a.Situation[target] != world.SituationRegular {
		t.Fatalf("decided target must stay regular, got %d", a.Situation[target])
	}
	if a.Situation[attacker] != world.SituationRegular || a.InteractantIdx[attacker] != -1 {
		t.Fatalf("attacker should find no target")
	}
	EstablishInteraction(w, target, ag, rg)
	Act(w, target, nil)
	if w.Resources.Level[0] != 10 {
		t.Fatalf("resource should be untouched, level=%d", w.Resources.Level[0])
	}
}

// An undecided target is captured and then decides with the combat matrix.
func TestUndecidedTargetIsCaptured(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	attacker := addAdult(w, 10, world.SexMale)
	target := addAdult(w, 10.5, world.SexMale)
	a := w.Agents
	a.Decision[attacker] = uint8(cfg.BehaviorIdx(world.BehOffFightAttack))
	ag, rg := gridsFor(w)
	EstablishInteraction(w, attacker, ag, rg)
	if a.Situation[target] != world.SituationCombat || a.InteractantIdx[target] != int32(attacker) {
		t.Fatalf("undecided target should be in combat against the attacker")
	}
	Decide(w, target, nil)
	if !isCombatBehavior(int(a.Decision[target]), cfg) {
		t.Fatalf("captured target should decide a combat behavior, got %d", a.Decision[target])
	}
}

// A copulation that transfers no packs (male without gametes, PacksTransferred
// 0, or a full spermatheca) must still end the courtship, otherwise both
// partners stay in courtship with mutual acceptance every tick and the timeout
// never runs.
func TestCopulationWithoutPacksEndsCourtship(t *testing.T) {
	cases := []struct {
		name  string
		setup func(a *world.AgentArrays, male, female int)
		cfg   ReproductionConfig
	}{
		{"male without gametes", func(a *world.AgentArrays, m, f int) { a.GametesCount[m] = 0 },
			ReproductionConfig{PacksTransferred: 2, MaxStoredPacks: 10}},
		{"zero packs transferred", func(a *world.AgentArrays, m, f int) { a.GametesCount[m] = 5 },
			ReproductionConfig{PacksTransferred: 0, MaxStoredPacks: 10}},
		{"full spermatheca", func(a *world.AgentArrays, m, f int) {
			a.GametesCount[m] = 5
			a.AddSpermPack(f, world.SpermPack{})
		}, ReproductionConfig{PacksTransferred: 2, MaxStoredPacks: 1}},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			cfg := testCfg()
			w := world.New(cfg)
			male := addAdult(w, 10, world.SexMale)
			female := addAdult(w, 10.5, world.SexFemale)
			a := w.Agents
			a.Situation[male] = world.SituationCourtship
			a.Situation[female] = world.SituationCourtship
			a.InteractantIdx[male] = int32(female)
			a.InteractantIdx[female] = int32(male)
			a.LastOpponentAction[male] = 3
			a.LastOpponentAction[female] = 3
			a.TimeInInteraction[male] = 4
			a.TimeInInteraction[female] = 4
			c.setup(a, male, female)

			n := ResolveCourtshipDynamics(w, 30, c.cfg, GeneticsConfig{NumLoci: cfg.NumLoci}, nil, nil, nil, nil)
			if n != 1 {
				t.Fatalf("expected 1 copulation, got %d", n)
			}
			for _, i := range []int{male, female} {
				if a.Situation[i] != world.SituationRegular || a.InteractantIdx[i] != -1 ||
					a.LastOpponentAction[i] != 0 || a.TimeInInteraction[i] != 0 {
					t.Fatalf("agent %d courtship not closed: sit=%d int=%d last=%d t=%d", i,
						a.Situation[i], a.InteractantIdx[i], a.LastOpponentAction[i], a.TimeInInteraction[i])
				}
				// Decision A (legacy Proyectos.Copula): counts for the refractory.
				if a.LastCopulation[i] != 0 {
					t.Fatalf("agent %d should have refractory started, got %d", i, a.LastCopulation[i])
				}
			}
			if n2 := ResolveCourtshipDynamics(w, 30, c.cfg, GeneticsConfig{NumLoci: cfg.NumLoci}, nil, nil, nil, nil); n2 != 0 {
				t.Fatalf("courtship should not repeat the copulation, got %d", n2)
			}
		})
	}
}
