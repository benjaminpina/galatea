package world

// Agent states.
const (
	StateUndecided uint8 = iota
	StateDecided
	StateActing
)

// Agent situations.
const (
	SituationImmature uint8 = iota
	SituationRegular
	SituationCombat
	SituationCourtship
	SituationDead
)

// Agent sex.
const (
	SexUndefined uint8 = iota
	SexMale
	SexFemale
)

// AgentArrays holds all mutable agent state in parallel slices (SoA layout).
// An agent is identified solely by its index i into these slices.
// Count tracks the number of active agents; indices >= Count are inactive.
type AgentArrays struct {
	Count int // Number of active agents.
	Cap   int // Allocated capacity of all slices.

	// Stats counts events for the statistical validation (see EventStats).
	Stats *EventStats

	// Spatial
	PosX      []float64 // X position in world coordinates.
	PosY      []float64 // Y position in world coordinates.
	Direction []uint8   // Facing direction (1-8, mapping to NW,N,NE,W,E,SW,S,SE).
	Speed     []int32   // Movement speed (cells per tick).

	// Identity
	Sex         []uint8 // SexUndefined, SexMale, SexFemale.
	StageID     []int32 // Current stage index (0-based), -1 if adult.
	PrototypeID []int32 // Prototype index (0-based), -1 if immature.
	Age         []int32 // Age in ticks.

	// Behavioral state
	State          []uint8 // StateUndecided, StateDecided, StateActing.
	Situation      []uint8 // SituationImmature, Regular, Combat, Courtship, Dead.
	Decision       []uint8 // Decided behavior index.
	InteractantIdx []int32 // Index of the agent/resource being interacted with (-1 = none).

	// Physiology: Reserves[i*NumNutrients + n] = reserve of nutrient n for agent i.
	Reserves []int32

	// Genetics: flat arrays indexed [i*NumLoci*2 + locus*2 + allele].
	// Each locus has 2 alleles (paternal=0, maternal=1).
	// For continuous loci: values stored as float64 bits cast to int64 in GenotypeCont.
	// For discrete loci: values stored directly in GenotypeDisc.
	GenotypeCont []float64 // [i * NumLoci * 2 + locus*2 + allele]
	GenotypeDisc []int32   // [i * NumLoci * 2 + locus*2 + allele]

	// Dominance: 0=recessive, 1=dominant. Same indexing as genotype.
	DominanceCont []uint8
	DominanceDisc []uint8

	// Memory: tracks perception and interaction history.
	// Flat: [i * memorySlots + slot]
	// Slots are organized as pairs (last_tick, count) for each trackable element.
	MemoryLastPerceived  []int32 // Last tick each element was perceived.
	MemoryNumPerceived   []int32 // Number of times perceived.
	MemoryLastInteracted []int32 // Last tick each element was interacted with.
	MemoryNumInteracted  []int32 // Number of times interacted.
	MemoryLastBehavior   []int32 // Last tick each behavior was performed.
	MemoryNumBehavior    []int32 // Number of times each behavior performed.
	LastOpponentAction   []uint8 // Last action by opponent in combat/courtship.

	// Decision vectors: computed per tick by the perception system.
	// Tendencies[i*8 + dir] = movement tendency in direction dir.
	Tendencies []int32
	// VDecision[i*NumBehaviors + b] = probability weight for behavior b.
	VDecision []int32

	// Reproduction
	GametesCount []int32 // Number of gametes in gonad.
	CarriedEggs  []int32 // Number of eggs being carried.

	// GameteReserve holds, per agent, the per-gamete nutrient endowment of the
	// gametes currently in the gonad: layout [i*NumNutrients + n]. In the legacy
	// (DinamicaGametos) every gamete is stored WITH a copy of its production cost
	// as its own reserve, and that same reserve later flows into the egg (ovum ×
	// (1−FraccHuevo)) or sperm pack (ovum × FraccPaquete). Since all gametes in a
	// batch are made with the same per-gamete cost, we store one endowment vector
	// per agent (the current batch's) instead of a full per-gamete list; this is
	// faithful because the legacy always draws Gonada.Elementos[1], which shares
	// that endowment. Set during Gametogenesis, consumed at fertilization/copula.
	GameteReserve []int32

	// SpermPacks holds, per female agent, the list of stored spermatophores.
	// Each pack carries the donor male's genotype so paternal inheritance is
	// possible (mirrors the legacy TEspermateca). SpermPacks[i] is the list
	// for agent i; nil/empty for males and virgin females.
	SpermPacks [][]SpermPack

	// FertilizedEggs holds, per female agent, the list of internally-fertilized
	// eggs retained until oviposition. Each entry carries the crossed child
	// genotype (mother × chosen sperm pack), mirroring the legacy Fertilizados
	// list. This replaces the former FertilizedCount counter; use
	// FertilizedCount(idx) for the count.
	FertilizedEggs [][]FertilizedEgg

	// OvipositCarrierIsAgent marks, for an agent whose Decision is oviposit,
	// whether its InteractantIdx refers to another AGENT (true, carried eggs)
	// or an oviposition-site RESOURCE (false). This disambiguates the shared
	// InteractantIdx, since agent and resource indices overlap. It mirrors the
	// legacy where eggs go to a contiguous site if present, else onto a
	// contiguous adult agent (Acarreados).
	OvipositCarrierIsAgent []bool

	// LastCopulation counts ticks since the agent last copulated (-1 = never).
	// It drives the courtship refractory period: after copulating, an agent
	// cannot start courting again for RefractoryCourtship ticks. This is the
	// corrected legacy behavior — the refractory is triggered by copulation,
	// not by a rejection (the legacy read the wrong memory slot).
	LastCopulation []int32

	// Time counters
	TimeInStage       []int32 // Ticks spent in current stage.
	TimeOnSubstrate   []int32 // Ticks on current substrate.
	TimeInInteraction []int32 // Ticks in current interaction.

	// Fixed morphology (set when becoming adult, then constant).
	// Sized by NumCharacters (independent from loci).
	MorphologyCont  []float64 // [i * NumCharacters + char]
	MorphologyDisc  []int32   // [i * NumCharacters + char]
	MorphologyFixed []bool    // Whether morphology has been fixed for this agent.
}

