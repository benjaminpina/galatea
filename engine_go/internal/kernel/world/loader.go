package world

import (
	"fmt"
	"math"

	"galatea/engine/internal/adapters/storage"
)

// Load reads the project configuration and an environment from the database,
// constructs a fully allocated World, and populates it with initial agents
// and resources. This is the Cold Path entry point.
func Load(db *storage.DB, environmentID int64) (*World, error) {
	cfg, err := loadConfig(db, environmentID)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	w := New(cfg)

	if err := loadSubstrateMap(db, w, environmentID); err != nil {
		return nil, fmt.Errorf("load substrate map: %w", err)
	}

	if err := validateSubstrateMap(w); err != nil {
		return nil, fmt.Errorf("validate substrate map: %w", err)
	}

	if err := loadResources(db, w, environmentID); err != nil {
		return nil, fmt.Errorf("load resources: %w", err)
	}

	if err := loadAgents(db, w, environmentID); err != nil {
		return nil, fmt.Errorf("load agents: %w", err)
	}

	// Initial reserves are NOT set here: they come from the per-nutrient
	// metabolism initial_formula, which needs the formula evaluator. The engine
	// evaluates it once per initial agent in kernel.Build (initAgentReserves).
	for i := 0; i < w.Agents.Count; i++ {
		// Default speed and direction if not set.
		if w.Agents.Speed[i] <= 0 {
			w.Agents.Speed[i] = 1
		}
		if w.Agents.Direction[i] == 0 {
			w.Agents.Direction[i] = uint8(1 + i%8)
		}
	}

	return w, nil
}

// loadConfig reads dimensional information from the database to build Config.
func loadConfig(db *storage.DB, environmentID int64) (Config, error) {
	cfg := DefaultConfig()

	// Project name.
	projRepo := storage.NewProjectInfoRepo(db)
	proj, err := projRepo.Get()
	if err != nil {
		return cfg, err
	}
	if proj != nil {
		cfg.ProjectName = proj.Name
		cfg.Seed = proj.Seed
		// Project-level cap on perception radii (0 = none).
		if proj.MaxPerceptionRadius > 0 {
			cfg.MaxPerceptionRadius = float64(proj.MaxPerceptionRadius)
		}
	}

	// Nutrients.
	nutRepo := storage.NewNutrientRepo(db)
	nutrients, err := nutRepo.List()
	if err != nil {
		return cfg, err
	}
	cfg.NumNutrients = len(nutrients)
	cfg.NutrientIDToIdx = make(map[int64]int, len(nutrients))
	for i, n := range nutrients {
		cfg.NutrientIDToIdx[n.ID] = i
	}

	// Loci.
	locRepo := storage.NewLocusRepo(db)
	loci, err := locRepo.List()
	if err != nil {
		return cfg, err
	}
	cfg.NumLoci = len(loci)

	// Morphological characters.
	characters, err := loadCharacterNames(db)
	if err != nil {
		return cfg, err
	}
	cfg.NumCharacters = len(characters)

	// Stages.
	stageRepo := storage.NewStageRepo(db)
	stages, err := stageRepo.List()
	if err != nil {
		return cfg, err
	}
	cfg.NumStages = len(stages)

	// Prototypes.
	protoRepo := storage.NewPrototypeRepo(db)
	males, err := protoRepo.List("M")
	if err != nil {
		return cfg, err
	}
	females, err := protoRepo.List("F")
	if err != nil {
		return cfg, err
	}
	cfg.NumPrototypesM = len(males)
	cfg.NumPrototypesF = len(females)
	cfg.NumPrototypes = cfg.NumStages + cfg.NumPrototypesM + cfg.NumPrototypesF
	// Explicit mapping between within-sex index, PrototypeID (DB id - 1) and
	// perceiver index. See Config.ProtoIDWithinSex.
	cfg.PerceiverOfProto = make(map[int32]int, len(males)+len(females))
	for i, pr := range males {
		id := int32(pr.ID - 1)
		cfg.ProtoIDsM = append(cfg.ProtoIDsM, id)
		cfg.PerceiverOfProto[id] = cfg.NumStages + i
	}
	for i, pr := range females {
		id := int32(pr.ID - 1)
		cfg.ProtoIDsF = append(cfg.ProtoIDsF, id)
		cfg.PerceiverOfProto[id] = cfg.NumStages + cfg.NumPrototypesM + i
	}

	// Resource types: in unified model, NumResourceTypes = NumNutrients.
	cfg.NumResourceTypes = cfg.NumNutrients

	// Substrates.
	subRepo := storage.NewSubstrateRepo(db)
	substrates, err := subRepo.List()
	if err != nil {
		return cfg, err
	}
	cfg.NumSubstrates = len(substrates)
	cfg.SubstrateIDToIdx = make(map[int64]int, len(substrates))
	for i, sub := range substrates {
		cfg.SubstrateIDToIdx[sub.ID] = i
	}

	// Mixed-substrate compositions: resolve each mixed substrate into its
	// simple-substrate components (as 0-based indices + fractions), so the
	// kernel can combine their velocity and interaction contributions.
	cfg.SubstrateComposition = loadSubstrateCompositions(subRepo, substrates, cfg.SubstrateIDToIdx)

	// Environment dimensions.
	envRepo := storage.NewEnvironmentRepo(db)
	env, err := envRepo.GetByID(environmentID)
	if err != nil {
		return cfg, err
	}
	if env == nil {
		return cfg, fmt.Errorf("environment %d not found", environmentID)
	}
	cfg.GridWidth = env.Width
	cfg.GridHeight = env.Height

	// Behavior axis size (layout in behavior_index.go).
	cfg.NumBehaviors = NumBehaviorsFor(cfg.NumResourceTypes)

	// --- Populate user-defined names ---
	cfg.Names.NutrientNames = make([]string, len(nutrients))
	for i, n := range nutrients {
		cfg.Names.NutrientNames[i] = n.Name
	}
	cfg.Names.LocusNames = make([]string, len(loci))
	for i, l := range loci {
		cfg.Names.LocusNames[i] = l.Name
	}
	cfg.Names.CharacterNames = characters
	cfg.Names.SubstrateNames = make([]string, len(substrates))
	for i, s := range substrates {
		cfg.Names.SubstrateNames[i] = s.Name
	}
	cfg.Names.StageNames = make([]string, len(stages))
	for i, s := range stages {
		cfg.Names.StageNames[i] = s.Name
	}
	cfg.Names.PrototypeMNames = make([]string, len(males))
	for i, p := range males {
		cfg.Names.PrototypeMNames[i] = p.Name
	}
	cfg.Names.PrototypeFNames = make([]string, len(females))
	for i, p := range females {
		cfg.Names.PrototypeFNames[i] = p.Name
	}
	cfg.Names.BehaviorNames = BuildBehaviorNames(cfg.Names.NutrientNames)

	return cfg, nil
}

