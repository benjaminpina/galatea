package world

// AddAgent appends a new agent at index Count and increments Count.
// If capacity is exceeded, all slices are grown (doubling).
// Returns the index of the new agent.
func (w *World) AddAgent() int {
	a := w.Agents
	if a.Count >= a.Cap {
		w.growAgents()
	}
	idx := a.Count
	a.Count++

	w.resetAgentSlot(idx)

	return idx
}

// resetAgentSlot restores every per-agent field at idx to the state of a
// freshly allocated slot (the same defaults NewAgentArrays and growAgents use).
// RemoveAgent leaves the removed agent's data in the slot past Count, so
// without this a new agent reusing it would inherit that data (memory, time
// counters, gonad, decision vectors, ...).
func (w *World) resetAgentSlot(idx int) {
	a := w.Agents
	cfg := w.Config
	clearI32 := func(s []int32, stride int, v int32) {
		for k := idx * stride; k < (idx+1)*stride; k++ {
			s[k] = v
		}
	}
	a.PosX[idx], a.PosY[idx] = 0, 0
	a.Direction[idx] = 1
	a.Speed[idx] = 1
	a.Sex[idx] = 0
	a.StageID[idx] = -1
	a.PrototypeID[idx] = -1
	a.Age[idx] = 0
	a.State[idx] = StateUndecided
	a.Situation[idx] = SituationImmature
	a.Decision[idx] = 0
	a.InteractantIdx[idx] = -1
	clearI32(a.Reserves, cfg.NumNutrients, 0)
	locusStride := cfg.NumLoci * 2
	for k := idx * locusStride; k < (idx+1)*locusStride; k++ {
		a.GenotypeCont[k] = 0
		a.GenotypeDisc[k] = 0
		a.DominanceCont[k] = 0
		a.DominanceDisc[k] = 0
	}
	memSlots := cfg.NumSubstrates + cfg.NumResourceTypes + cfg.NumPrototypes
	clearI32(a.MemoryLastPerceived, memSlots, -1)
	clearI32(a.MemoryNumPerceived, memSlots, 0)
	clearI32(a.MemoryLastInteracted, memSlots, -1)
	clearI32(a.MemoryNumInteracted, memSlots, 0)
	clearI32(a.MemoryLastBehavior, cfg.NumBehaviors, -1)
	clearI32(a.MemoryNumBehavior, cfg.NumBehaviors, 0)
	a.LastOpponentAction[idx] = 0
	clearI32(a.Tendencies, 8, 0)
	clearI32(a.VDecision, cfg.NumBehaviors, 0)
	a.GametesCount[idx] = 0
	a.CarriedEggs[idx] = 0
	clearI32(a.GameteReserve, cfg.NumNutrients, 0)
	a.SpermPacks[idx] = nil     // Clear any packs left by a previous occupant.
	a.FertilizedEggs[idx] = nil // Clear any retained eggs from a previous occupant.
	a.OvipositCarrierIsAgent[idx] = false
	a.LastCopulation[idx] = -1
	a.TimeInStage[idx], a.TimeOnSubstrate[idx], a.TimeInInteraction[idx] = 0, 0, 0
	for k := idx * cfg.NumCharacters; k < (idx+1)*cfg.NumCharacters; k++ {
		a.MorphologyCont[k] = 0
		a.MorphologyDisc[k] = 0
	}
	a.MorphologyFixed[idx] = false
}

// ResetMemory clears the agent's perception, interaction and behavior memory
// (and the last opponent action) to the "never" state, as the legacy
// TAgente.Inicializa does on every stage change.
func (w *World) ResetMemory(idx int) {
	a := w.Agents
	cfg := w.Config
	fill := func(s []int32, stride int, v int32) {
		for k := idx * stride; k < (idx+1)*stride; k++ {
			s[k] = v
		}
	}
	memSlots := cfg.NumSubstrates + cfg.NumResourceTypes + cfg.NumPrototypes
	fill(a.MemoryLastPerceived, memSlots, -1)
	fill(a.MemoryNumPerceived, memSlots, 0)
	fill(a.MemoryLastInteracted, memSlots, -1)
	fill(a.MemoryNumInteracted, memSlots, 0)
	fill(a.MemoryLastBehavior, cfg.NumBehaviors, -1)
	fill(a.MemoryNumBehavior, cfg.NumBehaviors, 0)
	a.LastOpponentAction[idx] = 0
}

