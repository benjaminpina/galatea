// Package systems implements the simulation systems that operate on the World
// during the Hot Path tick loop. Each system is a pure function that reads
// and writes World state via index-based SoA access.
package systems

import (
	"fmt"
	"math"

	"galatea/engine/internal/kernel/formulas"
	"galatea/engine/internal/kernel/spatial"
	"galatea/engine/internal/kernel/world"
)

// Direction constants for tendency array indexing (0-based).
const (
	DirNW = 0
	DirN  = 1
	DirNE = 2
	DirW  = 3
	DirE  = 4
	DirSW = 5
	DirS  = 6
	DirSE = 7
)

// Behavioral tuning constants.
const (
	// contiguousDistance is the largest ROUNDED distance (legacy Distancia) at
	// which two elements are contiguous: the 8 neighbours plus the same cell.
	contiguousDistance = 1
	// contiguousQueryRadius is the exact radius that safely covers every
	// element whose rounded distance is <= contiguousDistance (sqrt(2) < 1.5).
	contiguousQueryRadius = 1.5
	criticalReserveLevel  = 5 // Reserve level below which agent is in critical state.
	behaviorOffsetFeed    = 2 // First feed behavior index (0=move, 1=rest, 2+=feed).
)

// --- Interaction-matrix registry keys ---
//
// These build the formula-registry keys for the behavior-probability
// interaction matrices. They are defined here (in systems) because both the
// Cold Path (which compiles the formulas) and the Hot Path (which evaluates
// them) must agree on the key format. observedIdx/perceiverIdx are the unified
// prototype index (stages, then males, then females).

// InteractionKeyAgent builds the registry key for an agent-interaction cell.
func InteractionKeyAgent(observedIdx, perceiverIdx, behaviorIdx int) string {
	if t := keys.Load(); t != nil {
		if i := t.idx3(observedIdx, perceiverIdx, behaviorIdx); i >= 0 {
			return t.agent[i]
		}
	}
	return fmt.Sprintf("interaction.agent.%d.%d.%d", observedIdx, perceiverIdx, behaviorIdx)
}

// InteractionKeySource builds the registry key for a source-interaction cell.
func InteractionKeySource(resourceType, perceiverIdx, behaviorIdx int) string {
	if t := keys.Load(); t != nil {
		if i := t.idx3(resourceType, perceiverIdx, behaviorIdx); i >= 0 {
			return t.source[i]
		}
	}
	return fmt.Sprintf("interaction.source.%d.%d.%d", resourceType, perceiverIdx, behaviorIdx)
}

// InteractionKeySubstrate builds the registry key for a substrate-interaction cell.
func InteractionKeySubstrate(substrateIdx, perceiverIdx, behaviorIdx int) string {
	if t := keys.Load(); t != nil {
		if i := t.idx3(substrateIdx, perceiverIdx, behaviorIdx); i >= 0 {
			return t.substrate[i]
		}
	}
	return fmt.Sprintf("interaction.substrate.%d.%d.%d", substrateIdx, perceiverIdx, behaviorIdx)
}

// --- Combat/Courtship strategy-matrix registry keys ---
//
// These index a prototype's strategy matrix by (my action, opponent's last
// action), mirroring the legacy TPrototipo.Combate[i,j] / Cortejo[i,j]. Both
// action indices are 1-based, exactly as stored by the editor and the legacy:
//
//	Combat action    (1..3): 1=Display, 2=Escalate, 3=Retreat
//	Combat oppAction (1..2): 1=Opp.Display, 2=Opp.Escalate
//	Court action     (1..4): 1=Display, 2=Escalate, 3=Accept, 4=Reject
//	Court oppAction  (1..3): 1=Opp.Display, 2=Opp.Escalate, 3=Opp.Accept
//
// protoIdx is the agent's 0-based PrototypeID (DB id - 1), matching how
// reference.go keys the other per-prototype formulas.

// CombatStrategyKey builds the registry key for a combat strategy cell.
func CombatStrategyKey(protoIdx, action, oppAction int) string {
	return fmt.Sprintf("combat.%d.%d.%d", protoIdx, action, oppAction)
}

// CourtshipStrategyKey builds the registry key for a courtship strategy cell.
func CourtshipStrategyKey(protoIdx, action, oppAction int) string {
	return fmt.Sprintf("courtship.%d.%d.%d", protoIdx, action, oppAction)
}

// SubstrateAttractKey builds the registry key for a substrate's (dynamic)
// attractiveness formula for a given perceiver.
func SubstrateAttractKey(substrateIdx, perceiverIdx int) string {
	if t := keys.Load(); t != nil {
		if i := t.idx2(substrateIdx, perceiverIdx); i >= 0 {
			return t.attract[i]
		}
	}
	return fmt.Sprintf("substrate_attract.%d.%d", substrateIdx, perceiverIdx)
}

// SubstrateRadiusKey builds the registry key for a substrate's (dynamic)
// perception-radius formula for a given perceiver.
func SubstrateRadiusKey(substrateIdx, perceiverIdx int) string {
	if t := keys.Load(); t != nil {
		if i := t.idx2(substrateIdx, perceiverIdx); i >= 0 {
			return t.radius[i]
		}
	}
	return fmt.Sprintf("substrate_radius.%d.%d", substrateIdx, perceiverIdx)
}

// AgentAttractKey / AgentRadiusKey / ResourceAttractKey / ResourceRadiusKey build
// the registry keys of the dynamic attractiveness and radius formulas of an
// (observed agent prototype | resource type, perceiver) pair. They are used in
// the Cold Path; the Hot Path reads the stored strings from DynamicPairs.
func AgentAttractKey(observedIdx, perceiverIdx int) string {
	return fmt.Sprintf("agent_attract.%d.%d", observedIdx, perceiverIdx)
}
func AgentRadiusKey(observedIdx, perceiverIdx int) string {
	return fmt.Sprintf("agent_radius.%d.%d", observedIdx, perceiverIdx)
}

// ResourceRow maps a resource TypeID to its row in the resource attractiveness
// and interaction tables. Nutrient sources use their 0-based type. Oviposition
// sites (TypeID < 0) use the extra row NumResourceTypes, the legacy fifth
// dynamic element (MatrizDinamicos/MatrizDinamicosA row 5).
func ResourceRow(typeID int32, numResourceTypes int) int {
	if typeID < 0 {
		return numResourceTypes
	}
	return int(typeID)
}

