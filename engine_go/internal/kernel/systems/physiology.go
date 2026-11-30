package systems

import (
	"math"

	"galatea/engine/internal/kernel/world"
)

// ChargeNutrients deducts the metabolic cost of the executed behavior from the agent's reserves.
// costs is the flat [behavior*numNutrients + nutrient] table for this agent.
func ChargeNutrients(w *world.World, idx int, costs []int32) {
	decision := int(w.Agents.Decision[idx])
	if costs != nil && decision >= 0 && decision < w.Config.NumBehaviors {
		ChargeBehavior(w, idx, decision, costs)
		return
	}
	if decision != behaviorRest {
		// Default: deduct 1 per nutrient for non-rest behaviors.
		a := w.Agents
		numNut := w.Config.NumNutrients
		reserveBase := idx * numNut
		for n := 0; n < numNut; n++ {
			a.Reserves[reserveBase+n]--
			if a.Reserves[reserveBase+n] < 0 {
				a.Reserves[reserveBase+n] = 0
			}
		}
	}
}

// ChargeBehavior deducts the cost of the given behavior (a column of the
// behavior axis) from the agent's reserves, clamped at 0 (legacy RestaMin).
// It is used both for the agent's own decision and for costs that the legacy
// charges outside the decision: Copular on copulation (item 22).
func ChargeBehavior(w *world.World, idx int, behavior int, costs []int32) {
	a := w.Agents
	numNut := w.Config.NumNutrients
	reserveBase := idx * numNut
	costBase := behavior * numNut
	for n := 0; n < numNut; n++ {
		if costBase+n < len(costs) {
			a.Reserves[reserveBase+n] -= costs[costBase+n]
			if a.Reserves[reserveBase+n] < 0 {
				a.Reserves[reserveBase+n] = 0
			}
		}
	}
}

// UpdateAgent performs end-of-tick physiological updates for an agent:
//   - Increments age and time counters
//   - Checks for death by starvation, as in legacy TAgente.Actualiza: an adult
//     with every reserve at or above its optimal level is spared; otherwise the
//     agent dies if any reserve is below its minimum (strictly less than).
//   - Checks for death by old age (if adult and age > longevity)
//
// minReserves and optimalReserves are per nutrient; a nil slice means 0 for
// every nutrient. Note that with the default minimum of 0 an agent never
// starves, because reserves are clamped at 0 and 0 < 0 is false: models that
// want starvation must set a minimum of at least 1.
func UpdateAgent(w *world.World, idx int, longevity int32, minReserves, optimalReserves []int32) {
	a := w.Agents
	cfg := w.Config

	a.Age[idx]++
	a.TimeInStage[idx]++

	adult := a.StageID[idx] == -1
	if !(adult && atOptimalLevel(a, idx, cfg, optimalReserves)) && isStarving(a, idx, cfg, minReserves) {
		a.Stats.DeathsStarvation++
		markDead(a, idx)
		return
	}

	// Check old age (only adults). Longevity is the maximum age; an agent dies
	// once its age exceeds it. There is NO special "immortal" sentinel value:
	// a longevity of 0 or negative simply means the agent dies as soon as it
	// becomes adult. To make an agent immortal, set longevity to a formula that
	// always exceeds the current age (e.g. "Age + 1"), which is explicit and
	// mathematically self-evident rather than a memorized convention.
	if a.StageID[idx] == -1 && a.Age[idx] > longevity {
		a.Stats.DeathsAge++
		markDead(a, idx)
	}
}

// RegenerateResources updates all dynamic resource levels by their regeneration rate.
// Mirrors legacy TDinamico.Actualiza: Level = min(Round(Level * Rate), MaxLevel),
// and a level of 0 is reset to 10 so the source is never permanently depleted.
// Round is Delphi's banker's rounding (half to even), as in math.RoundToEven.
func RegenerateResources(w *world.World) {
	r := w.Resources
	for i := 0; i < r.Count; i++ {
		// Oviposition sites are not nutrient sources: their Level counts
		// deposited eggs and must not regenerate.
		if r.TypeID[i] == world.ResourceTypeOvipositionSite {
			continue
		}
		newLevel := int32(math.RoundToEven(float64(r.Level[i]) * r.RegenRate[i]))
		if newLevel > r.MaxLevel[i] {
			newLevel = r.MaxLevel[i]
		}
		// Legacy: Nivel := 10 if Nivel = 0 (applied after the cap, even when
		// Maximo < 10).
		if newLevel == 0 {
			newLevel = 10
		}
		r.Level[i] = newLevel
	}
}