// RemoveAgent removes the agent at the given index using swap-and-pop.
// The last active agent is moved to the vacated slot to maintain contiguity.
// Returns the index of the agent that was swapped in (or -1 if it was the last).
func (w *World) RemoveAgent(idx int) int {
	a := w.Agents
	last := a.Count - 1
	if idx < 0 || idx > last {
		return -1
	}

	if idx != last {
		w.swapAgents(idx, last)
	}

	a.Count--
	return last
}

// swapAgents swaps all SoA data between indices i and j.
func (w *World) swapAgents(i, j int) {
	a := w.Agents
	cfg := w.Config
	numNutrients := cfg.NumNutrients
	numLoci := cfg.NumLoci
	numBehaviors := cfg.NumBehaviors
	memPerceptionSlots := cfg.NumSubstrates + cfg.NumResourceTypes + cfg.NumPrototypes
	memBehaviorSlots := numBehaviors

	// Scalar fields
	a.PosX[i], a.PosX[j] = a.PosX[j], a.PosX[i]
	a.PosY[i], a.PosY[j] = a.PosY[j], a.PosY[i]
	a.Direction[i], a.Direction[j] = a.Direction[j], a.Direction[i]
	a.Speed[i], a.Speed[j] = a.Speed[j], a.Speed[i]
	a.Sex[i], a.Sex[j] = a.Sex[j], a.Sex[i]
	a.StageID[i], a.StageID[j] = a.StageID[j], a.StageID[i]
	a.PrototypeID[i], a.PrototypeID[j] = a.PrototypeID[j], a.PrototypeID[i]
	a.Age[i], a.Age[j] = a.Age[j], a.Age[i]
	a.State[i], a.State[j] = a.State[j], a.State[i]
	a.Situation[i], a.Situation[j] = a.Situation[j], a.Situation[i]
	a.Decision[i], a.Decision[j] = a.Decision[j], a.Decision[i]
	a.InteractantIdx[i], a.InteractantIdx[j] = a.InteractantIdx[j], a.InteractantIdx[i]
	a.GametesCount[i], a.GametesCount[j] = a.GametesCount[j], a.GametesCount[i]
	a.SpermPacks[i], a.SpermPacks[j] = a.SpermPacks[j], a.SpermPacks[i]
	a.FertilizedEggs[i], a.FertilizedEggs[j] = a.FertilizedEggs[j], a.FertilizedEggs[i]
	a.OvipositCarrierIsAgent[i], a.OvipositCarrierIsAgent[j] = a.OvipositCarrierIsAgent[j], a.OvipositCarrierIsAgent[i]
	a.LastCopulation[i], a.LastCopulation[j] = a.LastCopulation[j], a.LastCopulation[i]
	a.CarriedEggs[i], a.CarriedEggs[j] = a.CarriedEggs[j], a.CarriedEggs[i]
	a.TimeInStage[i], a.TimeInStage[j] = a.TimeInStage[j], a.TimeInStage[i]
	a.TimeOnSubstrate[i], a.TimeOnSubstrate[j] = a.TimeOnSubstrate[j], a.TimeOnSubstrate[i]
	a.TimeInInteraction[i], a.TimeInInteraction[j] = a.TimeInInteraction[j], a.TimeInInteraction[i]
	a.LastOpponentAction[i], a.LastOpponentAction[j] = a.LastOpponentAction[j], a.LastOpponentAction[i]
	a.MorphologyFixed[i], a.MorphologyFixed[j] = a.MorphologyFixed[j], a.MorphologyFixed[i]

	// Reserves: numNutrients elements per agent.
	swapSlice(a.Reserves, i*numNutrients, j*numNutrients, numNutrients)
	// Gamete endowment: numNutrients elements per agent. It must travel with
	// GametesCount, or the agent moved into a vacated slot would reproduce with
	// another agent's gamete reserves.
	swapSlice(a.GameteReserve, i*numNutrients, j*numNutrients, numNutrients)

	// Genotype: numLoci*2 elements per agent.
	locusStride := numLoci * 2
	swapSliceF64(a.GenotypeCont, i*locusStride, j*locusStride, locusStride)
	swapSlice(a.GenotypeDisc, i*locusStride, j*locusStride, locusStride)
	swapSliceU8(a.DominanceCont, i*locusStride, j*locusStride, locusStride)
	swapSliceU8(a.DominanceDisc, i*locusStride, j*locusStride, locusStride)

	// Memory
	swapSlice(a.MemoryLastPerceived, i*memPerceptionSlots, j*memPerceptionSlots, memPerceptionSlots)
	swapSlice(a.MemoryNumPerceived, i*memPerceptionSlots, j*memPerceptionSlots, memPerceptionSlots)
	swapSlice(a.MemoryLastInteracted, i*memPerceptionSlots, j*memPerceptionSlots, memPerceptionSlots)
	swapSlice(a.MemoryNumInteracted, i*memPerceptionSlots, j*memPerceptionSlots, memPerceptionSlots)
	swapSlice(a.MemoryLastBehavior, i*memBehaviorSlots, j*memBehaviorSlots, memBehaviorSlots)
	swapSlice(a.MemoryNumBehavior, i*memBehaviorSlots, j*memBehaviorSlots, memBehaviorSlots)

	// Tendencies and VDecision
	swapSlice(a.Tendencies, i*8, j*8, 8)
	swapSlice(a.VDecision, i*numBehaviors, j*numBehaviors, numBehaviors)

	// Morphology
	// Morphology (sized by NumCharacters)
	numChars := cfg.NumCharacters
	swapSliceF64(a.MorphologyCont, i*numChars, j*numChars, numChars)
	swapSlice(a.MorphologyDisc, i*numChars, j*numChars, numChars)
}

