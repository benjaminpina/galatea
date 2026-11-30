package systems

import (
	"math"

	"galatea/engine/internal/kernel/world"
)

// ReproductionConfig holds the parameters for reproduction mechanics.
type ReproductionConfig struct {
	// LegacySpermRounding reproduces the legacy sperm-pack decay (plain
	// Round(x*rate), no floor of 1): packs whose remainder is below 0.5/rate
	// never deplete and hold their spermatheca slot forever. Validation option
	// (docs/validacion, item 48); off by default (the engine keeps the floor).
	LegacySpermRounding bool

	MaxGametes         int32   // Maximum gametes an agent can produce.
	GameteCosts        []int32 // Cost per gamete per nutrient: [nutrient] = cost.
	PacksTransferred   int32   // Sperm packs transferred per copulation.
	MaxStoredPacks     int32   // Max sperm packs a female can store.
	FractionFertilized float64 // Fraction of eggs fertilized after copulation.
	PackFraction       float64 // Legacy FraccPaquete: sperm pack reserve = male gamete endowment × PackFraction.
	EggFraction        float64 // Legacy FraccHuevo: mother's KEPT share; the egg gets ovum × (1 − EggFraction).
	EggsPerCycle       int32   // Eggs oviposited per cycle.
	Paternity          int32   // Initial paternity weight for sperm packs.
	ConsumptionRate    float64 // Rate at which females consume stored sperm packs.
	SpermDegradation   float64 // Rate of paternity degradation per tick.
	MaleRatio          int     // Proportion for sex determination.
	FemaleRatio        int     // Proportion for sex determination.
}

// Gametogenesis produces gametes when the agent has optimal reserves.
// Each gamete costs a fixed amount of nutrients. Production continues until
// max gametes reached or reserves drop below cost.
func Gametogenesis(w *world.World, idx int, cfg ReproductionConfig) {
	a := w.Agents
	wcfg := w.Config
	numNut := wcfg.NumNutrients

	if len(cfg.GameteCosts) < numNut {
		return
	}

	reserveBase := idx * numNut
	currentGametes := a.GametesCount[idx] + a.FertilizedCount(idx)
	maxProducible := cfg.MaxGametes - currentGametes
	if maxProducible <= 0 {
		return
	}

	// Determine how many gametes can be afforded.
	//
	// Legacy bug corrected (TAgente.DinamicaGametos): the legacy counts with
	// "i := 1; while (cost*i <= reserve) and (i <= MaxGametos) do Inc(i);
	// CanPosible := i", so the loop exits at the first i that is NOT affordable
	// and CanPosible is one gamete more than the reserves can pay (it then
	// subtracts and stores that extra gamete too). Here produced counts only affordable
	// gametes, capped by the free room under MaxGametos.
	produced := int32(0)
	for produced < maxProducible {
		canAfford := true
		for n := 0; n < numNut; n++ {
			if a.Reserves[reserveBase+n] < cfg.GameteCosts[n]*(produced+1) {
				canAfford = false
				break
			}
		}
		if !canAfford {
			break
		}
		produced++
	}

	if produced <= 0 {
		return
	}

	// Deduct the production cost from the agent's reserves and record the
	// per-gamete endowment: in the legacy each gamete is stored WITH a copy of
	// its production cost as its own reserve (Gonada.Agrega(CostosGameto)), and
	// that reserve is exactly what later flows into the egg or sperm pack. Since
	// every gamete in a batch shares the same cost, we store one endowment
	// vector for the gonad; it reflects the batch just produced.
	//
	// Known approximation (item 7.3): the legacy keeps one endowment per
	// gamete and always uses the oldest one (Gonada.Elementos[1], FIFO). Here
	// the whole gonad uses the LAST batch's endowment. With constant gamete
	// costs both are identical. With a cost formula that changes between
	// batches (dynamic), the egg or pack gets the latest cost instead of the
	// oldest gamete's, so the energy paid at gametogenesis and the energy
	// delivered differ by (cost drift between batches) × (gametes carried
	// over). A per-agent queue of (endowment, count) batches would remove the
	// difference; it was not implemented because it touches every gamete
	// consumer (pack transfer, fertilization, oviposition, agent swap) for a
	// case that needs dynamic gamete costs.
	gameteBase := idx * numNut
	for n := 0; n < numNut; n++ {
		a.Reserves[reserveBase+n] -= cfg.GameteCosts[n] * produced
		a.GameteReserve[gameteBase+n] = cfg.GameteCosts[n]
	}
	a.GametesCount[idx] += produced
}