func ResourceAttractKey(resourceType, perceiverIdx int) string {
	return fmt.Sprintf("source_attract.%d.%d", resourceType, perceiverIdx)
}
func ResourceRadiusKey(resourceType, perceiverIdx int) string {
	return fmt.Sprintf("source_radius.%d.%d", resourceType, perceiverIdx)
}

// DynamicPairs lists the pairs of agent (or resource) attractiveness whose
// attractiveness or radius formula is dynamic (enfoque B). AttrKeys and
// RadiusKeys use the same layout as the constant arrays
// ([observed*numPerceivers + perceiver]); "" means that part is constant and
// read from the array. PerceiverBound is a safe upper bound of the spatial
// query radius per perceiver (exact radii are still checked per pair).
// A nil *DynamicPairs means everything is constant.
type DynamicPairs struct {
	AttrKeys       []string
	RadiusKeys     []string
	PerceiverBound []float64
}

func (d *DynamicPairs) attrKey(i int) string {
	if d == nil || i < 0 || i >= len(d.AttrKeys) {
		return ""
	}
	return d.AttrKeys[i]
}

func (d *DynamicPairs) radiusKey(i int) string {
	if d == nil || i < 0 || i >= len(d.RadiusKeys) {
		return ""
	}
	return d.RadiusKeys[i]
}

// queryRadius returns the spatial query radius for a perceiver: the safe
// per-perceiver bound when dynamic pairs exist, else the global constant max.
func (d *DynamicPairs) queryRadius(perceiverIdx int, radii []float64) float64 {
	if d != nil && perceiverIdx >= 0 && perceiverIdx < len(d.PerceiverBound) {
		return d.PerceiverBound[perceiverIdx]
	}
	return maxFloat64(radii)
}

// DynamicSubstrate flags, per (substrate, perceiver), which parts of that
// substrate's perception must be evaluated per-agent (enfoque B dynamic case)
// because their formulas depend on state or are stochastic. The constant parts
// are already folded into the SubstrateField; the dynamic sweep contributes
// ONLY the flagged parts to avoid double counting.
type DynamicSubstrate struct {
	// AttrDynamic is true when the attractiveness formula is dynamic (its
	// tendency must be swept per-agent). Its formula is registered under
	// SubstrateAttractKey.
	AttrDynamic bool
	// InterDynamic is true when any interaction formula is dynamic (the whole
	// interaction vector is evaluated per-agent from InteractionKeySubstrate).
	InterDynamic bool
	// Radius is the constant perception radius when RadiusDynamic is false;
	// when RadiusDynamic is true, the radius is evaluated per-agent from
	// SubstrateRadiusKey and this value is ignored.
	Radius        float64
	RadiusDynamic bool
}

// DynamicSubstrateSpec is the per-perceiver set of substrates needing a
// per-agent sweep. Layout: [perceiverIdx][substrateIdx] -> spec (nil when that
// substrate is fully constant for the perceiver and handled by the field).
type DynamicSubstrateSpec [][]*DynamicSubstrate

// Lookup tables for direction conversions (replace switch statements).
// dirAngleTable maps direction code (1-8) to clockwise angular index (0-7 from N).
var dirAngleTable = [9]int{0, 7, 0, 1, 6, 2, 5, 4, 3} // index 0 unused

// angleDirTable maps clockwise angle (0-7) to direction code (1-8).
var angleDirTable = [8]uint8{2, 3, 5, 8, 7, 6, 4, 1}

// angleRelTable maps relative clockwise angle (0-7) to tendency array index.
var angleRelTable = [8]int{DirN, DirNE, DirE, DirSE, DirS, DirSW, DirW, DirNW}

// dirDeltaX and dirDeltaY map direction code (1-8) to movement deltas.
var dirDeltaX = [9]int{0, -1, 0, 1, -1, 1, -1, 0, 1} // index 0 unused
var dirDeltaY = [9]int{0, -1, -1, -1, 0, 0, 1, 1, 1} // index 0 unused

// PerceptionContext holds pre-computed data needed during perception.
// It is created once per tick and reused across all agents.
type PerceptionContext struct {
	World        *world.World
	AgentGrid    *spatial.Grid
	ResourceGrid *spatial.Grid
	Formulas     *formulas.Registry
	Eval         *formulas.Evaluator
	EnvBuilder   *formulas.EnvBuilder

	// Precomputed attractiveness radii per (resource_type, perceiver_prototype).
	// Index: [resourceType * numPerceivers + perceiverIdx]
	ResourceRadii []float64
	ResourceAttr  []int32

	// Agent attractiveness radii: [observed * numPerceivers + perceiverIdx]
	AgentRadii []float64

	// Agent attractiveness values: [observed * numPerceivers + perceiverIdx].
	// Defaults to 0 (no attraction) when not configured in the DB.
	AgentAttr []int32
	// AgentDynamic / ResourceDynamic hold the dynamic attractiveness and radius
	// formulas of agent / resource pairs. Nil when all are constant.
	AgentDynamic    *DynamicPairs
	ResourceDynamic *DynamicPairs

	// SubstrateField holds the precomputed constant-case substrate perception
	// (tendencies + interaction) per (perceiver, cell). Nil when no constant
	// substrate attractiveness is configured. See enfoque B / SubstrateField.
	SubstrateField *SubstrateField

	// DynamicSubstrates flags substrates whose attractiveness/radius/interaction
	// depend on state and must be swept per-agent. Nil/empty when every
	// configured substrate is constant (the common case).
	DynamicSubstrates DynamicSubstrateSpec

	// Per-agent reference values (set before each agent's perception).
	Ref *AgentRef

	// Interaction-matrix accumulators (reused across agents, reset per agent).
	// The legacy averages with TPromediador (Promediadores.pas), which IGNORES
	// values equal to zero: interSum holds the running sum of formula results
	// per behavior and interCount the number of NON-ZERO results. VDecision[b]
	// is later set to Round(interSum[b] / interCount[b]) (banker's rounding).
	interSum   []int32
	interCount []int32
	// Tendency accumulators, one slot per RELATIVE direction (DirNW..DirSE),
	// with the same TPromediador semantics: tendSum is the sum of the non-zero
	// attractivenesses and tendCount how many there were. Tendencies[d] is later
	// set to Round(tendSum[d] / tendCount[d]). Fixed arrays: no allocation.
	tendSum   [8]int32
	tendCount [8]int32

	// perceivedThisTick marks, per memory slot, whether the current agent
	// perceived that element this tick (reused across agents, reset per agent).
	// It feeds the per-tick perception-memory update (legacy ActualizaMemoria).
	perceivedThisTick []bool
	// radiusBuf holds the per-substrate radii of the dynamic sweep (reused
	// across agents so perceiveSubstrateDynamic does not allocate).
	radiusBuf []float64
}