// growAgents doubles the capacity of all agent slices.
func (w *World) growAgents() {
	a := w.Agents
	cfg := w.Config
	newCap := a.Cap * 2
	if newCap == 0 {
		newCap = 64
	}

	numNutrients := cfg.NumNutrients
	numLoci := cfg.NumLoci
	numCharacters := cfg.NumCharacters
	numBehaviors := cfg.NumBehaviors
	memPerceptionSlots := cfg.NumSubstrates + cfg.NumResourceTypes + cfg.NumPrototypes
	memBehaviorSlots := numBehaviors

	a.PosX = growF64(a.PosX, newCap)
	a.PosY = growF64(a.PosY, newCap)
	a.Direction = growU8(a.Direction, newCap)
	a.Speed = growI32(a.Speed, newCap)
	a.Sex = growU8(a.Sex, newCap)
	a.StageID = growI32(a.StageID, newCap)
	a.PrototypeID = growI32(a.PrototypeID, newCap)
	a.Age = growI32(a.Age, newCap)
	a.State = growU8(a.State, newCap)
	a.Situation = growU8(a.Situation, newCap)
	a.Decision = growU8(a.Decision, newCap)
	a.InteractantIdx = growI32(a.InteractantIdx, newCap)
	a.Reserves = growI32(a.Reserves, newCap*numNutrients)
	a.GenotypeCont = growF64(a.GenotypeCont, newCap*numLoci*2)
	a.GenotypeDisc = growI32(a.GenotypeDisc, newCap*numLoci*2)
	a.DominanceCont = growU8(a.DominanceCont, newCap*numLoci*2)
	a.DominanceDisc = growU8(a.DominanceDisc, newCap*numLoci*2)
	a.MemoryLastPerceived = growI32(a.MemoryLastPerceived, newCap*memPerceptionSlots)
	a.MemoryNumPerceived = growI32(a.MemoryNumPerceived, newCap*memPerceptionSlots)
	a.MemoryLastInteracted = growI32(a.MemoryLastInteracted, newCap*memPerceptionSlots)
	a.MemoryNumInteracted = growI32(a.MemoryNumInteracted, newCap*memPerceptionSlots)
	a.MemoryLastBehavior = growI32(a.MemoryLastBehavior, newCap*memBehaviorSlots)
	a.MemoryNumBehavior = growI32(a.MemoryNumBehavior, newCap*memBehaviorSlots)
	a.LastOpponentAction = growU8(a.LastOpponentAction, newCap)
	a.Tendencies = growI32(a.Tendencies, newCap*8)
	a.VDecision = growI32(a.VDecision, newCap*numBehaviors)
	a.GametesCount = growI32(a.GametesCount, newCap)
	a.GameteReserve = growI32(a.GameteReserve, newCap*numNutrients)
	a.SpermPacks = growSpermPacks(a.SpermPacks, newCap)
	a.FertilizedEggs = growFertilizedEggs(a.FertilizedEggs, newCap)
	a.OvipositCarrierIsAgent = growBool(a.OvipositCarrierIsAgent, newCap)
	a.LastCopulation = growI32(a.LastCopulation, newCap)
	a.CarriedEggs = growI32(a.CarriedEggs, newCap)
	a.TimeInStage = growI32(a.TimeInStage, newCap)
	a.TimeOnSubstrate = growI32(a.TimeOnSubstrate, newCap)
	a.TimeInInteraction = growI32(a.TimeInInteraction, newCap)
	a.MorphologyCont = growF64(a.MorphologyCont, newCap*numCharacters)
	a.MorphologyDisc = growI32(a.MorphologyDisc, newCap*numCharacters)
	a.MorphologyFixed = growBool(a.MorphologyFixed, newCap)

	// Initialize new slots for sentinel values.
	for i := a.Cap; i < newCap; i++ {
		a.InteractantIdx[i] = -1
		a.StageID[i] = -1
		a.PrototypeID[i] = -1
		a.LastCopulation[i] = -1
	}
	for i := a.Cap * memPerceptionSlots; i < newCap*memPerceptionSlots; i++ {
		a.MemoryLastPerceived[i] = -1
		a.MemoryLastInteracted[i] = -1
	}
	for i := a.Cap * memBehaviorSlots; i < newCap*memBehaviorSlots; i++ {
		a.MemoryLastBehavior[i] = -1
	}

	a.Cap = newCap
}