// Copulate transfers sperm packs from male to female and triggers fertilization.
// maleIdx and femaleIdx must be valid agents in courtship that have both accepted.
//
// Each transferred pack carries a deep copy of the male's genotype plus a
// paternity weight, so the stored spermatheca preserves the paternal lineage
// (mirrors the legacy TPaqEspermatico). This enables real sexual inheritance
// at fertilization/oviposition time.
func Copulate(w *world.World, maleIdx, femaleIdx int, cfg ReproductionConfig, genCfg GeneticsConfig) {
	a := w.Agents
	wcfg := w.Config
	numLoci := wcfg.NumLoci
	numNut := wcfg.NumNutrients

	// Determine number of packs to transfer.
	available := a.GametesCount[maleIdx]
	transfer := cfg.PacksTransferred
	if transfer > available {
		transfer = available
	}

	// Cap by female storage capacity.
	freeSlots := cfg.MaxStoredPacks - a.SpermPackCount(femaleIdx)
	if transfer > freeSlots {
		transfer = freeSlots
	}

	// Legacy TProyecto.Copula has no early exit: with zero packs transferred
	// (male without gametes, PacksTransferred 0, or a full spermatheca) the
	// courtship still ends, the refractory still starts and the female still
	// fertilizes with the packs she already stores. Decision (item 16, option A):
	// such a copulation counts for the refractory, as in the legacy.
	if transfer < 0 {
		transfer = 0
	}

	if transfer > 0 {
		// Package reserves per pack from the male's per-gamete endowment, scaled by
		// PackFraction (legacy Copula: Paquete.Reservas := male_ovum × FraccPaquete,
		// where male_ovum is Gonada.Elementos[1], the endowment set at gametogenesis).
		// This carries the donor gamete's own reserve — the payload the female later
		// reabsorbs via SpermConsumption — rather than an ad-hoc slice of the male's
		// whole reserves.
		packReserves := make([]int32, numNut)
		maleGameteBase := maleIdx * numNut
		for n := 0; n < numNut; n++ {
			packReserves[n] = int32(float64(a.GameteReserve[maleGameteBase+n]) * cfg.PackFraction)
		}

		donor := donorID(maleIdx)

		// Transfer packs: deduct from male gametes, add genotype-carrying packs to
		// the female's spermatheca.
		a.GametesCount[maleIdx] -= transfer
		for t := int32(0); t < transfer; t++ {
			pack := world.NewSpermPackFromAgent(a, maleIdx, numLoci, numNut, packReserves, cfg.Paternity, donor)
			a.AddSpermPack(femaleIdx, pack)
		}
	}

	// Fertilize a fraction of the female's unfertilized gametes, crossing each
	// with a sperm pack chosen by paternity-weighted roulette.
	fertilizeCount := int32(float64(a.GametesCount[femaleIdx]) * cfg.FractionFertilized)
	if fertilizeCount > a.GametesCount[femaleIdx] {
		fertilizeCount = a.GametesCount[femaleIdx]
	}
	a.Stats.Copulations++
	a.Stats.PacketsTransferred += int64(transfer)
	// Only fertilization at copulation is counted (legacy FertilizaFraccion);
	// the on-demand fertilization when laying (legacy FertilizaCantidad) is
	// not instrumented in the legacy harness, so it is not counted here either.
	a.Stats.EggsFertilized += int64(FertilizeGametes(w, femaleIdx, fertilizeCount, cfg, genCfg))

	// Return both to regular state.
	a.Situation[maleIdx] = world.SituationRegular
	a.Situation[femaleIdx] = world.SituationRegular
	a.InteractantIdx[maleIdx] = -1
	a.InteractantIdx[femaleIdx] = -1
	a.TimeInInteraction[maleIdx] = 0
	a.TimeInInteraction[femaleIdx] = 0
	// Clear the courtship signals so the next courtship starts without a
	// stale "accept" (3) from this one.
	a.LastOpponentAction[maleIdx] = 0
	a.LastOpponentAction[femaleIdx] = 0

	// Mark the copulation for the courtship refractory period (both partners).
	a.LastCopulation[maleIdx] = 0
	a.LastCopulation[femaleIdx] = 0
}

