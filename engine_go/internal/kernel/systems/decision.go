package systems

import (
	"math/rand/v2"

	"galatea/engine/internal/kernel/formulas"
	"galatea/engine/internal/kernel/spatial"
	"galatea/engine/internal/kernel/world"
)

// Behavior index offsets relative to the config.
// 0 = move, 1 = rest, 2..2+N = feed per resource type,
// then the post-feed behaviors defined in world/behavior_index.go (fight, court,
// oviposit, egg viability). That file is the single source of the index layout.
const (
	behaviorMove = 0
	behaviorRest = 1
)

// Combat decision indices (within VPeleas equivalent).
const (
	combatDisplay  = 0
	combatEscalate = 1
	combatRetreat  = 2
)

// Courtship decision indices (within VCortejos equivalent).
const (
	courtshipDisplay  = 0
	courtshipEscalate = 1
	courtshipAccept   = 2
	courtshipReject   = 3
)

// Roulette performs proportional random selection on a weighted slice.
// It returns the 0-based index of the selected element.
// If all weights are zero, all are set to 1 (uniform) before selection.
// Negative weights are clamped to 0.
func Roulette(r *rand.Rand, weights []int32) int {
	sum := int32(0)
	for i := range weights {
		if weights[i] < 0 {
			weights[i] = 0
		}
		sum += weights[i]
	}

	if sum == 0 {
		// All zero: uniform distribution.
		return r.IntN(len(weights))
	}

	target := r.Int32N(sum) + 1
	cumulative := int32(0)
	for i, w := range weights {
		cumulative += w
		if target <= cumulative {
			return i
		}
	}

	// Should not reach here, but safe fallback.
	return len(weights) - 1
}

// Decide selects a behavior for the agent based on its current situation.
// It reads VDecision (for regular), or the prototype's combat/courtship
// strategy matrix (indexed by the opponent's last action) for combat/courtship,
// and sets the Decision field.
//
// dctx provides the formula registry/evaluator needed to read the strategy
// matrices; it may be nil, in which case combat/courtship fall back to the base
// VDecision weights (used by unit tests that don't configure matrices).
func Decide(w *world.World, idx int, dctx *DecisionContext) {
	a := w.Agents
	if a.State[idx] == world.StateDecided {
		return // Already decided this tick.
	}

	cfg := w.Config
	vdBase := idx * cfg.NumBehaviors

	switch a.Situation[idx] {
	case world.SituationImmature, world.SituationRegular:
		decideRegular(w, idx, cfg, vdBase)
	case world.SituationCombat:
		decideCombat(w, idx, cfg, vdBase, dctx)
	case world.SituationCourtship:
		decideCourtship(w, idx, cfg, vdBase, dctx)
	}

	a.State[idx] = world.StateDecided
}

// DecisionContext carries the formula machinery needed to evaluate the
// combat/courtship strategy matrices during the decision phase.
type DecisionContext struct {
	Registry   *formulas.Registry
	Eval       *formulas.Evaluator
	EnvBuilder *formulas.EnvBuilder
}

// strategyWeight evaluates a strategy-matrix cell formula, returning fallback
// when the context is nil, the key is absent, or evaluation fails.
func strategyWeight(dctx *DecisionContext, key string, fallback int32) int32 {
	if dctx == nil || dctx.Registry == nil || dctx.Eval == nil {
		return fallback
	}
	p := dctx.Registry.Get(key)
	if p == nil {
		return fallback
	}
	v, err := dctx.Eval.RunProgramInt(p)
	if err != nil {
		return fallback
	}
	return int32(v)
}

// decideRegular uses the full VDecision vector for behavior selection.
//
// Only behaviors for which cfg.IsRegularBehavior holds take part in the
// roulette: retreat, accept, reject and the egg-viability columns are matrix
// columns, not decisions an agent can take on its own.
func decideRegular(w *world.World, idx int, cfg world.Config, vdBase int) {
	a := w.Agents
	weights := a.VDecision[vdBase : vdBase+cfg.NumBehaviors]
	a.Decision[idx] = uint8(rouletteRegular(w.Rng, weights, cfg))
}