// --- helper functions for swap and grow ---

func swapSlice(s []int32, offI, offJ, count int) {
	for k := 0; k < count; k++ {
		s[offI+k], s[offJ+k] = s[offJ+k], s[offI+k]
	}
}

func swapSliceF64(s []float64, offI, offJ, count int) {
	for k := 0; k < count; k++ {
		s[offI+k], s[offJ+k] = s[offJ+k], s[offI+k]
	}
}

func swapSliceU8(s []uint8, offI, offJ, count int) {
	for k := 0; k < count; k++ {
		s[offI+k], s[offJ+k] = s[offJ+k], s[offI+k]
	}
}

func growI32(old []int32, newLen int) []int32 {
	s := make([]int32, newLen)
	copy(s, old)
	return s
}

func growF64(old []float64, newLen int) []float64 {
	s := make([]float64, newLen)
	copy(s, old)
	return s
}

func growU8(old []uint8, newLen int) []uint8 {
	s := make([]uint8, newLen)
	copy(s, old)
	return s
}

func growBool(old []bool, newLen int) []bool {
	s := make([]bool, newLen)
	copy(s, old)
	return s
}

func growSpermPacks(old [][]SpermPack, newLen int) [][]SpermPack {
	s := make([][]SpermPack, newLen)
	copy(s, old)
	return s
}

func growFertilizedEggs(old [][]FertilizedEgg, newLen int) [][]FertilizedEgg {
	s := make([][]FertilizedEgg, newLen)
	copy(s, old)
	return s
}