// donorID builds a stable identifier for a donor male from its agent index.
// The engine identifies agents by index rather than name, so this provides
// lineage traceability on stored packs (mirrors the legacy Donador string).
func donorID(maleIdx int) string {
	return "M" + itoa(maleIdx)
}

// FertilizeGametes fertilizes up to `count` of the female's unfertilized
// gametes. For each gamete it selects a stored sperm pack by paternity-weighted
// roulette, crosses the mother's genotype with that pack's (paternal) genotype,
// applies mutations, and retains the resulting FertilizedEgg on the female
// (mirrors the legacy FertilizaFraccion/FertilizaCantidad). Gametes are only
// fertilized while packs are available and the female has unfertilized gametes.
//
// The sex of each fertilized egg is drawn from the offspring sex ratio.
// Returns the number of eggs actually fertilized.
func FertilizeGametes(w *world.World, femaleIdx int, count int32, cfg ReproductionConfig, genCfg GeneticsConfig) int32 {
	a := w.Agents
	numLoci := w.Config.NumLoci
	numNut := w.Config.NumNutrients

	packs := a.SpermPacks[femaleIdx]
	if count <= 0 || len(packs) == 0 || a.GametesCount[femaleIdx] <= 0 {
		return 0
	}
	if count > a.GametesCount[femaleIdx] {
		count = a.GametesCount[femaleIdx]
	}

	// Mother's genotype (constant across this batch).
	motherContGeno := CopyGenotypeCont(a.GenotypeCont, femaleIdx, numLoci)
	motherDiscGeno := CopyGenotypeDisc(a.GenotypeDisc, femaleIdx, numLoci)
	motherContDom := CopyDominance(a.DominanceCont, femaleIdx, numLoci)
	motherDiscDom := CopyDominance(a.DominanceDisc, femaleIdx, numLoci)

	genoSize := numLoci * 2
	fertilized := int32(0)

	for fertilized < count {
		packs = a.SpermPacks[femaleIdx]
		if len(packs) == 0 {
			break // No more sperm to fertilize with.
		}

		// Choose a pack by paternity-weighted roulette.
		weights := make([]int32, len(packs))
		for i := range packs {
			weights[i] = packs[i].Paternity
		}
		p := Roulette(w.Rng, weights)
		pack := packs[p]

		// Cross mother × pack (father). The child receives one allele from each.
		childCont := make([]float64, genoSize)
		childContDom := make([]uint8, genoSize)
		CrossoverCont(w.Rng, pack.GenotypeCont, motherContGeno, pack.DominanceCont, motherContDom, childCont, childContDom, numLoci)

		childDisc := make([]int32, genoSize)
		childDiscDom := make([]uint8, genoSize)
		CrossoverDisc(w.Rng, pack.GenotypeDisc, motherDiscGeno, pack.DominanceDisc, motherDiscDom, childDisc, childDiscDom, numLoci)

		// Apply mutations.
		if len(genCfg.LociCont) >= numLoci {
			MutateCont(w.Rng, childCont, childContDom, numLoci, genCfg.LociCont)
		}
		if len(genCfg.LociDisc) >= numLoci {
			MutateDisc(w.Rng, childDisc, childDiscDom, numLoci, genCfg.LociDisc)
		}

		// The egg's nutrient endowment comes from the maternal ovum's per-gamete
		// reserve, scaled by (1 − EggFraction) (legacy: Reservas := ovum ×
		// (1 − FraccHuevo); FraccHuevo is the share the mother keeps). This
		// energy was already deducted from the mother at gametogenesis, so no
		// extra maternal reserve is spent here — the earlier oviposition-time
		// synthesis (mother × EggFraction, which never debited the mother) is
		// gone, closing the energy leak.
		eggReserves := make([]int32, numNut)
		motherGameteBase := femaleIdx * numNut
		for n := 0; n < numNut; n++ {
			eggReserves[n] = int32(float64(a.GameteReserve[motherGameteBase+n]) * (1 - cfg.EggFraction))
		}

		egg := world.FertilizedEgg{
			GenotypeCont:  childCont,
			GenotypeDisc:  childDisc,
			DominanceCont: childContDom,
			DominanceDisc: childDiscDom,
			Reserves:      eggReserves,
			Sex:           DetermineSex(w.Rng, cfg.MaleRatio, cfg.FemaleRatio),
			Donor:         pack.Donor,
		}
		a.AddFertilizedEgg(femaleIdx, egg)

		// Consume one gamete only. Decision (item 19.1): as in the legacy
		// (FertilizaCantidad: Gonada.Retira(1)), fertilizing does NOT retire the
		// sperm pack. Packs are depleted by SpermConsumption (metabolism and
		// paternity degradation), so one pack can fertilize many eggs.
		a.GametesCount[femaleIdx]--

		fertilized++
	}

	return fertilized
}

