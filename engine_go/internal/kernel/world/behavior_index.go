package world

// Single source of truth for the behavior axis (VDecision, behavior memory,
// behavior costs and the interaction matrices). The editor stores the same
// indices in `behavior_index`, so any change here must be mirrored in
// editor_flutter (formula_variables.dart, interactions_panel.dart).
//
// Layout, with N = number of nutrients / resource types:
//
//	0           Move
//	1           Rest
//	2..2+N-1    Feed_<nutrient n>
//	2+N+off     one of the Beh* offsets below
//
// Fight_Attack / Fight_Defend are the legacy "display" / "escalate" fight
// decisions (7 and 8). Court_Display / Court_Escalate are the legacy 9 and 10.
// Fight_Retreat, Court_Accept and Court_Reject (legacy 13, 14, 15) are only
// reachable from the combat/courtship strategy matrices, never from the regular
// decision roulette. Egg_Survive / Egg_Die are read by eggs from their
// carrier's interaction matrix and are not agent actions.
// Die is the legacy "Morir" decision (index 12): an agent that picks it dies
// (TAgente.Morirse). It lets a toxic substrate or source kill through the
// interaction matrices. It is last on the axis, so it shifted no stored index.
// Court_Copulate (legacy 17 "Copular") is a cost-only column, like Retreat,
// Accept and Reject. The legacy "Ganar" (16) has no column: the winner of a
// combat pays the Rest cost (CobraNutrimentos maps 16 to CostoReposar).
// A Die weight must be positive to be chosen: the uniform fallback of the
// regular roulette (all weights zero) never picks it.
//
// Migration decision (item 12): inserting Court_Escalate at fb+4 shifted every
// stored behavior_index >= fb+4 by one (Oviposit moved from fb+6 to fb+7, and so
// on) in interaction_agents, interaction_sources and interaction_substrates.
// The user declared all existing databases disposable during development, so no
// data migration exists. Databases created before item 11 (e.g. workspaces/
// test100.db, prueba.db) must be recreated; they would silently map weights to
// the wrong behaviors. If a database worth keeping appears, add a migration that
// adds 1 to behavior_index where behavior_index >= 2+N+4.
const (
	BehMove = 0
	BehRest = 1
	// BehFeedBase is the index of the first Feed behavior.
	BehFeedBase = 2
)

// Offsets of the post-feed behaviors, relative to BehFeedBase + N.
const (
	BehOffFightAttack = iota
	BehOffFightDefend
	BehOffFightRetreat
	BehOffCourtDisplay
	BehOffCourtEscalate
	BehOffCourtAccept
	BehOffCourtReject
	BehOffOviposit
	BehOffEggSurvive
	BehOffEggDie
	// BehOffDie is the legacy decision 12 "Morir" (TAgente.Morirse). It is last
	// on the axis on purpose (item 17): no stored behavior_index shifts.
	BehOffDie
	// BehOffCourtCopulate is the legacy decision 17 "Copular": the cost column
	// charged to both partners when a courtship ends in copulation
	// (TerminarCortejoConCopula + CobraNutrimentos inside TProyecto.Copula). It
	// is not an agent action. Appended last (item 22) so no stored index shifts.
	BehOffCourtCopulate
	// behOffCount is the number of post-feed behaviors.
	behOffCount
)

// behaviorTailNames are the canonical names of the post-feed behaviors, indexed
// by the Beh*Off offsets.
var behaviorTailNames = [behOffCount]string{
	BehOffFightAttack:   "Fight_Attack",
	BehOffFightDefend:   "Fight_Defend",
	BehOffFightRetreat:  "Fight_Retreat",
	BehOffCourtDisplay:  "Court_Display",
	BehOffCourtEscalate: "Court_Escalate",
	BehOffCourtAccept:   "Court_Accept",
	BehOffCourtReject:   "Court_Reject",
	BehOffOviposit:      "Oviposit",
	BehOffEggSurvive:    "Egg_Survive",
	BehOffEggDie:        "Egg_Die",
	BehOffDie:           "Die",
	BehOffCourtCopulate: "Court_Copulate",
}

// NumBehaviorsFor returns the size of the behavior axis for n nutrients.
func NumBehaviorsFor(n int) int { return BehFeedBase + n + behOffCount }

// BehaviorIdx returns the behavior-axis index of the post-feed behavior at
// offset off (one of the BehOff* constants).
func (c Config) BehaviorIdx(off int) int { return BehFeedBase + c.NumResourceTypes + off }

// FeedBehaviorIdx returns the index of the Feed behavior for resource type n.
func (c Config) FeedBehaviorIdx(n int) int { return BehFeedBase + n }

// IsRegularBehavior reports whether behavior b can be chosen by an agent in the
// regular (or immature) situation. Retreat, Accept, Reject and the egg columns
// are excluded: they only exist as matrix columns (costs, memory, interaction).
func (c Config) IsRegularBehavior(b int) bool {
	switch b - (BehFeedBase + c.NumResourceTypes) {
	case BehOffFightRetreat, BehOffCourtAccept, BehOffCourtReject,
		BehOffEggSurvive, BehOffEggDie, BehOffCourtCopulate:
		return false
	}
	return b >= 0 && b < c.NumBehaviors
}

// BehaviorIndexByName maps a canonical behavior name (see BuildBehaviorNames)
// to its index for n nutrients. The generic "Feed" is resolved with feedNutrient
// (the nutrient index). Returns -1 if the name is unknown.
func BehaviorIndexByName(name string, n, feedNutrient int) int {
	switch name {
	case "Move":
		return BehMove
	case "Rest":
		return BehRest
	case "Feed":
		if feedNutrient < 0 || feedNutrient >= n {
			return -1
		}
		return BehFeedBase + feedNutrient
	}
	for off, tail := range behaviorTailNames {
		if tail == name {
			return BehFeedBase + n + off
		}
	}
	return -1
}