// rouletteRegular is Roulette restricted to the behaviors an agent can pick in
// the regular situation. If every eligible weight is zero the choice is
// uniform among the eligible behaviors. It does not allocate.
func rouletteRegular(r *rand.Rand, weights []int32, cfg world.Config) int {
	sum := int32(0)
	eligible := 0
	dieIdx := cfg.BehaviorIdx(world.BehOffDie)
	for b := range weights {
		if !cfg.IsRegularBehavior(b) {
			continue
		}
		if weights[b] > 0 {
			sum += weights[b]
		}
		// Die (suicide) is never part of the uniform fallback.
		if b != dieIdx {
			eligible++
		}
	}
	if sum == 0 {
		k := r.IntN(eligible)
		for b := range weights {
			if !cfg.IsRegularBehavior(b) || b == dieIdx {
				continue
			}
			if k == 0 {
				return b
			}
			k--
		}
	}
	target := r.Int32N(sum) + 1
	cumulative := int32(0)
	for b := range weights {
		if !cfg.IsRegularBehavior(b) || weights[b] <= 0 {
			continue
		}
		cumulative += weights[b]
		if target <= cumulative {
			return b
		}
	}
	return behaviorMove
}

// decideCombat selects among combat behaviors (display, escalate, retreat)
// using the prototype's combat strategy matrix, indexed by the opponent's last
// action (LastOpponentAction). This mirrors the legacy DinamicaCombate, where
// VPeleas[i] = Combate[i, UltAccionContendiente]. When no strategy context is
// available, it falls back to the base VDecision weights.
func decideCombat(w *world.World, idx int, cfg world.Config, vdBase int, dctx *DecisionContext) {
	a := w.Agents
	fightDisplayIdx := cfg.BehaviorIdx(world.BehOffFightAttack)
	fightEscalateIdx := cfg.BehaviorIdx(world.BehOffFightDefend)
	retreatIdx := cfg.BehaviorIdx(world.BehOffFightRetreat)
	// Opponent's last action → matrix column j (1=display, 2=escalate). The
	// legacy sets this to 1..2 at combat start (Reto: Decision-6); default to 1.
	oppAction := int(a.LastOpponentAction[idx])
	if oppAction < 1 || oppAction > 2 {
		oppAction = 1
	}

	protoIdx := int(a.PrototypeID[idx])

	// Expose this agent (and its opponent as contender) so strategy formulas
	// can reference agent/contender state.
	if dctx != nil && dctx.EnvBuilder != nil {
		dctx.EnvBuilder.SetWorldVars(w)
		dctx.EnvBuilder.SetAgentVars(w, idx)
		if inter := a.InteractantIdx[idx]; inter >= 0 && int(inter) < a.Count {
			dctx.EnvBuilder.SetContenderVars(w, int(inter))
		}
	}

	// Fallbacks (used when no matrix is configured): the base VDecision weights,
	// with a guaranteed chance to retreat as in the previous behavior.
	fbDisplay := clampPositive(a.VDecision[vdBase+fightDisplayIdx])
	fbEscalate := clampPositive(a.VDecision[vdBase+fightEscalateIdx])

	var combatWeights [3]int32 // [display, escalate, retreat]
	combatWeights[combatDisplay] = clampPositive(strategyWeight(dctx, CombatStrategyKey(protoIdx, 1, oppAction), fbDisplay))
	combatWeights[combatEscalate] = clampPositive(strategyWeight(dctx, CombatStrategyKey(protoIdx, 2, oppAction), fbEscalate))
	combatWeights[combatRetreat] = clampPositive(strategyWeight(dctx, CombatStrategyKey(protoIdx, 3, oppAction), 1))

	chosen := Roulette(w.Rng, combatWeights[:])
	switch chosen {
	case combatDisplay:
		a.Decision[idx] = uint8(fightDisplayIdx)
	case combatEscalate:
		a.Decision[idx] = uint8(fightEscalateIdx)
	case combatRetreat:
		a.Decision[idx] = uint8(retreatIdx)
	}
}