// ResetAgentStates resets all agent states to Undecided for the next tick.
// Also clears decisions for living agents.
func ResetAgentStates(w *world.World) {
	a := w.Agents
	for i := 0; i < a.Count; i++ {
		if a.Situation[i] != world.SituationDead {
			a.State[i] = world.StateUndecided
		}
	}
}

// RemoveDeadAgents removes all agents marked as dead using swap-and-pop.
// Returns the number of agents removed.
//
// Because agents can carry eggs (CarrierAgentIdx), removal must keep those
// egg→carrier links consistent: a dying carrier's eggs are orphaned and killed
// (mirrors the legacy, where a dead carrier forces its eggs to die), and the
// swap-and-pop's index remapping is propagated to any eggs that referenced the
// moved (last) agent.
func RemoveDeadAgents(w *world.World) int {
	a := w.Agents
	removed := 0
	i := 0
	for i < a.Count {
		if a.Situation[i] == world.SituationDead {
			// Notify interactant (if in combat/courtship, partner wins/is rejected).
			notifyInteractantOfDeath(a, i)
			// Kill any eggs this agent was carrying (orphaned on death).
			removeEggsCarriedBy(w, int32(i))

			last := int32(a.Count - 1)
			w.RemoveAgent(i)
			// RemoveAgent swapped `last` into slot i (unless i == last). Any
			// eggs that referenced `last` as carrier must now point to i.
			if last != int32(i) {
				remapEggCarrier(w, last, int32(i))
			}
			removed++
			// Don't increment i — the swapped-in agent needs to be checked too.
		} else {
			i++
		}
	}
	return removed
}

// removeEggsCarriedBy removes every egg carried by the given agent (used when
// that agent dies). Iterates in reverse so swap-and-pop removals are safe.
func removeEggsCarriedBy(w *world.World, carrierIdx int32) {
	eggs := w.Eggs
	for e := eggs.Count - 1; e >= 0; e-- {
		if eggs.CarrierAgentIdx[e] == carrierIdx {
			// Detach first so removeEgg doesn't decrement a soon-to-be-removed
			// carrier's CarriedEggs (the carrier is being removed anyway).
			eggs.CarrierAgentIdx[e] = -1
			removeEgg(w, e)
		}
	}
}

// remapEggCarrier repoints eggs whose carrier agent was moved from oldIdx to
// newIdx (after a swap-and-pop agent removal).
func remapEggCarrier(w *world.World, oldIdx, newIdx int32) {
	eggs := w.Eggs
	for e := 0; e < eggs.Count; e++ {
		if eggs.CarrierAgentIdx[e] == oldIdx {
			eggs.CarrierAgentIdx[e] = newIdx
		}
	}
}

// --- Internal helpers ---

// isStarving returns true if any reserve is below its minimum (legacy
// NivelMinimo). A nil minReserves means 0.
func isStarving(a *world.AgentArrays, idx int, cfg world.Config, minReserves []int32) bool {
	base := idx * cfg.NumNutrients
	for n := 0; n < cfg.NumNutrients; n++ {
		var min int32
		if n < len(minReserves) {
			min = minReserves[n]
		}
		if a.Reserves[base+n] < min {
			return true
		}
	}
	return false
}

// atOptimalLevel returns true if every reserve is at or above its optimal
// level (legacy NivelOptimo). A nil optimalReserves means 0.
func atOptimalLevel(a *world.AgentArrays, idx int, cfg world.Config, optimalReserves []int32) bool {
	base := idx * cfg.NumNutrients
	for n := 0; n < cfg.NumNutrients; n++ {
		var opt int32
		if n < len(optimalReserves) {
			opt = optimalReserves[n]
		}
		if a.Reserves[base+n] < opt {
			return false
		}
	}
	return true
}

// markDead sets the agent's situation to dead and clears interactions.
func markDead(a *world.AgentArrays, idx int) {
	a.Situation[idx] = world.SituationDead
}

// notifyInteractantOfDeath handles the case where a dying agent was in combat/courtship.
func notifyInteractantOfDeath(a *world.AgentArrays, idx int) {
	interactant := a.InteractantIdx[idx]
	if interactant < 0 || int(interactant) >= a.Count {
		return
	}
	// If the interactant was pointing back at us, free them.
	if a.InteractantIdx[interactant] == int32(idx) {
		switch a.Situation[interactant] {
		case world.SituationCombat:
			winCombat(a, int(interactant))
		case world.SituationCourtship:
			rejectCourtship(a, int(interactant))
		}
	}
}