// Oviposit deposits the female's retained fertilized eggs onto her current
// oviposition target (the interactant set by EstablishInteraction), which is
// either an oviposition-site RESOURCE or a carrier AGENT (carried eggs), as
// indicated by OvipositCarrierIsAgent. Each deposited egg keeps the genotype
// produced at fertilization (mother × sperm pack), so paternal inheritance
// flows through — no crossover is redone here (mirrors the legacy Oviposita).
//
// The number laid is bounded by EggsPerCycle and the female's retained eggs;
// for a site it is further bounded by the site's free capacity (MaxLevel -
// Level). Site-borne eggs increment the site's Level; agent-borne eggs
// increment the carrier's CarriedEggs. Eggs are positioned at their carrier and
// reference it (CarrierResourceIdx or CarrierAgentIdx). Returns the number laid.
// If the female has no valid carrier, nothing is laid.
func Oviposit(w *world.World, femaleIdx int, cfg ReproductionConfig, genCfg GeneticsConfig) int {
	a := w.Agents
	r := w.Resources
	wcfg := w.Config
	numLoci := wcfg.NumLoci
	numNut := wcfg.NumNutrients

	target := a.InteractantIdx[femaleIdx]
	if target < 0 {
		return 0
	}
	carrierIsAgent := a.OvipositCarrierIsAgent[femaleIdx]

	// Resolve the carrier and its position; validate it.
	var carrierX, carrierY float64
	if carrierIsAgent {
		if int(target) >= a.Count || a.Situation[target] == world.SituationDead {
			return 0
		}
		carrierX, carrierY = a.PosX[target], a.PosY[target]
	} else {
		if int(target) >= r.Count || r.TypeID[target] != world.ResourceTypeOvipositionSite {
			return 0
		}
		carrierX, carrierY = r.PosX[target], r.PosY[target]
	}

	eggsToLay := cfg.EggsPerCycle
	// A site bounds the batch by its free capacity; a carrier agent has no cap
	// (the legacy Acarreados is unbounded).
	if !carrierIsAgent {
		if freeCap := r.MaxLevel[target] - r.Level[target]; eggsToLay > freeCap {
			eggsToLay = freeCap
		}
	}
	// Decision (item 19.1, legacy Ovipositar): fertilization on demand. If the
	// female retains fewer fertilized eggs than she is about to lay, the
	// missing ones are fertilized now, bounded by her gametes and only if she
	// holds sperm (FertilizeGametes checks both).
	if missing := eggsToLay - a.FertilizedCount(femaleIdx); missing > 0 {
		FertilizeGametes(w, femaleIdx, missing, cfg, genCfg)
	}
	if available := a.FertilizedCount(femaleIdx); eggsToLay > available {
		eggsToLay = available
	}
	if eggsToLay <= 0 {
		return 0
	}

	genoSize := numLoci * 2
	laid := 0
	for i := int32(0); i < eggsToLay; i++ {
		fEgg, ok := a.PopFertilizedEgg(femaleIdx)
		if !ok {
			break
		}

		eggIdx := addEgg(w)
		if eggIdx < 0 {
			// Could not allocate; put the egg back to avoid losing it.
			a.AddFertilizedEgg(femaleIdx, fEgg)
			break
		}

		eggs := w.Eggs

		// Position at the carrier.
		eggs.PosX[eggIdx] = carrierX
		eggs.PosY[eggIdx] = carrierY
		eggs.Age[eggIdx] = 0

		// Sex and genotype come from the retained fertilized egg.
		eggs.Sex[eggIdx] = fEgg.Sex

		eggContBase := eggIdx * genoSize
		eggDiscBase := eggIdx * genoSize
		copy(eggs.GenotypeCont[eggContBase:eggContBase+genoSize], fEgg.GenotypeCont)
		copy(eggs.DominanceCont[eggContBase:eggContBase+genoSize], fEgg.DominanceCont)
		copy(eggs.GenotypeDisc[eggDiscBase:eggDiscBase+genoSize], fEgg.GenotypeDisc)
		copy(eggs.DominanceDisc[eggDiscBase:eggDiscBase+genoSize], fEgg.DominanceDisc)

		// Carry over the reserve the egg received at fertilization (from the
		// maternal ovum). It is NOT re-synthesized from the mother here: that
		// old path read the mother's whole reserves without debiting them,
		// which leaked energy. The endowment was already paid for during
		// gametogenesis (legacy Oviposita just copies Huevo.Reservas as-is).
		eggResBase := eggIdx * numNut
		for n := 0; n < numNut; n++ {
			var v int32
			if n < len(fEgg.Reserves) {
				v = fEgg.Reserves[n]
			}
			eggs.Reserves[eggResBase+n] = v
		}

		// Record parentage and wire the egg to its carrier, updating the
		// carrier's egg count (site Level or agent CarriedEggs).
		eggs.ParentMale[eggIdx] = fEgg.Donor
		eggs.ParentFemale[eggIdx] = "F" + itoa(femaleIdx)
		if carrierIsAgent {
			eggs.CarrierAgentIdx[eggIdx] = target
			eggs.CarrierResourceIdx[eggIdx] = -1
			a.CarriedEggs[target]++
		} else {
			eggs.CarrierAgentIdx[eggIdx] = -1
			eggs.CarrierResourceIdx[eggIdx] = target
			r.Level[target]++
		}

		laid++
	}

	a.Stats.EggsLaid += int64(laid)
	return laid
}