// decideCourtship selects among courtship behaviors (display, escalate, accept,
// reject) using the prototype's courtship strategy matrix, indexed by the
// mate's last action (LastOpponentAction: 1=display, 2=escalate, 3=accept).
// Mirrors the legacy DinamicaCortejo, where VCortejos[i] = Cortejo[i,
// UltAccionContendiente]. Falls back to base VDecision weights when no strategy
// context is available.
func decideCourtship(w *world.World, idx int, cfg world.Config, vdBase int, dctx *DecisionContext) {
	a := w.Agents
	// Display, Escalate, Accept, Reject are contiguous on the behavior axis.
	courtDisplayIdx := cfg.BehaviorIdx(world.BehOffCourtDisplay)
	courtEscalateIdx := cfg.BehaviorIdx(world.BehOffCourtEscalate)
	// Mate's last action → matrix column j (1=display, 2=escalate, 3=accept).
	// The legacy sets this to 1..2 at courtship start (Pretencion: Decision-8);
	// default to 1.
	oppAction := int(a.LastOpponentAction[idx])
	if oppAction < 1 || oppAction > 3 {
		oppAction = 1
	}

	protoIdx := int(a.PrototypeID[idx])

	if dctx != nil && dctx.EnvBuilder != nil {
		dctx.EnvBuilder.SetWorldVars(w)
		dctx.EnvBuilder.SetAgentVars(w, idx)
		if inter := a.InteractantIdx[idx]; inter >= 0 && int(inter) < a.Count {
			dctx.EnvBuilder.SetContenderVars(w, int(inter))
		}
	}

	fbDisplay := clampPositive(a.VDecision[vdBase+courtDisplayIdx])
	fbEscalate := clampPositive(a.VDecision[vdBase+courtEscalateIdx])

	// [display, escalate, accept, reject]. Accept/reject default to 1 (as
	// before) when the matrix is absent, so courtship can still resolve.
	var courtWeights [4]int32
	courtWeights[courtshipDisplay] = clampPositive(strategyWeight(dctx, CourtshipStrategyKey(protoIdx, 1, oppAction), fbDisplay))
	courtWeights[courtshipEscalate] = clampPositive(strategyWeight(dctx, CourtshipStrategyKey(protoIdx, 2, oppAction), fbEscalate))
	courtWeights[courtshipAccept] = clampPositive(strategyWeight(dctx, CourtshipStrategyKey(protoIdx, 3, oppAction), 1))
	courtWeights[courtshipReject] = clampPositive(strategyWeight(dctx, CourtshipStrategyKey(protoIdx, 4, oppAction), 1))

	chosen := Roulette(w.Rng, courtWeights[:])
	a.Decision[idx] = uint8(courtDisplayIdx + chosen)
}

// EstablishInteraction assigns the interactant for an agent based on its decision.
// For feeding: finds the nearest contiguous resource of the appropriate type.
// For combat/courtship: finds the nearest contiguous agent of appropriate sex.
func EstablishInteraction(w *world.World, idx int, agentGrid, resourceGrid *spatial.Grid) {
	a := w.Agents
	cfg := w.Config
	decision := int(a.Decision[idx])

	a.TimeInInteraction[idx]++

	// If already in combat or courtship, interaction is maintained.
	if a.Situation[idx] == world.SituationCombat || a.Situation[idx] == world.SituationCourtship {
		return
	}

	// Move or rest: no interaction needed.
	if decision == behaviorMove || decision == behaviorRest {
		a.InteractantIdx[idx] = -1
		a.TimeInInteraction[idx] = 0
		return
	}

	ax := a.PosX[idx]
	ay := a.PosY[idx]

	// Feeding behaviors: find contiguous resource.
	if decision >= behaviorOffsetFeed && decision < behaviorOffsetFeed+cfg.NumResourceTypes {
		resourceType := int32(decision - behaviorOffsetFeed)
		rIdx := findContiguousResource(w, ax, ay, a.Direction[idx], resourceType, resourceGrid)
		a.InteractantIdx[idx] = rIdx
		return
	}

	// Fight or courtship initiation: find contiguous agent.
	fightDisplayIdx := cfg.BehaviorIdx(world.BehOffFightAttack)
	courtDisplayIdx := cfg.BehaviorIdx(world.BehOffCourtDisplay)
	if decision >= fightDisplayIdx && decision < courtDisplayIdx {
		// Fight: find same-sex or any adult contiguous agent.
		target := findContiguousAgent(w, idx, ax, ay, agentGrid, false)
		a.InteractantIdx[idx] = target
		if target < 0 {
			forceRest(a, idx)
			return
		}
		initiateCombat(a, idx, int(target), fightDisplayIdx)
		return
	}

	if decision >= courtDisplayIdx && decision < courtDisplayIdx+4 {
		// Courtship: find opposite-sex contiguous agent.
		target := findContiguousAgent(w, idx, ax, ay, agentGrid, true)
		a.InteractantIdx[idx] = target
		if target < 0 {
			forceRest(a, idx)
			return
		}
		initiateCourtship(a, idx, int(target), courtDisplayIdx)
		return
	}

	// Oviposition: mirror the legacy target selection. Prefer a contiguous
	// oviposition site with free capacity; if none exists, deposit the eggs
	// onto a contiguous adult agent (carried eggs / Acarreados). If neither is
	// available, clear the interaction so no eggs are laid this tick.
	if decision == ovipositBehaviorIdx(cfg) {
		if site := findContiguousOvipositionSite(w, ax, ay, a.Direction[idx], resourceGrid); site >= 0 {
			a.InteractantIdx[idx] = site
			a.OvipositCarrierIsAgent[idx] = false
			return
		}
		// No site: try a contiguous adult agent as carrier. The legacy uses
		// AgenteAdultoContiguo (any adult, either sex).
		carrier := int32(-1)
		if !cfg.OvipositSitesOnly {
			carrier = findContiguousAgent(w, idx, ax, ay, agentGrid, false)
		}
		a.InteractantIdx[idx] = carrier
		a.OvipositCarrierIsAgent[idx] = carrier >= 0
		if carrier < 0 {
			forceRest(a, idx)
		}
		return
	}

	// Other: clear interaction.
	a.InteractantIdx[idx] = -1
}