// emptySubstrateCell marks a map cell with no substrate assigned (stored 0) or
// with an ID outside the defined substrates. validateSubstrateMap rejects it.
const emptySubstrateCell int32 = -1

// loadSubstrateMap reads the substrate map rows from the DB and fills the grid.
//
// substrate_map_rows stores substrate database IDs (0 = empty cell), as written
// by the editor. This is the ONLY place where they are converted: the grid in
// memory holds 0-based substrate indices (resolved through
// Config.SubstrateIDToIdx, like every other substrate table), so no consumer
// (perception, reference, substrate field, GUI) adds or subtracts on its own.
func loadSubstrateMap(db *storage.DB, w *World, environmentID int64) error {
	rows, err := db.Conn.Query(
		"SELECT y_coord, map_data FROM substrate_map_rows WHERE environment_id = ? ORDER BY y_coord",
		environmentID,
	)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var y int
		var data string
		if err := rows.Scan(&y, &data); err != nil {
			return err
		}
		// Parse comma-separated substrate IDs into 0-based indices.
		toIdx := func(id int32) int32 {
			if idx, ok := w.Config.SubstrateIndex(int64(id)); ok {
				return int32(idx)
			}
			if w.Config.NumSubstrates == 0 {
				return 0 // No substrates defined: nothing to index, keep a safe value.
			}
			return emptySubstrateCell
		}
		x := 0
		num := int32(0)
		for _, ch := range data {
			if ch == ',' {
				if x < w.Substrates.Width {
					w.Substrates.Set(x, y, toIdx(num))
				}
				x++
				num = 0
			} else if ch >= '0' && ch <= '9' {
				num = num*10 + int32(ch-'0')
			}
		}
		// Handle last value (no trailing comma).
		if x < w.Substrates.Width {
			w.Substrates.Set(x, y, toIdx(num))
		}
	}
	return rows.Err()
}

