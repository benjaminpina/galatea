package systems

import (
	"galatea/engine/internal/kernel/formulas"
	"galatea/engine/internal/kernel/world"
)

// Registry keys of the per-sex gamete maximum.
const (
	MaxGametesKeyM = "reproduction.max_gametes.M" // max_sperm_packs_formula
	MaxGametesKeyF = "reproduction.max_gametes.F" // max_eggs_formula
)

// AgentRef holds dynamically-evaluated reference values for a single agent.
// These are recalculated every tick (or as needed) using the formula engine,
// mirroring the legacy TMediador.ProveeValoresReferencia behavior.
type AgentRef struct {
	Longevity           int32
	RefractoryCombat    int32
	RefractoryCourtship int32
	Speed               int32
	MaxReserves         []int32 // per nutrient
	OptimalReserves     []int32 // per nutrient
	CriticalReserves    []int32 // per nutrient
	MinReserves         []int32 // per nutrient
	MaxGametes          int32
	GameteCosts         []int32 // per nutrient
	BehaviorCosts       []int32 // flat: [behavior * numNutrients + nutrient]
	FeedingGains        []int32 // per nutrient: units taken when feeding from that source
	// Offspring sex ratio, taken from the prototype (females carry the
	// meaningful ratio; the legacy reads it from the mother's prototype).
	SexRatioMales   int32
	SexRatioFemales int32

	// keys caches the registry keys EvalRefValues looks up, built on first use
	// (they depend only on the project's dimensions). See refKeys.
	keys *refKeys
}

// refKeys holds the formula-registry keys used by EvalRefValues. Building them
// with string concatenation on every call (several times per agent per tick)
// dominated the tick cost, so they are built once per AgentRef.
type refKeys struct {
	numNutrients, numBehaviors, numSubstrates int

	proto        [][5]string // [protoID]{longevity, refr. combat, refr. courtship, ratio M, ratio F}
	metabolism   [][4]string // [nutrient]{min, critical, optimal, max}
	feedingGain  []string    // [nutrient]
	gameteCost   [2][]string // [0]=M, [1]=F; each [nutrient]
	behaviorCost []string    // [behavior*numNutrients+nutrient]
	velocity     []string    // [substrateIdx]

	// all lists every key above (plus the gamete maximum). needsVars caches
	// whether any of them holds a non-constant formula; it is recomputed when
	// the registry changes (varsReg/varsVersion). When false, EvalRefValues
	// skips SetAgentVars: no reference formula reads a variable, so building
	// the agent environment would be pure cost.
	all         []string
	needsVars   bool
	varsReg     *formulas.Registry
	varsVersion int
}

// needsAgentVars reports whether any reference formula in reg depends on
// variables or randomness (cached per registry version).
func (k *refKeys) needsAgentVars(reg *formulas.Registry) bool {
	if k.varsReg != reg || k.varsVersion != reg.Version() {
		k.needsVars = reg.AnyDynamic(k.all)
		k.varsReg, k.varsVersion = reg, reg.Version()
	}
	return k.needsVars
}

func newRefKeys(cfg world.Config) *refKeys {
	k := &refKeys{
		numNutrients: cfg.NumNutrients, numBehaviors: cfg.NumBehaviors, numSubstrates: cfg.NumSubstrates,
	}
	for p := 0; p < cfg.NumPrototypes; p++ {
		pk := "prototype." + itoa(p) + "."
		k.proto = append(k.proto, [5]string{
			pk + "longevity", pk + "refractory_combat", pk + "refractory_courtship",
			pk + "sex_ratio_males", pk + "sex_ratio_females"})
	}
	for n := 0; n < cfg.NumNutrients; n++ {
		mk := "metabolism." + itoa(n) + "."
		k.metabolism = append(k.metabolism, [4]string{mk + "min", mk + "critical", mk + "optimal", mk + "max"})
		k.feedingGain = append(k.feedingGain, "feeding_gain."+itoa(n))
		k.gameteCost[0] = append(k.gameteCost[0], "gamete_cost.M."+itoa(n))
		k.gameteCost[1] = append(k.gameteCost[1], "gamete_cost.F."+itoa(n))
	}
	for b := 0; b < cfg.NumBehaviors; b++ {
		for n := 0; n < cfg.NumNutrients; n++ {
			k.behaviorCost = append(k.behaviorCost, "behavior_cost."+itoa(b)+"."+itoa(n))
		}
	}
	for s := 0; s < cfg.NumSubstrates; s++ {
		k.velocity = append(k.velocity, "substrate_velocity."+itoa(s))
	}
	k.all = append(k.all, MaxGametesKeyM, MaxGametesKeyF)
	for _, pk := range k.proto {
		k.all = append(k.all, pk[:]...)
	}
	for _, mk := range k.metabolism {
		k.all = append(k.all, mk[:]...)
	}
	k.all = append(k.all, k.feedingGain...)
	k.all = append(k.all, k.gameteCost[0]...)
	k.all = append(k.all, k.gameteCost[1]...)
	k.all = append(k.all, k.behaviorCost...)
	k.all = append(k.all, k.velocity...)
	return k
}