// forceRest is the legacy ForzarReposo: when the interaction target required by
// the decision is missing, the agent rests instead. The decision becomes rest,
// the agent counts as decided, and an adult returns to the regular situation.
func forceRest(a *world.AgentArrays, idx int) {
	a.Decision[idx] = behaviorRest
	a.State[idx] = world.StateDecided
	a.InteractantIdx[idx] = -1
	a.OvipositCarrierIsAgent[idx] = false
	if a.StageID[idx] == -1 {
		a.Situation[idx] = world.SituationRegular
	}
}

// priorityByRelativeDir is the legacy target priority (lower wins) per relative
// direction DirNW..DirSE, as coded in DinamicoContiguo / AgenteAdultoContiguo:
// same cell 1, front (N) 2, NW 3, NE 4, W 5, E 6, SW 7, SE 8, back (S) 9.
var priorityByRelativeDir = [8]int{
	DirNW: 3, DirN: 2, DirNE: 4, DirW: 5, DirE: 6, DirSW: 7, DirS: 9, DirSE: 8,
}

const prioritySameCell = 1

// contiguousPriority returns the legacy priority of a target at (tx,ty) for an
// agent at (ax,ay) facing agentDir.
func contiguousPriority(agentDir uint8, ax, ay, tx, ty float64) int {
	rel := relativeDirection(agentDir, ax, ay, tx, ty)
	if rel < 0 || rel >= len(priorityByRelativeDir) {
		return prioritySameCell
	}
	return priorityByRelativeDir[rel]
}

// priorityPicker keeps the best-priority candidate and breaks ties uniformly at
// random (reservoir sampling; the legacy draws Dado(nEmpatados+1) among the
// candidates sharing the best priority). It does not allocate.
type priorityPicker struct {
	rng        *rand.Rand
	prio, ties int
	chosen     int32
}

func newPriorityPicker(r *rand.Rand) priorityPicker {
	return priorityPicker{rng: r, prio: 1 << 30, chosen: -1}
}

func (p *priorityPicker) offer(candidate int32, prio int) {
	switch {
	case prio < p.prio:
		p.prio, p.ties, p.chosen = prio, 1, candidate
	case prio == p.prio:
		p.ties++
		if p.rng.IntN(p.ties) == 0 {
			p.chosen = candidate
		}
	}
}

// contiguousSource returns a contiguous resource of the given type (and, when
// freeOnly, with free capacity), chosen by the legacy cell priority with a
// random tie-break. With existsOnly it returns the first match and draws no
// random numbers (used by the perception filters). -1 when there is none.
func contiguousSource(w *world.World, ax, ay float64, dir uint8, typ int32, freeOnly, existsOnly bool, grid *spatial.Grid) int32 {
	r := w.Resources
	pick := newPriorityPicker(w.Rng)
	for _, rIdx := range grid.QueryRadiusExact(ax, ay, contiguousQueryRadius, r.PosX, r.PosY) {
		if r.TypeID[rIdx] != typ {
			continue
		}
		if freeOnly && r.Level[rIdx] >= r.MaxLevel[rIdx] {
			continue // Site is full.
		}
		if distance(ax, ay, r.PosX[rIdx], r.PosY[rIdx]) > contiguousDistance {
			continue
		}
		if existsOnly {
			return rIdx
		}
		pick.offer(rIdx, contiguousPriority(dir, ax, ay, r.PosX[rIdx], r.PosY[rIdx]))
	}
	return pick.chosen
}

// findContiguousOvipositionSite returns a contiguous oviposition site that
// still has free capacity (Level < MaxLevel), or -1 if none is available.
func findContiguousOvipositionSite(w *world.World, ax, ay float64, dir uint8, grid *spatial.Grid) int32 {
	return contiguousSource(w, ax, ay, dir, world.ResourceTypeOvipositionSite, true, false, grid)
}