// validateSubstrateMap checks that every cell holds a valid substrate when
// substrates exist (stored 0 or an ID above the substrate count is rejected).
func validateSubstrateMap(w *World) error {
	if w.Config.NumSubstrates == 0 {
		return nil // No substrates defined yet, nothing to validate.
	}
	for y := 0; y < w.Substrates.Height; y++ {
		for x := 0; x < w.Substrates.Width; x++ {
			if v := w.Substrates.Get(x, y); v < 0 || int(v) >= w.Config.NumSubstrates {
				return fmt.Errorf(
					"substrate map has empty cell at (%d, %d); all cells must have a substrate assigned before running simulation",
					x, y,
				)
			}
		}
	}
	return nil
}

// loadResources reads environment_sources and environment_oviposition_sites
// and populates ResourceArrays. Nutrient sources use their 0-based nutrient
// index as TypeID; oviposition sites use the ResourceTypeOvipositionSite
// sentinel, with Level=0 (eggs deposited so far) and MaxLevel=capacity.
func loadResources(db *storage.DB, w *World, environmentID int64) error {
	envRepo := storage.NewEnvironmentRepo(db)

	sources, err := envRepo.ListSources(environmentID)
	if err != nil {
		return err
	}
	for _, s := range sources {
		nutIdx, ok := w.Config.NutrientIndex(s.NutrientID)
		if !ok {
			return fmt.Errorf("source references unknown nutrient id %d", s.NutrientID)
		}
		idx := reserveResourceSlot(w)
		w.Resources.PosX[idx] = float64(s.PosX)
		w.Resources.PosY[idx] = float64(s.PosY)
		w.Resources.TypeID[idx] = int32(nutIdx)
		w.Resources.Level[idx] = int32(s.Level)
		w.Resources.MaxLevel[idx] = int32(s.MaxLevel)
		w.Resources.Quality[idx] = int32(s.Quality)
		w.Resources.RegenRate[idx] = s.RegenRate
		w.Resources.Count++
	}

	sites, err := envRepo.ListOvipositionSites(environmentID)
	if err != nil {
		return err
	}
	for _, o := range sites {
		idx := reserveResourceSlot(w)
		w.Resources.PosX[idx] = float64(o.PosX)
		w.Resources.PosY[idx] = float64(o.PosY)
		w.Resources.TypeID[idx] = ResourceTypeOvipositionSite
		w.Resources.Level[idx] = 0                    // Eggs deposited so far.
		w.Resources.MaxLevel[idx] = int32(o.Capacity) // Site capacity.
		w.Resources.Quality[idx] = int32(o.Quality)
		w.Resources.RegenRate[idx] = 1.0 // Egg count does not "regenerate".
		if w.SiteEggViability == nil {
			w.SiteEggViability = make(map[int]SiteEggFormulas)
		}
		w.SiteEggViability[idx] = SiteEggFormulas{Survive: o.EggSurviveFormula, Die: o.EggDieFormula}
		w.Resources.Count++
	}

	return nil
}

// reserveResourceSlot returns the index of the next free resource slot, growing
// the ResourceArrays if needed. It does NOT increment Count (the caller does,
// after filling the slot).
func reserveResourceSlot(w *World) int {
	idx := w.Resources.Count
	if idx >= w.Resources.Cap {
		newCap := w.Resources.Cap * 2
		if newCap == 0 {
			newCap = 64
		}
		w.Resources.PosX = growF64(w.Resources.PosX, newCap)
		w.Resources.PosY = growF64(w.Resources.PosY, newCap)
		w.Resources.TypeID = growI32(w.Resources.TypeID, newCap)
		w.Resources.Level = growI32(w.Resources.Level, newCap)
		w.Resources.MaxLevel = growI32(w.Resources.MaxLevel, newCap)
		w.Resources.Quality = growI32(w.Resources.Quality, newCap)
		w.Resources.RegenRate = growF64(w.Resources.RegenRate, newCap)
		w.Resources.Cap = newCap
	}
	return idx
}