// Perceive runs the full perception pipeline for agent at idx.
// It resets tendencies and VDecision, queries the spatial grids,
// accumulates attractiveness-weighted tendencies and behavior probabilities,
// then applies filters and boundary avoidance.
func Perceive(ctx *PerceptionContext, idx int) {
	w := ctx.World
	a := w.Agents
	cfg := w.Config

	resetVectors(a, idx, cfg.NumBehaviors)
	resetInteractionAccumulators(ctx, cfg.NumBehaviors)
	resetPerceivedThisTick(ctx, cfg.MemPerceptionSlots())

	ctx.EnvBuilder.SetWorldVars(w)
	ctx.EnvBuilder.SetAgentVars(w, idx)

	perceiveSubstrate(ctx, idx)
	perceiveResources(ctx, idx)
	perceiveAgents(ctx, idx)

	// Convert the accumulated interaction weights and attractivenesses into
	// VDecision and Tendencies using the legacy TPromediador model (average of
	// the non-zero contributions, banker's rounding).
	applyInteractionAverages(ctx, idx)
	applyTendencyAverages(ctx, idx)

	applyBaseTendencies(ctx, idx)
	applyFilters(ctx, idx)
	applyBoundaryAvoidance(ctx, idx)
	ensureNonZeroDecision(ctx, idx)

	// Update the agent's perception memory from what it perceived this tick
	// (legacy ActualizaMemoria): perceived elements reset their "last" counter
	// to 0 and increment their "num" counter; the rest age by one tick.
	updatePerceptionMemory(ctx, idx)
}

// AgeMemory ages the perception/interaction memory of an agent by one tick
// (all "last" counters that are not -1 are incremented), WITHOUT recording any
// new perception. It is used for agents that skip the perception phase this
// tick (those in combat/courtship), so their memory keeps aging consistently,
// mirroring the legacy where ActualizaMemoria runs for every agent each tick.
func AgeMemory(w *world.World, idx int) {
	a := w.Agents
	cfg := w.Config
	slots := cfg.MemPerceptionSlots()
	base := idx * slots
	for s := 0; s < slots; s++ {
		mi := base + s
		if a.MemoryLastPerceived[mi] >= 0 {
			a.MemoryLastPerceived[mi]++
		}
		if a.MemoryLastInteracted[mi] >= 0 {
			a.MemoryLastInteracted[mi]++
		}
	}
}

// resetPerceivedThisTick (re)allocates and clears the per-slot "perceived this
// tick" buffer for the current agent.
func resetPerceivedThisTick(ctx *PerceptionContext, slots int) {
	if len(ctx.perceivedThisTick) < slots {
		ctx.perceivedThisTick = make([]bool, slots)
	}
	for s := 0; s < slots; s++ {
		ctx.perceivedThisTick[s] = false
	}
}

// markPerceived records that the current agent perceived the element at the
// given memory slot this tick.
func markPerceived(ctx *PerceptionContext, slot int) {
	if slot >= 0 && slot < len(ctx.perceivedThisTick) {
		ctx.perceivedThisTick[slot] = true
	}
}

// markPerceivedSubstrate records the perception of substrate s in memory.
//
// Decision (user, item 36, option B): for a MIXED substrate it marks the
// simple components (legacy ProveePercepcionesSustratos: HaySustratoEn marks
// PerSustratos[1..7] and never a mixed slot) AND the mixed substrate's own
// slot. The legacy has no mixed slot; keeping it is a deliberate extension so
// formulas using Memory*Per<Mixed> keep reacting. Simple substrates mark only
// themselves.
func markPerceivedSubstrate(ctx *PerceptionContext, cfg world.Config, s int) {
	markPerceived(ctx, cfg.MemSlotSubstrate(s))
	if cfg.IsMixedSubstrate(s) {
		for _, comp := range cfg.SubstrateComposition[s] {
			markPerceived(ctx, cfg.MemSlotSubstrate(comp.SimpleIdx))
		}
	}
}

// updatePerceptionMemory applies the legacy ActualizaMemoria perception update:
// for each memory slot, if perceived this tick set MemoryLastPerceived=0 and
// increment MemoryNumPerceived; otherwise age MemoryLastPerceived (when not -1).
// Interaction memory is updated separately, at interaction/action time.
func updatePerceptionMemory(ctx *PerceptionContext, idx int) {
	a := ctx.World.Agents
	cfg := ctx.World.Config
	slots := cfg.MemPerceptionSlots()
	base := idx * slots
	for s := 0; s < slots; s++ {
		mi := base + s
		if ctx.perceivedThisTick[s] {
			a.MemoryLastPerceived[mi] = 0
			a.MemoryNumPerceived[mi]++
		} else if a.MemoryLastPerceived[mi] >= 0 {
			a.MemoryLastPerceived[mi]++
		}
		// Age interaction memory too (interactions set their slot to 0 when
		// they happen, in the action phase).
		if a.MemoryLastInteracted[mi] >= 0 {
			a.MemoryLastInteracted[mi]++
		}
	}
}

// resetVectors zeroes out tendencies and VDecision for an agent.
func resetVectors(a *world.AgentArrays, idx int, numBehaviors int) {
	tendBase := idx * 8
	for d := 0; d < 8; d++ {
		a.Tendencies[tendBase+d] = 0
	}
	vdBase := idx * numBehaviors
	for b := 0; b < numBehaviors; b++ {
		a.VDecision[vdBase+b] = 0
	}
}

// resetInteractionAccumulators (re)allocates and zeroes the per-behavior
// interaction and tendency sum/count buffers for the current agent.
func resetInteractionAccumulators(ctx *PerceptionContext, numBehaviors int) {
	ctx.tendSum = [8]int32{}
	ctx.tendCount = [8]int32{}
	if len(ctx.interSum) < numBehaviors {
		ctx.interSum = make([]int32, numBehaviors)
		ctx.interCount = make([]int32, numBehaviors)
	}
	for b := 0; b < numBehaviors; b++ {
		ctx.interSum[b] = 0
		ctx.interCount[b] = 0
	}
}

// accumulateInteraction evaluates the interaction-matrix formula for every
// behavior of a single perceived element and adds each NON-ZERO result to the
// running per-behavior average. Like the legacy TPromediador, zero results do
// not count in the denominator. keyFn builds the registry key for a behavior.
// The evaluator environment must already be set for the perceiver and, when
// relevant, the observed element/contender.
func accumulateInteraction(ctx *PerceptionContext, keyFn func(behaviorIdx int) string, numBehaviors int) {
	for b := 0; b < numBehaviors; b++ {
		p := ctx.Formulas.Get(keyFn(b))
		if p == nil {
			continue // no configured cell: value 0, ignored by the average
		}
		val, err := ctx.Eval.RunProgramInt(p)
		if err != nil || val == 0 {
			continue
		}
		ctx.interSum[b] += int32(val)
		ctx.interCount[b]++
	}
}

