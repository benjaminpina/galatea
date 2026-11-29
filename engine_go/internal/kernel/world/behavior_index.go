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
		BehOffEggSurvive, BehOffEggDie:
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