// NewAgentArrays allocates all slices with the given capacity and dimensional parameters.
func NewAgentArrays(cap int, cfg Config) *AgentArrays {
	numLoci := cfg.NumLoci
	numNutrients := cfg.NumNutrients
	numBehaviors := cfg.NumBehaviors
	// Memory slots: substrates + resource_types + prototypes_total (for perception/interaction)
	memPerceptionSlots := cfg.NumSubstrates + cfg.NumResourceTypes + cfg.NumPrototypes
	memBehaviorSlots := numBehaviors

	a := &AgentArrays{
		Count: 0,
		Cap:   cap,

		PosX:      make([]float64, cap),
		PosY:      make([]float64, cap),
		Direction: make([]uint8, cap),
		Speed:     make([]int32, cap),

		Sex:         make([]uint8, cap),
		StageID:     make([]int32, cap),
		PrototypeID: make([]int32, cap),
		Age:         make([]int32, cap),

		Stats:          &EventStats{},
		State:          make([]uint8, cap),
		Situation:      make([]uint8, cap),
		Decision:       make([]uint8, cap),
		InteractantIdx: make([]int32, cap),

		Reserves: make([]int32, cap*numNutrients),

		GenotypeCont:  make([]float64, cap*numLoci*2),
		GenotypeDisc:  make([]int32, cap*numLoci*2),
		DominanceCont: make([]uint8, cap*numLoci*2),
		DominanceDisc: make([]uint8, cap*numLoci*2),

		MemoryLastPerceived:  make([]int32, cap*memPerceptionSlots),
		MemoryNumPerceived:   make([]int32, cap*memPerceptionSlots),
		MemoryLastInteracted: make([]int32, cap*memPerceptionSlots),
		MemoryNumInteracted:  make([]int32, cap*memPerceptionSlots),
		MemoryLastBehavior:   make([]int32, cap*memBehaviorSlots),
		MemoryNumBehavior:    make([]int32, cap*memBehaviorSlots),
		LastOpponentAction:   make([]uint8, cap),

		Tendencies: make([]int32, cap*8),
		VDecision:  make([]int32, cap*numBehaviors),

		GametesCount:           make([]int32, cap),
		CarriedEggs:            make([]int32, cap),
		GameteReserve:          make([]int32, cap*numNutrients),
		SpermPacks:             make([][]SpermPack, cap),
		FertilizedEggs:         make([][]FertilizedEgg, cap),
		OvipositCarrierIsAgent: make([]bool, cap),
		LastCopulation:         make([]int32, cap),

		TimeInStage:       make([]int32, cap),
		TimeOnSubstrate:   make([]int32, cap),
		TimeInInteraction: make([]int32, cap),

		MorphologyCont:  make([]float64, cap*cfg.NumCharacters),
		MorphologyDisc:  make([]int32, cap*cfg.NumCharacters),
		MorphologyFixed: make([]bool, cap),
	}

	// Initialize interactant indices to -1 (no interaction).
	for i := range a.InteractantIdx {
		a.InteractantIdx[i] = -1
	}
	// Initialize stage/prototype to -1 (unset).
	for i := range a.StageID {
		a.StageID[i] = -1
	}
	for i := range a.PrototypeID {
		a.PrototypeID[i] = -1
	}
	// Initialize last-copulation to -1 (never copulated).
	for i := range a.LastCopulation {
		a.LastCopulation[i] = -1
	}
	// Initialize memory "last" values to -1 (never perceived/interacted).
	for i := range a.MemoryLastPerceived {
		a.MemoryLastPerceived[i] = -1
	}
	for i := range a.MemoryLastInteracted {
		a.MemoryLastInteracted[i] = -1
	}
	for i := range a.MemoryLastBehavior {
		a.MemoryLastBehavior[i] = -1
	}

	return a
}