// roundedAverage returns Round(sum/count) with banker's rounding (Pascal
// Round), or 0 when count is not positive.
func roundedAverage(sum, count int32) int32 {
	if count <= 0 {
		return 0
	}
	return int32(math.RoundToEven(float64(sum) / float64(count)))
}

// applyInteractionAverages writes the averaged interaction weights into the
// agent's VDecision (VDecision[b] = Round(sum/count) over the non-zero
// contributions). Behaviors with no non-zero contribution are left at 0.
func applyInteractionAverages(ctx *PerceptionContext, idx int) {
	cfg := ctx.World.Config
	vdBase := idx * cfg.NumBehaviors
	a := ctx.World.Agents
	for b := 0; b < cfg.NumBehaviors; b++ {
		a.VDecision[vdBase+b] += roundedAverage(ctx.interSum[b], ctx.interCount[b])
	}
}

// applyTendencyAverages writes the averaged attractiveness per relative
// direction into the agent's Tendencies (legacy PromediaTendencias[i].PromedioI:
// Round of the average of the non-zero attractivenesses). It must run before
// the base tendencies are added.
func applyTendencyAverages(ctx *PerceptionContext, idx int) {
	tendBase := idx * 8
	a := ctx.World.Agents
	for d := 0; d < 8; d++ {
		a.Tendencies[tendBase+d] += roundedAverage(ctx.tendSum[d], ctx.tendCount[d])
	}
}

// perceiveSubstrate accumulates the substrate contribution to tendencies and
// behavior probabilities from the substrates within perception radius (legacy
// ProveePercepcionesSustratos). It is split by the enfoque B optimization:
//
//   - CONSTANT substrates (attractiveness/radius/interaction independent of
//     state) are folded in via the precomputed SubstrateField in O(8) instead of
//     an O(radius²) per-agent sweep.
//   - DYNAMIC substrates (formulas depend on agent/world state or are
//     stochastic) are swept per-agent here, contributing ONLY their dynamic
//     parts so nothing the field already added is double counted.
//
// When neither a field nor a dynamic spec exists (nothing configured), the
// agent's current cell still contributes its interaction so simple setups work.
func perceiveSubstrate(ctx *PerceptionContext, idx int) {
	w := ctx.World
	a := w.Agents
	cfg := w.Config

	sx := int(a.PosX[idx])
	sy := int(a.PosY[idx])
	if sx < 0 || sx >= cfg.GridWidth || sy < 0 || sy >= cfg.GridHeight {
		return
	}
	substrateIdx := int(w.Substrates.Get(sx, sy))
	perceiverIdx := getPerceiverIndex(a, idx, cfg)

	hasField := ctx.SubstrateField.HasSubstrateField()
	hasDynamic := ctx.hasDynamicSubstrates(perceiverIdx)

	// The agent stands on this substrate → it perceives it.
	markPerceivedSubstrate(ctx, cfg, substrateIdx)

	// Constant case: fold the precomputed field (tendency + interaction +
	// memory of surrounding constant substrates).
	if hasField {
		ctx.SubstrateField.applyTo(ctx, idx, perceiverIdx, sx, sy)
	}

	// Dynamic case: per-agent sweep for the flagged substrates only.
	if hasDynamic {
		perceiveSubstrateDynamic(ctx, idx, perceiverIdx, sx, sy)
	}

	// Fallback: nothing precomputed and no dynamic spec → contribute the
	// current cell's interaction (simple or mixed) so basic configs still work.
	if !hasField && !hasDynamic {
		accumulateSubstrateInteractionAt(ctx, substrateIdx, perceiverIdx)
	}
}

// hasDynamicSubstrates reports whether any substrate needs a per-agent sweep for
// the given perceiver.
func (ctx *PerceptionContext) hasDynamicSubstrates(perceiverIdx int) bool {
	if perceiverIdx < 0 || perceiverIdx >= len(ctx.DynamicSubstrates) {
		return false
	}
	for _, spec := range ctx.DynamicSubstrates[perceiverIdx] {
		if spec != nil {
			return true
		}
	}
	return false
}

// perceiveSubstrateDynamic sweeps the cells within the largest dynamic radius
// around the agent and, for each cell whose substrate is flagged dynamic for
// this perceiver, contributes the dynamic parts (attractiveness tendency and/or
// interaction) exactly as the legacy per-cell sweep would, evaluating the
// per-agent formulas. Parts already handled by the constant field are skipped.
func perceiveSubstrateDynamic(ctx *PerceptionContext, idx, perceiverIdx, sx, sy int) {
	w := ctx.World
	a := w.Agents
	cfg := w.Config
	specs := ctx.DynamicSubstrates[perceiverIdx]

	// Determine the sweep radius: the max over dynamic substrates, evaluating
	// per-agent radii where needed. The agent env is already set by Perceive.
	maxR := 0.0
	// Reuse the per-context buffer: a make() here would allocate once per
	// agent per tick in the Hot Path.
	if cap(ctx.radiusBuf) < len(specs) {
		ctx.radiusBuf = make([]float64, len(specs))
	}
	radiusOf := ctx.radiusBuf[:len(specs)]
	for s, spec := range specs {
		radiusOf[s] = 0
		if spec == nil {
			continue
		}
		r := spec.Radius
		if spec.RadiusDynamic {
			r = float64(evalIntFormula(ctx.Formulas, ctx.Eval, SubstrateRadiusKey(s, perceiverIdx), 0))
		}
		r = cfg.ClampPerceptionRadius(r) // project max_perception_radius
		radiusOf[s] = r
		if r > maxR {
			maxR = r
		}
	}
	if maxR < 0 {
		return
	}

	aDir := a.Direction[idx]
	rInt := int(maxR + 0.999)
	for cy := sy - rInt; cy <= sy+rInt; cy++ {
		for cx := sx - rInt; cx <= sx+rInt; cx++ {
			if cx < 0 || cx >= cfg.GridWidth || cy < 0 || cy >= cfg.GridHeight {
				continue
			}
			cellSub := int(w.Substrates.Get(cx, cy))
			if cellSub < 0 || cellSub >= len(specs) {
				continue
			}
			spec := specs[cellSub]
			if spec == nil {
				continue // constant substrate, already in the field
			}
			dist := distance(float64(sx), float64(sy), float64(cx), float64(cy))
			if dist > radiusOf[cellSub] {
				continue
			}
			// This dynamic substrate is perceived from here.
			markPerceivedSubstrate(ctx, cfg, cellSub)

			// Dynamic attractiveness → directional tendency (attr/dist).
			if spec.AttrDynamic && dist > 0 {
				attr := evalIntFormula(ctx.Formulas, ctx.Eval, SubstrateAttractKey(cellSub, perceiverIdx), 0)
				if attr != 0 {
					wgt := int32(attr) / int32(math.Max(1, dist))
					accumulateTendency(ctx, aDir, float64(sx), float64(sy), float64(cx), float64(cy), wgt)
				}
			}

			// Dynamic interaction → one PromediaProbaDecision contribution,
			// composed the SAME way everywhere: simple substrate reads its own
			// cell; mixed substrate combines its components by fraction (legacy
			// GetInteraccionSustratos).
			if spec.InterDynamic {
				accumulateSubstrateInteractionAt(ctx, cellSub, perceiverIdx)
			}
		}
	}
}