// matches reports whether the cached keys were built for cfg's dimensions.
func (k *refKeys) matches(cfg world.Config) bool {
	return k != nil && k.numNutrients == cfg.NumNutrients &&
		k.numBehaviors == cfg.NumBehaviors && k.numSubstrates == cfg.NumSubstrates &&
		len(k.proto) == cfg.NumPrototypes
}

// NewAgentRef creates an AgentRef with pre-allocated slices.
func NewAgentRef(numNutrients, numBehaviors int) *AgentRef {
	return &AgentRef{
		Longevity:           1000,
		RefractoryCombat:    10,
		RefractoryCourtship: 10,
		Speed:               1,
		SexRatioMales:       50,
		SexRatioFemales:     50,
		MaxReserves:         make([]int32, numNutrients),
		OptimalReserves:     make([]int32, numNutrients),
		CriticalReserves:    make([]int32, numNutrients),
		MinReserves:         make([]int32, numNutrients),
		MaxGametes:          10,
		GameteCosts:         make([]int32, numNutrients),
		BehaviorCosts:       make([]int32, numBehaviors*numNutrients),
		FeedingGains:        make([]int32, numNutrients),
	}
}

// EvalRefValues evaluates all formula-based reference values for the agent at idx.
// It uses the formula registry to look up compiled formulas and the evaluator
// (with agent variables already set) to compute them.
//
// Formula key patterns:
//   - "metabolism.<nutrientIdx>.min", ".critical", ".optimal", ".max"
//   - "prototype.<protoIdx>.longevity", ".refractory_combat", ".refractory_courtship",
//     ".sex_ratio_males", ".sex_ratio_females"
//   - "behavior_cost.<behaviorIdx>.<nutrientIdx>"
//   - "gamete_cost.<M|F>.<nutrientIdx>"
//   - "reproduction.max_gametes.M" / ".F" (per sex)
//   - "substrate_velocity.<substrateIdx>" (0-based index)
func EvalRefValues(
	w *world.World,
	idx int,
	reg *formulas.Registry,
	eval *formulas.Evaluator,
	envBuilder *formulas.EnvBuilder,
	ref *AgentRef,
) {
	a := w.Agents
	cfg := w.Config

	envBuilder.SetWorldVars(w)

	if !ref.keys.matches(cfg) {
		ref.keys = newRefKeys(cfg)
	}
	keys := ref.keys

	// Set agent variables in the evaluator, but only when some reference
	// formula can read them. Every other formula-evaluating system sets the
	// variables it needs itself, so none relies on this call leaving them set.
	// Mixed-substrate velocity composes the same velocity keys, already in all.
	if keys.needsAgentVars(reg) {
		envBuilder.SetAgentVars(w, idx)
	}

	// Prototype-level formulas.
	protoID := int(a.PrototypeID[idx])
	if protoID >= 0 {
		var pk [5]string
		if protoID < len(keys.proto) {
			pk = keys.proto[protoID]
		} else {
			base := "prototype." + itoa(protoID) + "."
			pk = [5]string{base + "longevity", base + "refractory_combat", base + "refractory_courtship",
				base + "sex_ratio_males", base + "sex_ratio_females"}
		}
		ref.Longevity = evalIntFormula(reg, eval, pk[0], int(ref.Longevity))
		ref.RefractoryCombat = evalIntFormula(reg, eval, pk[1], int(ref.RefractoryCombat))
		ref.RefractoryCourtship = evalIntFormula(reg, eval, pk[2], int(ref.RefractoryCourtship))
		ref.SexRatioMales = evalIntFormula(reg, eval, pk[3], int(ref.SexRatioMales))
		ref.SexRatioFemales = evalIntFormula(reg, eval, pk[4], int(ref.SexRatioFemales))
	}

	// Metabolism per nutrient.
	for n := 0; n < cfg.NumNutrients; n++ {
		mk := &keys.metabolism[n]
		// Default minimum 1 (nutrient without a metabolism row): death by
		// starvation is "reserve < min", so a minimum of 0 would disable it.
		ref.MinReserves[n] = evalIntFormula(reg, eval, mk[0], 1)
		ref.CriticalReserves[n] = evalIntFormula(reg, eval, mk[1], 10)
		ref.OptimalReserves[n] = evalIntFormula(reg, eval, mk[2], 50)
		ref.MaxReserves[n] = evalIntFormula(reg, eval, mk[3], 100)
	}

	// Feeding gains per nutrient: how many units are taken when feeding from
	// that nutrient's source (legacy Ganancia<Nutriente>). Default 10.
	for n := 0; n < cfg.NumNutrients; n++ {
		ref.FeedingGains[n] = evalIntFormula(reg, eval, keys.feedingGain[n], 10)
	}

	// Gamete costs per nutrient, keyed by the agent's sex ("M"/"F"). This
	// respects per-sex configuration from the gamete_costs table.
	sexKeys := keys.gameteCost[0]
	if a.Sex[idx] == world.SexFemale {
		sexKeys = keys.gameteCost[1]
	}
	for n := 0; n < cfg.NumNutrients; n++ {
		ref.GameteCosts[n] = evalIntFormula(reg, eval, sexKeys[n], 5)
	}
	// Males cap gametes (sperm packs) with max_sperm_packs_formula, females
	// (eggs) with max_eggs_formula (legacy ProveeValoresReferencia:
	// MaximoPaquetes vs MaximoHuevos).
	maxKey := MaxGametesKeyM
	if a.Sex[idx] == world.SexFemale {
		maxKey = MaxGametesKeyF
	}
	ref.MaxGametes = evalIntFormula(reg, eval, maxKey, 10)

	// Behavior costs per behavior × nutrient.
	for b := 0; b < cfg.NumBehaviors; b++ {
		for n := 0; n < cfg.NumNutrients; n++ {
			defaultCost := 1
			if b == 1 { // Rest has no cost.
				defaultCost = 0
			}
			// Court_Copulate is a new cost-only column (item 22): free by
			// default so databases without it keep their previous behavior.
			if b == cfg.BehaviorIdx(world.BehOffCourtCopulate) {
				defaultCost = 0
			}
			i := b*cfg.NumNutrients + n
			ref.BehaviorCosts[i] = evalIntFormula(reg, eval, keys.behaviorCost[i], defaultCost)
		}
	}

	// Substrate velocity (based on the current substrate). For a MIXED
	// substrate, the velocity is the weighted combination of its component
	// simple substrates' velocities (legacy VelocidadSustrato mixto).
	subX := int(a.PosX[idx])
	subY := int(a.PosY[idx])
	if subX >= 0 && subX < cfg.GridWidth && subY >= 0 && subY < cfg.GridHeight {
		subIdx := int(w.Substrates.Get(subX, subY))
		ref.Speed = substrateVelocityKeyed(reg, eval, cfg, subIdx, keys)
	}
}

