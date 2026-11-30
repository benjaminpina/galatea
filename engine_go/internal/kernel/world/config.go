// Package world defines the Data-Oriented Design (DOD) structures for the
// Galatea simulation kernel. All mutable state is stored in contiguous parallel
// slices (Struct of Arrays) for optimal CPU cache utilization.
package world

// Config holds the dimensional parameters of a simulation project.
// These values are determined once during the Cold Path (loading from DB)
// and remain immutable during the simulation Hot Path.
type Config struct {
	// OvipositSitesOnly restricts oviposition to contiguous oviposition sites,
	// as in the legacy (no eggs on carrier agents). Validation option
	// (docs/validacion/, item 48); off by default, so normal runs keep the
	// carrier-agent path accepted in item 33.
	OvipositSitesOnly bool

	// ProjectName is the human-readable name of this project.
	ProjectName string

	// NumNutrients is the number of nutrient types defined (0..N).
	NumNutrients int
	// NutrientIDToIdx maps a nutrient's database ID to its 0-based index
	// (its position in the nutrient list). IDs need not be contiguous or start
	// at 1. Use NutrientIndex instead of computing id-1.
	NutrientIDToIdx map[int64]int

	// NumLoci is the number of genetic loci defined (0..N).
	NumLoci int

	// NumCharacters is the number of morphological characters defined (0..N).
	// Independent from NumLoci — characters are phenotypic traits, loci are hereditary.
	NumCharacters int

	// NumStages is the number of immature life stages (0..N).
	NumStages int

	// NumPrototypesM is the number of male adult prototypes (0..N).
	NumPrototypesM int

	// NumPrototypesF is the number of female adult prototypes (0..N).
	NumPrototypesF int

	// NumPrototypes is the total prototype count (stages + males + females).
	// Used for interaction matrix dimensions.
	NumPrototypes int

	// NumResourceTypes is the number of resource/dynamic element types (0..N).
	// In the unified model, this equals NumNutrients (each nutrient = its source type).
	NumResourceTypes int

	// NumSubstrates is the total number of substrate types (simple + mixed).
	NumSubstrates int

	// NumBehaviors is the number of possible behavioral decisions.
	// Base behaviors: move, rest, feed×NumResourceTypes, fight×2, court×2, oviposit, die.
	NumBehaviors int

	// NumDirections is always 8 (the 8 cardinal/intercardinal directions).
	NumDirections int

	// GridWidth is the width of the simulation environment in cells.
	GridWidth int

	// GridHeight is the height of the simulation environment in cells.
	GridHeight int

	// MaxPerceptionRadius is the project's cap, in cells, on any perception
	// radius (project_info.max_perception_radius). 0 means no cap: the
	// effective limit is then the grid diagonal, which no perception can
	// exceed, so behavior is unchanged. A larger radius (constant or returned
	// by a formula) is clipped to the cap. See ClampPerceptionRadius.
	MaxPerceptionRadius float64
	// Seed is the project's random seed (project_info.seed). nil = random.
	// kernel.Build uses it when EngineConfig.Seed is not set.
	Seed *uint64
	// InitialCapacity is the pre-allocated capacity for agent/egg slices.
	InitialCapacity int

	// Names holds user-defined names for entities (nutrients, loci, substrates, etc.).
	// Loaded from the DB during the Cold Path.
	Names Names

	// SubstrateComposition holds, per substrate index, the simple-substrate
	// components of a MIXED substrate (empty for simple substrates). A mixed
	// substrate's velocity and interaction contributions are the weighted
	// combination of its components (legacy Entorno.Mixtos), so the kernel
	// resolves a mixed cell into its components at runtime instead of treating
	// it as an opaque id. Indexed by 0-based substrate index.
	SubstrateComposition [][]SubstrateComponent
	// SubstrateIDToIdx maps a substrate's database ID to its 0-based index
	// (position in the sort_order-ordered list). It is the ONLY way to convert
	// a substrate ID read from any table (map, velocities, attractiveness,
	// interaction, compositions) into an index; IDs need not be contiguous.
	SubstrateIDToIdx map[int64]int

	// PrototypeID convention (single, project-wide): Agents.PrototypeID holds
	// the prototype's database ID minus 1. It is NOT an index within the sex
	// and NOT the unified perceiver index. These tables are the only sanctioned
	// conversions between the three spaces:
	//
	//   within-sex index (sort_order) <-> PrototypeID <-> perceiver index
	//
	// ProtoIDsM[i] / ProtoIDsF[i] is the PrototypeID of the i-th male/female
	// prototype (by sort_order). PerceiverOfProto maps a PrototypeID to its
	// unified perceiver index (stages, then males, then females). Empty when the
	// config was not loaded from a database (unit tests); the accessors then fall
	// back to treating PrototypeID as the within-sex index.
	ProtoIDsM, ProtoIDsF []int32
	PerceiverOfProto     map[int32]int
}