// accumulateSubstrateInteractionAt contributes one substrate cell's interaction
// to the behavior-probability average, using the unified legacy criterion:
//   - Simple substrate → its own interaction formulas (one contribution).
//   - Mixed substrate → the fraction-weighted combination of its simple
//     components' formulas (legacy GetInteraccionSustratos for X>7), counting as
//     ONE perceived element overall.
//
// This is the single hot-path interaction rule, shared by the per-agent dynamic
// sweep and the no-precompute fallback, and it matches the Cold Path's
// composeMixedSubstrateInteraction so constant and dynamic paths agree.
func accumulateSubstrateInteractionAt(ctx *PerceptionContext, substrateIdx, perceiverIdx int) {
	cfg := ctx.World.Config
	if !cfg.IsMixedSubstrate(substrateIdx) {
		accumulateInteraction(ctx, func(b int) string {
			return InteractionKeySubstrate(substrateIdx, perceiverIdx, b)
		}, cfg.NumBehaviors)
		return
	}
	comps := cfg.SubstrateComposition[substrateIdx]
	for b := 0; b < cfg.NumBehaviors; b++ {
		combined := 0.0
		for _, comp := range comps {
			p := ctx.Formulas.Get(InteractionKeySubstrate(comp.SimpleIdx, perceiverIdx, b))
			if p == nil {
				continue
			}
			if val, err := ctx.Eval.RunProgramInt(p); err == nil {
				combined += float64(val) * comp.Fraction
			}
		}
		// One contribution for the whole mixed cell, ignored when zero.
		if v := int32(combined + 0.5); v != 0 { // round
			ctx.interSum[b] += v
			ctx.interCount[b]++
		}
	}
}

// perceiveResources queries the resource grid and accumulates tendencies + VDecision.
func perceiveResources(ctx *PerceptionContext, idx int) {
	w := ctx.World
	a := w.Agents
	r := w.Resources
	cfg := w.Config

	ax := a.PosX[idx]
	ay := a.PosY[idx]
	aDir := a.Direction[idx]
	perceiverIdx := getPerceiverIndex(a, idx, cfg)

	maxRadius := ctx.ResourceDynamic.queryRadius(perceiverIdx, ctx.ResourceRadii)
	if maxRadius < 0 {
		return
	}

	candidates := ctx.ResourceGrid.QueryRadiusExact(ax, ay, maxRadius+roundingMargin, r.PosX, r.PosY)
	vdBase := idx * cfg.NumBehaviors

	for _, rIdx := range candidates {
		rx := r.PosX[rIdx]
		ry := r.PosY[rIdx]
		dist := distance(ax, ay, rx, ry)
		resourceType := int(r.TypeID[rIdx])

		// Oviposition sites (negative TypeID) are the legacy dynamic element 5:
		// they use the extra table row instead of a nutrient row.
		row := ResourceRow(r.TypeID[rIdx], cfg.NumResourceTypes)
		radiusKey := row*cfg.NumPrototypes + perceiverIdx
		if radiusKey < 0 || radiusKey >= len(ctx.ResourceRadii) {
			continue
		}

		// Dynamic formulas read the resource's variables (DynamicElementLevel,
		// Quality); the perceiver's variables are already set by Perceive.
		varsSet := false
		radius := ctx.ResourceRadii[radiusKey]
		if k := ctx.ResourceDynamic.radiusKey(radiusKey); k != "" {
			ctx.EnvBuilder.SetResourceVars(w, int(rIdx))
			varsSet = true
			radius = cfg.ClampPerceptionRadius(float64(evalIntFormula(ctx.Formulas, ctx.Eval, k, int(radius))))
		}
		if dist > radius {
			continue
		}

		var attractiveness int32
		if k := ctx.ResourceDynamic.attrKey(radiusKey); k != "" {
			if !varsSet {
				ctx.EnvBuilder.SetResourceVars(w, int(rIdx))
				varsSet = true
			}
			attractiveness = distanceFalloff(evalIntFormula(ctx.Formulas, ctx.Eval, k, 0), dist)
		} else {
			attractiveness = getResourceAttractiveness(ctx, radiusKey, dist)
		}
		accumulateTendency(ctx, aDir, ax, ay, rx, ry, attractiveness)

		// Accumulate this source's interaction-matrix contribution to every
		// behavior (legacy PromediaProbaDecision). Expose the element's
		// variables so formulas can reference DynamicElementLevel/Quality.
		// Perceived this source type this tick (only real nutrient sources
		// have a memory slot; oviposition sites do not).
		if resourceType >= 0 && resourceType < cfg.NumResourceTypes {
			markPerceived(ctx, cfg.MemSlotSource(resourceType))
		}
		if !varsSet {
			ctx.EnvBuilder.SetResourceVars(w, int(rIdx))
		}
		accumulateInteraction(ctx, func(b int) string {
			return InteractionKeySource(row, perceiverIdx, b)
		}, cfg.NumBehaviors)
	}
	_ = vdBase
}