// substrateVelocity returns the velocity for a substrate index, resolving mixed
// substrates as the weighted sum of their components' velocities (rounded).
func substrateVelocity(reg *formulas.Registry, eval *formulas.Evaluator, cfg world.Config, subIdx int) int32 {
	return substrateVelocityKeyed(reg, eval, cfg, subIdx, nil)
}

// velocityKey returns the registry key of a simple substrate's velocity,
// from the cache when available.
func velocityKey(keys *refKeys, subIdx int) string {
	if keys != nil && subIdx >= 0 && subIdx < len(keys.velocity) {
		return keys.velocity[subIdx]
	}
	return "substrate_velocity." + itoa(subIdx)
}

// substrateVelocityKeyed is substrateVelocity using cached keys (nil = build).
func substrateVelocityKeyed(reg *formulas.Registry, eval *formulas.Evaluator, cfg world.Config, subIdx int, keys *refKeys) int32 {
	if !cfg.IsMixedSubstrate(subIdx) {
		return evalIntFormula(reg, eval, velocityKey(keys, subIdx), 1)
	}
	total := 0.0
	for _, comp := range cfg.SubstrateComposition[subIdx] {
		v := evalIntFormula(reg, eval, velocityKey(keys, comp.SimpleIdx), 1)
		total += float64(v) * comp.Fraction
	}
	speed := int32(total + 0.5) // round
	if speed < 1 {
		speed = 1 // A stationary agent would never move; keep a floor of 1.
	}
	return speed
}

// evalIntFormula evaluates a formula by key, returning defaultVal if not found or on error.
func evalIntFormula(reg *formulas.Registry, eval *formulas.Evaluator, key string, defaultVal int) int32 {
	p := reg.Get(key)
	if p == nil {
		return int32(defaultVal)
	}
	result, err := eval.RunProgramInt(p)
	if err != nil {
		return int32(defaultVal)
	}
	return int32(result)
}

// itoa is a minimal int-to-string for hot path use.
func itoa(n int) string {
	if n < 0 {
		return "-" + itoa(-n)
	}
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}