// SpermConsumption metabolizes the stored sperm packs of a female agent each
// tick, mirroring the legacy ConsumoPaquetesEspermaticos: it draws a fraction
// (ConsumptionRate) of each pack's nutrient reserves into the female's own
// reserves, degrades each pack's paternity weight by SpermDegradation, and
// removes packs that are exhausted (no paternity and no reserves left).
func SpermConsumption(w *world.World, femaleIdx int, cfg ReproductionConfig, ref *AgentRef) {
	a := w.Agents
	wcfg := w.Config
	if a.Sex[femaleIdx] != world.SexFemale {
		return
	}
	packs := a.SpermPacks[femaleIdx]
	if len(packs) == 0 {
		return
	}

	numNut := wcfg.NumNutrients
	femResBase := femaleIdx * numNut

	var maxRes []int32
	if ref != nil {
		maxRes = ref.MaxReserves
	}

	// Iterate in reverse so swap-and-pop removals are safe.
	for p := len(packs) - 1; p >= 0; p-- {
		pack := &packs[p]

		// Metabolize a fraction of the pack's reserves into the female. As in
		// the legacy (Round(x*rate), SumaMax with the reserve maximum), the
		// amount is rounded and the female's gain is capped at her maximum
		// reserve; the excess taken from the pack is lost.
		if cfg.ConsumptionRate > 0 {
			for n := 0; n < numNut && n < len(pack.Reserves); n++ {
				take := cfg.spermStep(pack.Reserves[n], cfg.ConsumptionRate)
				pack.Reserves[n] -= take
				v := a.Reserves[femResBase+n] + take
				if n < len(maxRes) && v > maxRes[n] {
					v = maxRes[n]
					if v < a.Reserves[femResBase+n] {
						v = a.Reserves[femResBase+n] // never reduce an existing reserve
					}
				}
				a.Reserves[femResBase+n] = v
			}
		}

		// Degrade paternity weight.
		if cfg.SpermDegradation > 0 && pack.Paternity > 0 {
			pack.Paternity -= cfg.spermStep(pack.Paternity, cfg.SpermDegradation)
		}

		// Remove packs that are fully exhausted.
		if pack.Paternity <= 0 && packReservesEmpty(pack) {
			a.RemoveSpermPack(femaleIdx, p)
		}
	}
}