// perceiveAgents queries the agent grid and accumulates attractiveness-driven
// tendencies and interaction weights. Contiguity (contender/mate/source
// available) is NOT decided here: see contiguousAdults and applyFilters.
func perceiveAgents(ctx *PerceptionContext, idx int) {
	w := ctx.World
	a := w.Agents
	cfg := w.Config

	ax := a.PosX[idx]
	ay := a.PosY[idx]
	aDir := a.Direction[idx]
	perceiverIdx := getPerceiverIndex(a, idx, cfg)

	maxRadius := ctx.AgentDynamic.queryRadius(perceiverIdx, ctx.AgentRadii)
	if maxRadius < 0 {
		return
	}

	candidates := ctx.AgentGrid.QueryRadiusExact(ax, ay, maxRadius+roundingMargin, a.PosX, a.PosY)

	for _, cIdx := range candidates {
		if cIdx == int32(idx) || int(cIdx) >= a.Count {
			continue
		}

		cx := a.PosX[cIdx]
		cy := a.PosY[cIdx]
		dist := distance(ax, ay, cx, cy)

		observedIdx := getPerceiverIndex(a, int(cIdx), cfg)
		radiusKey := observedIdx*cfg.NumPrototypes + perceiverIdx
		if radiusKey >= len(ctx.AgentRadii) {
			continue
		}

		// Dynamic formulas read the observed agent's variables (Contender*);
		// the perceiver's variables are already set by Perceive.
		varsSet := false
		radius := ctx.AgentRadii[radiusKey]
		if k := ctx.AgentDynamic.radiusKey(radiusKey); k != "" {
			ctx.EnvBuilder.SetContenderVars(w, int(cIdx))
			varsSet = true
			radius = cfg.ClampPerceptionRadius(float64(evalIntFormula(ctx.Formulas, ctx.Eval, k, int(radius))))
		}
		if dist > radius {
			continue
		}

		var attractiveness int32
		if k := ctx.AgentDynamic.attrKey(radiusKey); k != "" {
			if !varsSet {
				ctx.EnvBuilder.SetContenderVars(w, int(cIdx))
				varsSet = true
			}
			attractiveness = distanceFalloff(evalIntFormula(ctx.Formulas, ctx.Eval, k, 0), dist)
		} else {
			attractiveness = getAgentAttractiveness(ctx, radiusKey, dist)
		}
		accumulateTendency(ctx, aDir, ax, ay, cx, cy, attractiveness)

		// Perceived this observed prototype this tick.
		markPerceived(ctx, cfg.MemSlotPrototype(observedIdx))

		// Accumulate this observed agent's interaction-matrix contribution to
		// every behavior (legacy PromediaProbaDecision). Expose the observed
		// agent as the "contender" so formulas can reference Contender* vars.
		if !varsSet {
			ctx.EnvBuilder.SetContenderVars(w, int(cIdx))
		}
		accumulateInteraction(ctx, func(b int) string {
			return InteractionKeyAgent(observedIdx, perceiverIdx, b)
		}, cfg.NumBehaviors)
	}

}

// Decision (item 18, user): the former fight/court "detection boosts" were not
// part of the legacy and were removed; fight/court weights come only from the
// interaction matrices, gated by contiguity filters.
//
// contiguousAdults reports whether a contiguous adult (rounded distance <= 1,
// any situation, like the legacy HayMachos/HayHembras) is a contender and
// whether one is a potential mate (opposite sex). It is independent of the
// perception radius, as in the legacy, where contiguity is tracked in the same
// loop but not gated by the radius. The perceiver must itself be sexed.
func contiguousAdults(w *world.World, idx int, grid *spatial.Grid) (hasContender, hasMate bool) {
	a := w.Agents
	if grid == nil || (a.Sex[idx] != world.SexMale && a.Sex[idx] != world.SexFemale) {
		return false, false
	}
	ax, ay := a.PosX[idx], a.PosY[idx]
	for _, cIdx := range grid.QueryRadiusExact(ax, ay, contiguousQueryRadius, a.PosX, a.PosY) {
		if cIdx == int32(idx) || int(cIdx) >= a.Count || a.StageID[cIdx] != -1 {
			continue
		}
		if a.Sex[cIdx] != world.SexMale && a.Sex[cIdx] != world.SexFemale {
			continue
		}
		if distance(ax, ay, a.PosX[cIdx], a.PosY[cIdx]) > contiguousDistance {
			continue
		}
		hasContender = true
		if isOppositeSex(a.Sex[idx], a.Sex[cIdx]) {
			hasMate = true
		}
	}
	return hasContender, hasMate
}

// applyBaseTendencies evaluates the base tendency formulas for the agent's prototype/stage.
// There are no base decision-weight formulas (the former "vdecision.*" loop was
// dead code with no legacy counterpart): VDecision comes only from the
// interaction matrices (applyInteractionAverages).
func applyBaseTendencies(ctx *PerceptionContext, idx int) {
	w := ctx.World
	a := w.Agents
	cfg := w.Config
	tendBase := idx * 8

	perceiverIdx := getPerceiverIndex(a, idx, cfg)

	// Tendency keys use the 0-based engine slot (DirNW=0..DirSE=7), matching
	// how compileTendencies registers them.
	for d := 0; d < 8; d++ {
		p := ctx.Formulas.Get(TendencyKey(perceiverIdx, d))
		if p != nil {
			val, err := ctx.Eval.RunProgramInt(p)
			if err == nil {
				a.Tendencies[tendBase+d] += int32(val)
			}
		}
	}
}