// SpermPackCount returns the number of sperm packs stored by the agent at idx.
func (a *AgentArrays) SpermPackCount(idx int) int32 {
	return int32(len(a.SpermPacks[idx]))
}

// AddSpermPack appends a sperm pack to the female agent's spermatheca.
func (a *AgentArrays) AddSpermPack(idx int, pack SpermPack) {
	a.SpermPacks[idx] = append(a.SpermPacks[idx], pack)
}

// RemoveSpermPack removes the sperm pack at position p from the agent's list
// using swap-and-pop (order within the spermatheca is not significant).
func (a *AgentArrays) RemoveSpermPack(idx, p int) {
	packs := a.SpermPacks[idx]
	if p < 0 || p >= len(packs) {
		return
	}
	last := len(packs) - 1
	packs[p] = packs[last]
	packs[last] = SpermPack{} // Release references for GC.
	a.SpermPacks[idx] = packs[:last]
}

// ClearSpermPacks empties the agent's spermatheca (e.g. on death/removal).
func (a *AgentArrays) ClearSpermPacks(idx int) {
	a.SpermPacks[idx] = nil
}

// --- Perception/interaction memory slot layout ---
//
// The per-agent perception memory arrays (MemoryLast/NumPerceived,
// MemoryLast/NumInteracted) are laid out per element in this order:
//
//	[substrates: NumSubstrates] [sources: NumResourceTypes] [prototypes: NumPrototypes]
//
// This matches how env_builder exposes the Memory* formula variables. The
// helpers below compute a memory slot index for each element kind, so the
// runtime memory update and the formula variables agree.

// MemPerceptionSlots returns the number of memory slots per agent (one per
// trackable element: substrates + resource sources + prototypes).
func (cfg Config) MemPerceptionSlots() int {
	return cfg.NumSubstrates + cfg.NumResourceTypes + cfg.NumPrototypes
}

// MemSlotSubstrate returns the memory slot for a substrate index (0-based).
func (cfg Config) MemSlotSubstrate(substrateIdx int) int {
	return substrateIdx
}

// MemSlotSource returns the memory slot for a resource/source type (0-based).
func (cfg Config) MemSlotSource(resourceType int) int {
	return cfg.NumSubstrates + resourceType
}

// MemSlotPrototype returns the memory slot for a unified prototype index
// (stages, then males, then females; the same index getPerceiverIndex yields).
func (cfg Config) MemSlotPrototype(protoIdx int) int {
	return cfg.NumSubstrates + cfg.NumResourceTypes + protoIdx
}