// ProtoIDWithinSex converts a 0-based prototype index within a sex (as used by
// the assignment priorities) to the PrototypeID stored in Agents.PrototypeID.
func (cfg Config) ProtoIDWithinSex(female bool, i int) int32 {
	ids := cfg.ProtoIDsM
	if female {
		ids = cfg.ProtoIDsF
	}
	if i >= 0 && i < len(ids) {
		return ids[i]
	}
	return int32(i) // no table (tests): the index itself.
}

// PerceiverIndexOfProto converts a PrototypeID of an adult of the given sex to
// the unified perceiver index (stages, then males, then females).
func (cfg Config) PerceiverIndexOfProto(female bool, protoID int32) int {
	if idx, ok := cfg.PerceiverOfProto[protoID]; ok {
		return idx
	}
	// No table (tests): protoID is the within-sex index.
	if female {
		return cfg.NumStages + cfg.NumPrototypesM + int(protoID)
	}
	return cfg.NumStages + int(protoID)
}

// SubstrateIndex returns the 0-based index of the substrate with the given
// database ID, and false if no such substrate exists.
func (cfg Config) SubstrateIndex(id int64) (int, bool) {
	idx, ok := cfg.SubstrateIDToIdx[id]
	return idx, ok
}

// NutrientIndex returns the 0-based index of the nutrient with the given
// database ID, and false if no such nutrient exists. A Config without a table
// (hand-built in tests) falls back to id-1 within [0, NumNutrients).
func (cfg Config) NutrientIndex(id int64) (int, bool) {
	if cfg.NutrientIDToIdx == nil {
		idx := int(id - 1)
		return idx, idx >= 0 && idx < cfg.NumNutrients
	}
	idx, ok := cfg.NutrientIDToIdx[id]
	return idx, ok
}

// SubstrateComponent is one simple-substrate share of a mixed substrate:
// SimpleIdx is the 0-based index of the simple substrate, Fraction is its
// weight in [0,1] (the DB percentage / 100).
type SubstrateComponent struct {
	SimpleIdx int
	Fraction  float64
}

// IsMixedSubstrate reports whether the substrate at index i is mixed (has
// components).
func (cfg Config) IsMixedSubstrate(i int) bool {
	return i >= 0 && i < len(cfg.SubstrateComposition) && len(cfg.SubstrateComposition[i]) > 0
}

// DefaultConfig returns a Config with sensible defaults for unset fields.
func DefaultConfig() Config {
	return Config{
		NumDirections:   8,
		InitialCapacity: 1024,
	}
}

// ClampPerceptionRadius clips a perception radius to MaxPerceptionRadius.
// With no cap configured (<= 0) it returns r unchanged. Negative radii are
// kept as they are: they mean "perceives nothing" to the callers.
func (c Config) ClampPerceptionRadius(r float64) float64 {
	if c.MaxPerceptionRadius > 0 && r > c.MaxPerceptionRadius {
		return c.MaxPerceptionRadius
	}
	return r
}