// applyFilters zeroes out behaviors that are unavailable given current state.
// This mirrors the legacy's VDecision filtering logic from ProveePercepciones.
func applyFilters(ctx *PerceptionContext, idx int) {
	w := ctx.World
	a := w.Agents
	cfg := w.Config
	vdBase := idx * cfg.NumBehaviors
	ref := ctx.Ref

	fightDisplayIdx := cfg.BehaviorIdx(world.BehOffFightAttack)
	fightEscalateIdx := cfg.BehaviorIdx(world.BehOffFightDefend)
	courtDisplayIdx := cfg.BehaviorIdx(world.BehOffCourtDisplay)
	courtEscalateIdx := cfg.BehaviorIdx(world.BehOffCourtEscalate)
	ovipositIdx := cfg.BehaviorIdx(world.BehOffOviposit)
	// --- Disable feeding without a contiguous source of that type, or if the
	// reserve is at max (legacy: not HayDinamicos[n] or reserve = maximum) ---
	for n := 0; n < cfg.NumResourceTypes && n < cfg.NumNutrients; n++ {
		feedIdx := behaviorOffsetFeed + n
		if feedIdx >= cfg.NumBehaviors {
			continue
		}
		noSource := ctx.ResourceGrid == nil ||
			contiguousSource(w, a.PosX[idx], a.PosY[idx], a.Direction[idx], int32(n), false, true, ctx.ResourceGrid) < 0
		atMax := ref != nil && n < len(ref.MaxReserves) &&
			a.Reserves[idx*cfg.NumNutrients+n] >= ref.MaxReserves[n]
		if noSource || atMax {
			a.VDecision[vdBase+feedIdx] = 0
		}
	}

	// --- Disable fight/courtship without a contiguous contender/mate (legacy
	// HayContrincante / HayPareja) ---
	hasContender, hasMate := contiguousAdults(w, idx, ctx.AgentGrid)
	if !hasContender {
		zeroIfValid(a.VDecision, vdBase+fightDisplayIdx)
		zeroIfValid(a.VDecision, vdBase+fightEscalateIdx)
	}
	if !hasMate {
		zeroIfValid(a.VDecision, vdBase+courtDisplayIdx)
		zeroIfValid(a.VDecision, vdBase+courtEscalateIdx)
	}

	// --- Disable fight if in refractory period ---
	if ref != nil && ref.RefractoryCombat > 0 {
		memBase := idx * cfg.NumBehaviors
		// Check last retreat and last win-fight memory.
		retreatBehavior := cfg.BehaviorIdx(world.BehOffFightRetreat)
		if retreatBehavior < cfg.NumBehaviors {
			lastRetreat := a.MemoryLastBehavior[memBase+retreatBehavior]
			if lastRetreat >= 0 && lastRetreat < int32(ref.RefractoryCombat) {
				zeroIfValid(a.VDecision, vdBase+fightDisplayIdx)
				zeroIfValid(a.VDecision, vdBase+fightEscalateIdx)
			}
		}
	}

	// --- Disable courtship if in refractory period ---
	// Triggered by an actual COPULATION (LastCopulation), not by a rejection.
	// This corrects the legacy bug where the courtship refractory read the
	// "reject" memory slot instead of the copulation one.
	if ref != nil && ref.RefractoryCourtship > 0 {
		lastCopulate := a.LastCopulation[idx]
		if lastCopulate >= 0 && lastCopulate < int32(ref.RefractoryCourtship) {
			zeroIfValid(a.VDecision, vdBase+courtDisplayIdx)
			zeroIfValid(a.VDecision, vdBase+courtEscalateIdx)
		}
	}

	// --- Disable escalate if no display weight exists ---
	if a.VDecision[vdBase+fightDisplayIdx] == 0 {
		a.VDecision[vdBase+fightEscalateIdx] = 0
	}
	if a.VDecision[vdBase+courtDisplayIdx] == 0 {
		a.VDecision[vdBase+courtEscalateIdx] = 0
	}

	// --- Disable oviposition for males, if no fertilized eggs, or if there is
	// nowhere to deposit them. The legacy allows laying into a contiguous
	// oviposition site OR onto a contiguous adult agent (carried eggs), so
	// oviposition is only vetoed when NEITHER carrier is available. ---
	if ovipositIdx < cfg.NumBehaviors {
		// Accepted difference from the legacy (item 33, user decision C): the
		// legacy vetoes oviposition unless an oviposition SITE is contiguous
		// (HayDinamicos[5]); the carrier-agent path is only reachable there as a
		// fallback. Here any contiguous adult also enables it, so after a
		// copulation the female often lays onto her mate. Measured effect
		// (8 runs, 300 cycles, docs/validacion/README.md): about twice the
		// eggs and hatchings of the legacy. Restricting this to sites
		// reproduces the legacy population.
		hasCarrier := (hasContender && !cfg.OvipositSitesOnly) || (ctx.ResourceGrid != nil &&
			contiguousSource(w, a.PosX[idx], a.PosY[idx], a.Direction[idx],
				world.ResourceTypeOvipositionSite, true, true, ctx.ResourceGrid) >= 0)
		// Decision (item 19.1): the legacy fertilizes on demand when laying, so
		// a female can lay if she retains fertilized eggs OR can fertilize some
		// now (unfertilized gametes and stored sperm packs).
		canLay := a.FertilizedCount(idx) > 0 ||
			(a.GametesCount[idx] > 0 && len(a.SpermPacks[idx]) > 0)
		if a.Sex[idx] == world.SexMale || !canLay || !hasCarrier {
			a.VDecision[vdBase+ovipositIdx] = 0
		}
	}

	// --- Disable fight and courtship when reserves are critical ---
	if ref != nil {
		isCritical := false
		reserveBase := idx * cfg.NumNutrients
		for n := 0; n < cfg.NumNutrients; n++ {
			if n < len(ref.CriticalReserves) && a.Reserves[reserveBase+n] < ref.CriticalReserves[n] {
				isCritical = true
				break
			}
		}
		if isCritical {
			zeroIfValid(a.VDecision, vdBase+fightDisplayIdx)
			zeroIfValid(a.VDecision, vdBase+fightEscalateIdx)
			zeroIfValid(a.VDecision, vdBase+courtDisplayIdx)
			zeroIfValid(a.VDecision, vdBase+courtEscalateIdx)
		}
	} else if isReserveCritical(a, idx, cfg) {
		zeroIfValid(a.VDecision, vdBase+fightDisplayIdx)
		zeroIfValid(a.VDecision, vdBase+fightEscalateIdx)
		zeroIfValid(a.VDecision, vdBase+courtDisplayIdx)
		zeroIfValid(a.VDecision, vdBase+courtEscalateIdx)
	}

	// --- Clamp negative values to 0 ---
	for b := 0; b < cfg.NumBehaviors; b++ {
		if a.VDecision[vdBase+b] < 0 {
			a.VDecision[vdBase+b] = 0
		}
	}
}

// applyBoundaryAvoidance zeroes tendencies that would move the agent outside the grid.
func applyBoundaryAvoidance(ctx *PerceptionContext, idx int) {
	w := ctx.World
	a := w.Agents
	cfg := w.Config
	tendBase := idx * 8

	x := a.PosX[idx]
	y := a.PosY[idx]
	speed := float64(a.Speed[idx])
	dir := a.Direction[idx]

	maxX := float64(cfg.GridWidth) - 1
	maxY := float64(cfg.GridHeight) - 1

	atBoundary := x <= speed || x >= maxX-speed || y <= speed || y >= maxY-speed
	if !atBoundary {
		return
	}

	// Add 1 to all tendencies to eliminate zeros before blocking (legacy behavior).
	for d := 0; d < 8; d++ {
		a.Tendencies[tendBase+d] += 1
	}

	// Block directions that would exit bounds.
	for relDir := 0; relDir < 8; relDir++ {
		absDir := absoluteDirection(dir, uint8(relDir+1))
		dx := dirDeltaX[absDir]
		dy := dirDeltaY[absDir]

		newX := x + float64(dx)*speed
		newY := y + float64(dy)*speed

		if newX < 0 || newX > maxX || newY < 0 || newY > maxY {
			a.Tendencies[tendBase+relDir] = 0
		}
	}
}