// findContiguousResource returns a contiguous resource of the given type, or -1.
func findContiguousResource(w *world.World, ax, ay float64, dir uint8, resourceType int32, grid *spatial.Grid) int32 {
	return contiguousSource(w, ax, ay, dir, resourceType, false, false, grid)
}

// findContiguousAgent mirrors the legacy AgenteAdultoContiguo /
// AgenteAdultoSexoOpuestoContiguo: among the contiguous adults it picks one by
// cell priority (random tie-break) and ONLY THEN checks that the pick is still
// undecided and regular; if not, there is no target (-1) and the caller forces
// rest, exactly as the legacy returns nil.
//
// Sex rules:
//   - Combat / oviposition carrier (requireOppositeSex=false): ANY adult.
//   - Courtship (requireOppositeSex=true): ONLY opposite-sex adults.
//
// Note: the legacy indexes the priority list with the candidate's ordinal
// instead of its list index in two of the three functions (an evident bug);
// here the picked candidate is always the one that won the priority draw.
func findContiguousAgent(w *world.World, selfIdx int, ax, ay float64, grid *spatial.Grid, requireOppositeSex bool) int32 {
	a := w.Agents
	dir := a.Direction[selfIdx]
	selfSex := a.Sex[selfIdx]
	pick := newPriorityPicker(w.Rng)
	for _, cIdx := range grid.QueryRadiusExact(ax, ay, contiguousQueryRadius, a.PosX, a.PosY) {
		if cIdx == int32(selfIdx) || int(cIdx) >= a.Count {
			continue
		}
		// Only adults can fight or court (they must have a prototype/sex).
		if a.StageID[cIdx] != -1 {
			continue
		}
		if requireOppositeSex && !isOppositeSex(selfSex, a.Sex[cIdx]) {
			continue
		}
		if distance(ax, ay, a.PosX[cIdx], a.PosY[cIdx]) > contiguousDistance {
			continue
		}
		pick.offer(cIdx, contiguousPriority(dir, ax, ay, a.PosX[cIdx], a.PosY[cIdx]))
	}
	c := pick.chosen
	if c < 0 {
		return -1
	}
	// Legacy: a pick that is not esIndeciso or not stRegular is discarded.
	if a.State[c] != world.StateUndecided || a.Situation[c] != world.SituationRegular {
		return -1
	}
	return c
}

// initiateCombat puts both agents into combat situation. Like the legacy Reto,
// the target's LastOpponentAction is set to the initiator's opening move
// (1=display, 2=escalate; legacy Decision-6). The initiator starts clean (0).
func initiateCombat(a *world.AgentArrays, initiatorIdx, targetIdx, fightDisplayIdx int) {
	a.Stats.CombatsStarted++
	a.LastOpponentAction[targetIdx] = openingAction(int(a.Decision[initiatorIdx])-fightDisplayIdx+1, 2)
	a.LastOpponentAction[initiatorIdx] = 0
	a.Situation[initiatorIdx] = world.SituationCombat
	a.Situation[targetIdx] = world.SituationCombat
	a.InteractantIdx[targetIdx] = int32(initiatorIdx)
	a.TimeInInteraction[initiatorIdx] = 0
	a.TimeInInteraction[targetIdx] = 0
}

// initiateCourtship puts both agents into courtship situation. Like the legacy
// Pretencion, the target's LastOpponentAction is set to the suitor's opening
// move (1=display, 2=escalate; legacy Decision-8). The initiator starts clean.
func initiateCourtship(a *world.AgentArrays, initiatorIdx, targetIdx, courtDisplayIdx int) {
	a.Stats.CourtshipsStarted++
	a.LastOpponentAction[targetIdx] = openingAction(int(a.Decision[initiatorIdx])-courtDisplayIdx+1, 2)
	a.LastOpponentAction[initiatorIdx] = 0
	a.Situation[initiatorIdx] = world.SituationCourtship
	a.Situation[targetIdx] = world.SituationCourtship
	a.InteractantIdx[targetIdx] = int32(initiatorIdx)
	a.TimeInInteraction[initiatorIdx] = 0
	a.TimeInInteraction[targetIdx] = 0
}

// openingAction clamps an opening move to 1..max. The initiating decision is
// display or escalate, so this only guards against out-of-range values.
func openingAction(v, max int) uint8 {
	if v < 1 {
		v = 1
	}
	if v > max {
		v = max
	}
	return uint8(v)
}

// isOppositeSex returns true if the two sexes are male/female or female/male.
func isOppositeSex(a, b uint8) bool {
	return (a == world.SexMale && b == world.SexFemale) ||
		(a == world.SexFemale && b == world.SexMale)
}
