package systems

import "galatea/engine/internal/kernel/world"

// CountDecisions adds the agent's current decision to the per-category
// counters of EventStats (validation only). Call it after the action phase.
func CountDecisions(w *world.World, idx int) {
	a := w.Agents
	s := a.Stats
	cfg := w.Config
	d := int(a.Decision[idx])
	switch {
	case d == behaviorMove:
		s.DecMove++
	case d == behaviorRest:
		s.DecRest++
	case d >= behaviorOffsetFeed && d < behaviorOffsetFeed+cfg.NumResourceTypes:
		s.DecFeed++
	case d == cfg.BehaviorIdx(world.BehOffFightAttack):
		s.DecFightDisplay++
	case d == cfg.BehaviorIdx(world.BehOffFightDefend):
		s.DecFightEscalate++
	case d == cfg.BehaviorIdx(world.BehOffFightRetreat):
		s.DecFightRetreat++
	case d == cfg.BehaviorIdx(world.BehOffCourtDisplay):
		s.DecCourtDisplay++
	case d == cfg.BehaviorIdx(world.BehOffCourtEscalate):
		s.DecCourtEscalate++
	case d == cfg.BehaviorIdx(world.BehOffCourtAccept):
		s.DecCourtAccept++
	case d == cfg.BehaviorIdx(world.BehOffCourtReject):
		s.DecCourtReject++
	case d == ovipositBehaviorIdx(cfg):
		s.DecOviposit++
	case d == cfg.BehaviorIdx(world.BehOffDie):
		s.DecDie++
	}
}