// ensureNonZeroDecision forces at least movement if all VDecision weights are zero.
func ensureNonZeroDecision(ctx *PerceptionContext, idx int) {
	a := ctx.World.Agents
	cfg := ctx.World.Config
	vdBase := idx * cfg.NumBehaviors

	for b := 0; b < cfg.NumBehaviors; b++ {
		if a.VDecision[vdBase+b] > 0 {
			return
		}
	}
	a.VDecision[vdBase] = 1 // Force movement.
}

// --- Utility helpers ---

// getPerceiverIndex returns the unified index of an agent in the prototype listing.
func getPerceiverIndex(a *world.AgentArrays, idx int, cfg world.Config) int {
	if stageID := a.StageID[idx]; stageID >= 0 {
		return int(stageID)
	}
	// PrototypeID is the DB id - 1, not an index within the sex: convert it
	// through the explicit mapping in Config.
	return cfg.PerceiverIndexOfProto(a.Sex[idx] != world.SexMale, a.PrototypeID[idx])
}

// relativeDirection computes which of the 8 directional buckets a target point
// falls into, relative to the agent's facing direction. Returns -1 if overlapping.
func relativeDirection(agentDir uint8, ax, ay, tx, ty float64) int {
	dx := tx - ax
	dy := ty - ay
	if dx == 0 && dy == 0 {
		return -1
	}
	absDir := computeAbsoluteDirection(dx, dy)
	return absoluteToRelative(agentDir, absDir)
}

// computeAbsoluteDirection returns the cardinal direction (1-8) from deltas.
func computeAbsoluteDirection(dx, dy float64) uint8 {
	adx := math.Abs(dx)
	ady := math.Abs(dy)

	if ady >= 2*adx+1 {
		if dy < 0 {
			return 2 // N
		}
		return 7 // S
	}
	if adx >= 2*ady+1 {
		if dx < 0 {
			return 4 // W
		}
		return 5 // E
	}
	if dx < 0 && dy < 0 {
		return 1 // NW
	}
	if dx > 0 && dy < 0 {
		return 3 // NE
	}
	if dx < 0 && dy > 0 {
		return 6 // SW
	}
	return 8 // SE
}

// absoluteToRelative converts an absolute direction to a relative direction index (0-7).
func absoluteToRelative(agentDir, absDir uint8) int {
	angAgent := dirAngleTable[agentDir]
	angTarget := dirAngleTable[absDir]
	relAngle := (angTarget - angAgent + 8) % 8
	return angleRelTable[relAngle]
}

// absoluteDirection converts a facing + relative direction to an absolute direction code.
func absoluteDirection(agentDir uint8, relDir uint8) uint8 {
	angAgent := dirAngleTable[agentDir]
	relAngle := dirAngleTable[relDir]
	absAngle := (angAgent + relAngle) % 8
	return angleDirTable[absAngle]
}

// --- Small helpers to reduce cognitive complexity ---

// roundingMargin widens exact spatial queries so that every element whose
// ROUNDED distance is <= R is returned: round(d) <= R holds for d < R+0.5.
const roundingMargin = 0.5

// distance is the legacy Distancia: Round(Sqrt(dx²+dy²)) with banker's
// rounding (Pascal Round). It is an integer-valued float64. With integer
// positions the square root is never exactly x.5, so ties cannot occur.
// Perception radii, attractiveness falloff and contiguity (<= 1) all use it,
// so radius 1 sees the 8 neighbours and radius 3 sees the legacy disc.
func distance(x1, y1, x2, y2 float64) float64 {
	dx := x2 - x1
	dy := y2 - y1
	return math.RoundToEven(math.Sqrt(dx*dx + dy*dy))
}

func maxFloat64(s []float64) float64 {
	m := 0.0
	for _, v := range s {
		if v > m {
			m = v
		}
	}
	return m
}

// distanceFalloff divides an attractiveness by the distance (min 1), the legacy
// attenuation shared by the constant and dynamic paths.
func distanceFalloff(attr int32, dist float64) int32 {
	if dist > 0 && attr != 0 {
		attr /= int32(math.Max(1, dist))
	}
	return attr
}

func getResourceAttractiveness(ctx *PerceptionContext, radiusKey int, dist float64) int32 {
	if radiusKey < 0 || radiusKey >= len(ctx.ResourceAttr) {
		return 0
	}
	attr := ctx.ResourceAttr[radiusKey]
	if dist > 0 && attr != 0 {
		attr /= int32(math.Max(1, dist))
	}
	return attr
}

// getAgentAttractiveness reads the configured agent-to-agent attractiveness
// from the perception context (populated from the attractiveness_agents table),
// falling off with distance. Returns 0 when no attraction is configured, so by
// default agents do NOT attract each other.
func getAgentAttractiveness(ctx *PerceptionContext, radiusKey int, dist float64) int32 {
	if radiusKey < 0 || radiusKey >= len(ctx.AgentAttr) {
		return 0
	}
	attr := ctx.AgentAttr[radiusKey]
	if dist > 0 && attr != 0 {
		attr /= int32(math.Max(1, dist))
	}
	return attr
}

// accumulateTendency adds one element's attractiveness to the average of its
// relative direction. Zero attractivenesses are ignored (TPromediador).
func accumulateTendency(ctx *PerceptionContext, aDir uint8, ax, ay, tx, ty float64, attr int32) {
	if attr == 0 {
		return
	}
	dir := relativeDirection(aDir, ax, ay, tx, ty)
	if dir >= 0 && dir < 8 {
		ctx.tendSum[dir] += attr
		ctx.tendCount[dir]++
	}
}

func clampPositive(v int32) int32 {
	if v < 0 {
		return 0
	}
	return v
}

func isReserveCritical(a *world.AgentArrays, idx int, cfg world.Config) bool {
	for n := 0; n < cfg.NumNutrients; n++ {
		if a.Reserves[idx*cfg.NumNutrients+n] < criticalReserveLevel {
			return true
		}
	}
	return false
}

// zeroIfValid zeroes slice[idx] when idx is inside the slice. idx is the
// ABSOLUTE index into the per-agent flat array (vdBase + behavior). An earlier
// version also required idx < NumBehaviors, so only agent 0 was ever filtered
// (item 33).
func zeroIfValid(slice []int32, idx int) {
	if idx >= 0 && idx < len(slice) {
		slice[idx] = 0
	}
}