// spermStep returns how much of value x a pack loses in one tick at the given
// rate: Round(x*rate) as in the legacy (banker's rounding, like Pascal). The
// legacy has no floor, so a pack whose remainder satisfies x*rate < 0.5 would
// stay forever and hold a storage slot. When rounding gives 0 but something is
// left, 1 unit is taken instead (documented deviation: it only affects the
// tail of the decay and lets packs deplete in finite time). The result never
// exceeds x.
func (cfg ReproductionConfig) spermStep(x int32, rate float64) int32 {
	if cfg.LegacySpermRounding {
		if x <= 0 {
			return 0
		}
		step := int32(math.RoundToEven(float64(x) * rate))
		if step > x {
			step = x
		}
		return step
	}
	return spermStep(x, rate)
}

func spermStep(x int32, rate float64) int32 {
	if x <= 0 {
		return 0
	}
	step := int32(math.RoundToEven(float64(x) * rate))
	if step < 1 {
		step = 1
	}
	if step > x {
		step = x
	}
	return step
}

// packReservesEmpty reports whether a sperm pack has no remaining reserves.
func packReservesEmpty(pack *world.SpermPack) bool {
	for _, r := range pack.Reserves {
		if r > 0 {
			return false
		}
	}
	return true
}

// IsOptimalForReproduction returns true if all reserves are at or above optimal level.
func IsOptimalForReproduction(a *world.AgentArrays, idx int, numNutrients int, optimalLevels []int32) bool {
	if len(optimalLevels) < numNutrients {
		return false
	}
	base := idx * numNutrients
	for n := 0; n < numNutrients; n++ {
		if a.Reserves[base+n] < optimalLevels[n] {
			return false
		}
	}
	return true
}

// --- Helpers ---

// addEgg appends a new egg to EggArrays, growing if necessary. Returns the index.
func addEgg(w *world.World) int {
	eggs := w.Eggs
	if eggs.Count >= eggs.Cap {
		growEggs(w)
	}
	idx := eggs.Count
	eggs.Count++

	// Initialize defaults.
	eggs.CarrierAgentIdx[idx] = -1
	eggs.CarrierResourceIdx[idx] = -1
	eggs.Age[idx] = 0

	return idx
}

// growEggs doubles the egg array capacity.
func growEggs(w *world.World) {
	e := w.Eggs
	cfg := w.Config
	newCap := e.Cap * 2
	if newCap == 0 {
		newCap = 64
	}

	numLoci := cfg.NumLoci
	numNut := cfg.NumNutrients

	e.PosX = growF64Slice(e.PosX, newCap)
	e.PosY = growF64Slice(e.PosY, newCap)
	e.Age = growI32Slice(e.Age, newCap)
	e.Sex = growU8Slice(e.Sex, newCap)
	e.Reserves = growI32Slice(e.Reserves, newCap*numNut)
	e.GenotypeCont = growF64Slice(e.GenotypeCont, newCap*numLoci*2)
	e.GenotypeDisc = growI32Slice(e.GenotypeDisc, newCap*numLoci*2)
	e.DominanceCont = growU8Slice(e.DominanceCont, newCap*numLoci*2)
	e.DominanceDisc = growU8Slice(e.DominanceDisc, newCap*numLoci*2)
	e.CarrierAgentIdx = growI32Slice(e.CarrierAgentIdx, newCap)
	e.CarrierResourceIdx = growI32Slice(e.CarrierResourceIdx, newCap)
	e.VDecision = growI32Slice(e.VDecision, newCap*2)
	e.ParentMale = growStringSlice(e.ParentMale, newCap)
	e.ParentFemale = growStringSlice(e.ParentFemale, newCap)

	// Initialize new carrier slots.
	for i := e.Cap; i < newCap; i++ {
		e.CarrierAgentIdx[i] = -1
		e.CarrierResourceIdx[i] = -1
	}

	e.Cap = newCap
}

func growF64Slice(old []float64, newLen int) []float64 {
	s := make([]float64, newLen)
	copy(s, old)
	return s
}

func growI32Slice(old []int32, newLen int) []int32 {
	s := make([]int32, newLen)
	copy(s, old)
	return s
}

func growU8Slice(old []uint8, newLen int) []uint8 {
	s := make([]uint8, newLen)
	copy(s, old)
	return s
}

func growStringSlice(old []string, newLen int) []string {
	s := make([]string, newLen)
	copy(s, old)
	return s
}