// loadAgents reads environment_agents and populates AgentArrays.
func loadAgents(db *storage.DB, w *World, environmentID int64) error {
	envRepo := storage.NewEnvironmentRepo(db)
	agents, err := envRepo.ListAgents(environmentID)
	if err != nil {
		return err
	}

	// Map prototype DB id -> sex. An adult's sex is DEFINED BY ITS PROTOTYPE,
	// not by any per-agent field: every prototype has a fixed sex (M/F), and
	// only eggs/immature stages (no prototype) are sexless. We derive the sex
	// from the prototype to avoid inconsistent/undefined sexes on adults.
	protoSex, err := loadPrototypeSexMap(db)
	if err != nil {
		return fmt.Errorf("prototypes: %w", err)
	}

	loci, err := storage.NewLocusRepo(db).List()
	if err != nil {
		return fmt.Errorf("loci: %w", err)
	}
	for _, a := range agents {
		idx := w.AddAgent()
		setFounderGenotype(w, idx, loci)

		w.Agents.PosX[idx] = float64(a.PosX)
		w.Agents.PosY[idx] = float64(a.PosY)
		w.Agents.Age[idx] = int32(a.Age)

		if a.StageID != nil {
			w.Agents.StageID[idx] = int32(*a.StageID - 1) // 1-based to 0-based.
			w.Agents.Situation[idx] = SituationImmature
		}

		if a.PrototypeID != nil {
			w.Agents.PrototypeID[idx] = int32(*a.PrototypeID - 1)
			w.Agents.Situation[idx] = SituationRegular
			// Sex is derived from the prototype (the single source of truth).
			w.Agents.Sex[idx] = protoSex[*a.PrototypeID]
		} else {
			// No prototype -> egg/immature stage -> sexless until it matures.
			w.Agents.Sex[idx] = SexUndefined
		}

		// Initialize reserves to 0 (will be set by formula evaluation in the engine setup).
	}

	return nil
}

// setFounderGenotype gives an initial agent the genotype the legacy assigns in
// EditorEntornos.InsertaAgente: both alleles (paternal and maternal) of every
// locus take the locus' dominant value. Both are marked dominant, so the
// expressed value (codominance average) equals that value. The engine exposes
// every locus as both CL* (continuous) and DL* (discrete), so both arrays are
// filled; the discrete one rounds to the nearest integer. `loci` must be in the
// order used to size the world (storage.LocusRepo.List).
func setFounderGenotype(w *World, idx int, loci []storage.Locus) {
	numLoci := w.Config.NumLoci
	a := w.Agents
	for l := 0; l < numLoci && l < len(loci); l++ {
		v := loci[l].DominantValue
		for allele := 0; allele < 2; allele++ {
			k := idx*numLoci*2 + l*2 + allele
			a.GenotypeCont[k] = v
			a.GenotypeDisc[k] = int32(math.Round(v))
			a.DominanceCont[k] = 1
			a.DominanceDisc[k] = 1
		}
	}
}

// loadPrototypeSexMap returns a map from prototype DB id to its Sex constant.
func loadPrototypeSexMap(db *storage.DB) (map[int64]uint8, error) {
	m := make(map[int64]uint8)
	rows, err := db.Conn.Query("SELECT id, sex FROM prototypes")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int64
		var sex string
		if err := rows.Scan(&id, &sex); err != nil {
			continue
		}
		switch sex {
		case "M":
			m[id] = SexMale
		case "F":
			m[id] = SexFemale
		default:
			m[id] = SexUndefined
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return m, nil
}

// loadCharacterNames reads morphological character names from the DB.
func loadCharacterNames(db *storage.DB) ([]string, error) {
	rows, err := db.Conn.Query(
		"SELECT name FROM morphological_characters ORDER BY sort_order, id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var names []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		names = append(names, name)
	}
	return names, rows.Err()
}

// loadSubstrateCompositions builds, per substrate index, the simple-substrate
// components of each mixed substrate. `substrates` is the sort_order-ordered
// list (so its position is the 0-based substrate index used by SubstrateMap).
// Percentages are converted to fractions in [0,1].
func loadSubstrateCompositions(subRepo *storage.SubstrateRepo, substrates []storage.Substrate, idToIdx map[int64]int) [][]SubstrateComponent {
	comp := make([][]SubstrateComponent, len(substrates))
	for i, s := range substrates {
		if !s.IsMixed {
			continue
		}
		rows, err := subRepo.GetCompositions(s.ID)
		if err != nil {
			continue
		}
		for _, c := range rows {
			simpleIdx, ok := idToIdx[c.SimpleSubstrateID]
			if !ok {
				continue
			}
			comp[i] = append(comp[i], SubstrateComponent{
				SimpleIdx: simpleIdx,
				Fraction:  float64(c.Percentage) / 100.0,
			})
		}
	}
	return comp
}
