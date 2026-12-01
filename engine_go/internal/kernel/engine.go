// Package kernel contains the simulation engine that orchestrates all systems.
package kernel

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"math"
	"sort"
	"strings"

	"galatea/engine/internal/adapters/storage"
	"galatea/engine/internal/kernel/formulas"
	"galatea/engine/internal/kernel/rng"
	"galatea/engine/internal/kernel/spatial"
	"galatea/engine/internal/kernel/systems"
	"galatea/engine/internal/kernel/world"
)

// Engine is the main simulation controller. It loads a project from a database,
// builds the execution pipeline during the Cold Path, and runs the tick loop
// during the Hot Path.
type Engine struct {
	World *world.World
	DB    *storage.DB
	RunID int64

	// Grids for spatial queries.
	AgentGrid    *spatial.Grid
	ResourceGrid *spatial.Grid

	// Formula engine.
	Registry   *formulas.Registry
	Eval       *formulas.Evaluator
	EnvBuilder *formulas.EnvBuilder

	// Configuration for sub-systems.
	OntogenyCfg   systems.OntogenyConfig
	GeneticsCfg   systems.GeneticsConfig
	ReproCfg      systems.ReproductionConfig
	BehaviorCosts []int32 // Flat: [behavior * numNutrients + nutrient] = cost.
	OptimalLevels []int32 // Per nutrient: level needed for reproduction.
	Longevity     int32   // Default adult longevity (ticks).
	CombatTimeout int32   // Max ticks in combat before timeout.
	CourtTimeout  int32   // Max ticks in courtship before timeout.

	// Precomputed perception config from the DB (attractiveness tables).
	// Layouts:
	//   agentAttrArr/agentRadiiArr:       [observedIdx * NumPrototypes + perceiverIdx]
	//   resourceAttrArr/resourceRadiiArr: [resourceType * NumPrototypes + perceiverIdx]
	// Attraction defaults to 0 (no attraction); radii default to cellSize.
	agentAttrArr     []int32
	resourceAttrArr  []int32
	agentRadiiArr    []float64
	resourceRadiiArr []float64
	// agentDyn/resourceDyn hold the registry keys of the dynamic (per-pair)
	// attractiveness and radius formulas. Nil when every pair is constant.
	agentDyn    *systems.DynamicPairs
	resourceDyn *systems.DynamicPairs

	// substrateField holds the precomputed constant-case substrate perception
	// (enfoque B). Nil when no constant substrate attractiveness is configured.
	substrateField *systems.SubstrateField

	// dynamicSubstrates flags substrates whose formulas are dynamic and must be
	// swept per-agent (enfoque B dynamic case).
	dynamicSubstrates systems.DynamicSubstrateSpec

	// Write buffer for simulation results.
	WriteBuffer *storage.WriteBuffer

	// Reusable permutation slice for agent ordering.
	permutation []int

	// Per-agent reference values (reusable, evaluated per tick).
	agentRef *systems.AgentRef
	// tickRefs[i] holds agent i's reference values, evaluated once per tick by
	// refreshRefs (legacy ProveeValoresReferencia runs once per tick). Grown on
	// demand and never shrunk, so the Hot Path does not allocate once warm.
	tickRefs []systems.AgentRef

	// Tick callback (optional, called after each tick with tick number).
	OnTick func(tick int64)
}

// EngineConfig holds parameters for building an engine.
type EngineConfig struct {
	EnvironmentID int64
	CellSize      float64 // Spatial grid cell size (default: 15).
	Longevity     int32   // Default longevity if not formula-driven.
	// CombatTimeout and CourtTimeout are NOT in the legacy: there a combat or
	// courtship only ends when someone retreats, rejects or copulates, so it
	// can last indefinitely. They are a safeguard added by the new engine so
	// an interaction in which nobody resolves does not freeze both agents
	// forever. On timeout, combat ends with no winner and courtship ends as a
	// rejection (no refractory period). Set a very large value to approximate
	// the legacy behavior.
	CombatTimeout  int32 // Max ticks in combat. Default: 20.
	CourtTimeout   int32 // Max ticks in courtship. Default: 30.
	WriteBufferCfg storage.WriteBufferConfig
	// Seed, when non-nil, makes the run reproducible: the same seed and project
	// give the same series of counts. Nil (the default) seeds from entropy.
	Seed *uint64
}

// DefaultEngineConfig returns sensible defaults.
func DefaultEngineConfig(environmentID int64) EngineConfig {
	return EngineConfig{
		EnvironmentID:  environmentID,
		CellSize:       15.0,
		Longevity:      1000,
		CombatTimeout:  20,
		CourtTimeout:   30,
		WriteBufferCfg: storage.DefaultWriteBufferConfig(),
	}
}

// Build constructs the engine from a database (Cold Path).
// It loads the world, compiles formulas, builds spatial grids, and prepares all configs.
func Build(db *storage.DB, cfg EngineConfig) (*Engine, error) {
	// Load world from DB.
	w, err := world.Load(db, cfg.EnvironmentID)
	if err != nil {
		return nil, fmt.Errorf("engine build: load world: %w", err)
	}
	// One generator per engine, shared by the world, the formula registry and
	// the evaluator. A configured seed makes every draw reproducible.
	// An explicit EngineConfig.Seed (the CLI --seed flag) takes priority over
	// the project's stored seed.
	seed := cfg.Seed
	if seed == nil {
		seed = w.Config.Seed
	}
	w.Rng = rng.New(seed)

	// Build spatial grids.
	cellSize := cfg.CellSize
	if cellSize <= 0 {
		cellSize = 15.0
	}
	agentGrid := spatial.NewGrid(cellSize, w.Agents.Cap)
	resourceGrid := spatial.NewGrid(cellSize, w.Resources.Cap)

	// Populate grids with initial positions.
	for i := 0; i < w.Agents.Count; i++ {
		agentGrid.Insert(int32(i), w.Agents.PosX[i], w.Agents.PosY[i])
	}
	for i := 0; i < w.Resources.Count; i++ {
		resourceGrid.Insert(int32(i), w.Resources.PosX[i], w.Resources.PosY[i])
	}

	// Formula registry: load custom functions from DB, then compile formulas.
	registry := formulas.NewRegistry()
	registry.SetRand(w.Rng)

	// Load user-defined custom functions.
	customFuncRows, err := db.Conn.Query(
		"SELECT name, params, body FROM custom_functions ORDER BY sort_order")
	if err == nil {
		defer customFuncRows.Close()
		for customFuncRows.Next() {
			var name, params, body string
			if err := customFuncRows.Scan(&name, &params, &body); err != nil {
				continue
			}
			paramList := splitCSV(params)
			if regErr := registry.CustomFuncs().Register(name, paramList, body); regErr != nil {
				// Log but don't fail: invalid user functions are skipped.
				_ = regErr
			}
		}
		err = customFuncRows.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("engine build: load custom_functions: %w", err)
	}

	eval := formulas.NewEvaluator(128)
	eval.SetRand(w.Rng)
	envBuilder := formulas.NewEnvBuilder(eval, w.Config)
	// Registry keys are built from indices; precompute them once so the Hot
	// Path does not format strings per lookup.
	systems.PrecomputeKeys(
		max(w.Config.NumPrototypes, max(w.Config.NumResourceTypes, w.Config.NumSubstrates)),
		w.Config.NumPrototypes, w.Config.NumBehaviors)

	// Compile morphology formulas from prototype_morphology table.
	// Key pattern: "morph.<prototypeID>.<characterIdx>.gen" and ".env"
	morphRows, err := db.Conn.Query(
		`SELECT pm.prototype_id, pm.character_id, pm.genetic_formula, pm.environmental_formula,
		        mc.sort_order
		 FROM prototype_morphology pm
		 JOIN morphological_characters mc ON mc.id = pm.character_id
		 ORDER BY pm.prototype_id, mc.sort_order`)
	if err == nil {
		defer morphRows.Close()
		for morphRows.Next() {
			var protoID, charID, sortOrder int64
			var genFormula, envFormula string
			if err := morphRows.Scan(&protoID, &charID, &genFormula, &envFormula, &sortOrder); err != nil {
				continue
			}
			charIdx := int(sortOrder - 1) // sort_order is 1-based
			genKey := fmt.Sprintf("morph.%d.%d.gen", protoID, charIdx)
			envKey := fmt.Sprintf("morph.%d.%d.env", protoID, charIdx)
			if compErr := registry.Compile(genKey, genFormula); compErr != nil {
				_ = compErr // Skip invalid formulas silently.
			}
			if compErr := registry.Compile(envKey, envFormula); compErr != nil {
				_ = compErr
			}
		}
		err = morphRows.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("engine build: load prototype_morphology: %w", err)
	}

	// Also compile default expressions for characters without prototype overrides.
	defaultCharRows, err := db.Conn.Query(
		"SELECT id, default_expression, sort_order FROM morphological_characters ORDER BY sort_order")
	if err == nil {
		defer defaultCharRows.Close()
		for defaultCharRows.Next() {
			var charID, sortOrder int64
			var defaultExpr string
			if err := defaultCharRows.Scan(&charID, &defaultExpr, &sortOrder); err != nil {
				continue
			}
			charIdx := int(sortOrder - 1)
			key := fmt.Sprintf("morph.default.%d", charIdx)
			if compErr := registry.Compile(key, defaultExpr); compErr != nil {
				_ = compErr
			}
		}
		err = defaultCharRows.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("engine build: load morphological_characters: %w", err)
	}

	// Compile metabolism formulas.
	metabRows, err := db.Conn.Query(
		"SELECT nutrient_id, min_formula, critical_formula, optimal_formula, max_formula, initial_formula FROM metabolism ORDER BY nutrient_id")
	if err == nil {
		defer metabRows.Close()
		for metabRows.Next() {
			var nutID int64
			var minF, critF, optF, maxF, initF string
			if err := metabRows.Scan(&nutID, &minF, &critF, &optF, &maxF, &initF); err != nil {
				continue
			}
			nIdx, ok := w.Config.NutrientIndex(nutID)
			if !ok {
				continue
			}
			registry.Compile(fmt.Sprintf("metabolism.%d.min", nIdx), minF)
			registry.Compile(fmt.Sprintf("metabolism.%d.critical", nIdx), critF)
			registry.Compile(fmt.Sprintf("metabolism.%d.optimal", nIdx), optF)
			registry.Compile(fmt.Sprintf("metabolism.%d.max", nIdx), maxF)
			registry.Compile(fmt.Sprintf(initialReserveKeyFmt, nIdx), initF)
		}
		err = metabRows.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("engine build: load metabolism: %w", err)
	}

	// Compile prototype formulas (longevity, refractories, offspring sex ratio).
	// reference.go looks these up under the agent's PrototypeID, which the world
	// loader sets to (DB id - 1). So we compile under that same index.
	protoFormulaRows, err := db.Conn.Query(
		`SELECT id, longevity_formula, refractory_combat_formula,
		        refractory_courtship_formula, sex_ratio_males_formula,
		        sex_ratio_females_formula
		 FROM prototypes ORDER BY id`)
	if err == nil {
		defer protoFormulaRows.Close()
		for protoFormulaRows.Next() {
			var protoID int64
			var longF, refCombatF, refCourtF, ratioMF, ratioFF string
			if err := protoFormulaRows.Scan(&protoID, &longF, &refCombatF, &refCourtF, &ratioMF, &ratioFF); err != nil {
				continue
			}
			// protoID is 1-based in DB, but engine uses 0-based index.
			pIdx := int(protoID - 1)
			registry.Compile(fmt.Sprintf("prototype.%d.longevity", pIdx), longF)
			registry.Compile(fmt.Sprintf("prototype.%d.refractory_combat", pIdx), refCombatF)
			registry.Compile(fmt.Sprintf("prototype.%d.refractory_courtship", pIdx), refCourtF)
			registry.Compile(fmt.Sprintf("prototype.%d.sex_ratio_males", pIdx), ratioMF)
			registry.Compile(fmt.Sprintf("prototype.%d.sex_ratio_females", pIdx), ratioFF)
		}
		err = protoFormulaRows.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("engine build: load prototypes: %w", err)
	}

	// Compile behavior cost formulas.
	costRows, err := db.Conn.Query(
		"SELECT behavior, nutrient_id, cost_formula FROM behavior_costs")
	if err == nil {
		defer costRows.Close()
		for costRows.Next() {
			var behavior string
			var nutID int64
			var costF string
			if err := costRows.Scan(&behavior, &nutID, &costF); err != nil {
				continue
			}
			nIdx, ok := w.Config.NutrientIndex(nutID)
			if !ok {
				continue
			}
			// Map the editor's behavior name to the engine's numeric behavior
			// index, then compile under the SAME key reference.go reads
			// ("behavior_cost.<behaviorIdx>.<nutrientIdx>"). Previously this
			// used a "behavior_cost_named.*" key that reference.go never read,
			// so the behavior_costs table had no effect at all.
			// "Feed" is generic: its row for nutrient n is the cost, in
			// nutrient n, of feeding on ANY source (item 51). The legacy
			// CostosAlimentacion is a feed-behavior x nutrient matrix, but the
			// editor and the schema only hold one Feed cost per nutrient. Before,
			// that formula was compiled only for the Feed_<n> x n cell, and the
			// cells Feed_<m> x n (m != n) were never set, so they took the
			// default cost of 1: feeding on water silently charged 1 of every
			// other nutrient, which starved the agents (item 51).
			if behavior == "Feed" {
				for m := 0; m < w.Config.NumResourceTypes; m++ {
					bIdx := behaviorNameToIndex(behavior, m, w.Config)
					if bIdx < 0 {
						continue
					}
					registry.Compile(
						fmt.Sprintf("behavior_cost.%d.%d", bIdx, nIdx), costF)
				}
				continue
			}
			bIdx := behaviorNameToIndex(behavior, nIdx, w.Config)
			if bIdx < 0 {
				continue
			}
			registry.Compile(
				fmt.Sprintf("behavior_cost.%d.%d", bIdx, nIdx), costF)
		}
		err = costRows.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("engine build: load behavior_costs: %w", err)
	}

	// Compile feeding-gain formulas (how much nutrient is taken per feeding).
	// Key: "feeding_gain.<nutrientIdx>". Mirrors the legacy Alimentacion.Ganancias.
	feedRows, err := db.Conn.Query(
		"SELECT nutrient_id, gain_formula FROM feeding_gains")
	if err == nil {
		defer feedRows.Close()
		for feedRows.Next() {
			var nutID int64
			var gainF string
			if err := feedRows.Scan(&nutID, &gainF); err != nil {
				continue
			}
			nIdx, ok := w.Config.NutrientIndex(nutID)
			if !ok {
				continue
			}
			registry.Compile(fmt.Sprintf("feeding_gain.%d", nIdx), gainF)
		}
		err = feedRows.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("engine build: load feeding_gains: %w", err)
	}

	// Compile substrate velocity formulas.
	velRows, err := db.Conn.Query(
		"SELECT substrate_id, velocity_formula FROM substrate_velocities")
	if err == nil {
		defer velRows.Close()
		for velRows.Next() {
			var subID int64
			var velF string
			if err := velRows.Scan(&subID, &velF); err != nil {
				continue
			}
			// Key by 0-based substrate index, the same index the world map
			// and substrateVelocity use.
			subIdx, ok := w.Config.SubstrateIndex(subID)
			if !ok {
				continue
			}
			registry.Compile(fmt.Sprintf("substrate_velocity.%d", subIdx), velF)
		}
		err = velRows.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("engine build: load substrate_velocities: %w", err)
	}

	// Compile the egg viability formulas of each oviposition site (keyed by
	// resource index, the same index the eggs use as carrier).
	for resIdx, f := range w.SiteEggViability {
		if err := registry.Compile(systems.SiteEggKey(resIdx, true), f.Survive); err != nil {
			return nil, fmt.Errorf("engine build: site %d egg survive formula: %w", resIdx, err)
		}
		if err := registry.Compile(systems.SiteEggKey(resIdx, false), f.Die); err != nil {
			return nil, fmt.Errorf("engine build: site %d egg die formula: %w", resIdx, err)
		}
	}
	// Load and evaluate reproduction formulas from the singleton table.
	// These are global (not per-agent), so we evaluate them once here and use
	// the values directly in reproCfg instead of hardcoded constants.
	// Defaults (used if the row is missing) mirror the schema defaults.
	reproVals := struct {
		maxGametes, maxSperm, packs, paternity, maxStored, eggsPerCycle int32
		fracFert, consumption, eggFrac, packFrac, spermDeg              float64
	}{
		maxGametes: 10, maxSperm: 10, packs: 1, paternity: 100,
		maxStored: 5, eggsPerCycle: 1,
		fracFert: 0.5, consumption: 0.1, eggFrac: 0.5, packFrac: 0.5,
		spermDeg: 0.05,
	}
	var reproRow struct {
		maxEggs, maxSperm, packs, fracFert, paternity, maxStored, consumption, eggsPerCycle, eggFrac, packFrac, spermDeg string
	}
	err = db.Conn.QueryRow(
		`SELECT max_eggs_formula, max_sperm_packs_formula, packs_transferred_formula,
		        fraction_fertilized_formula, paternity_formula, max_stored_packs_formula,
		        consumption_rate_formula, eggs_per_cycle_formula, egg_fraction_formula,
		        pack_fraction_formula, sperm_degradation_formula
		 FROM reproduction WHERE id = 1`).Scan(
		&reproRow.maxEggs, &reproRow.maxSperm, &reproRow.packs,
		&reproRow.fracFert, &reproRow.paternity, &reproRow.maxStored,
		&reproRow.consumption, &reproRow.eggsPerCycle, &reproRow.eggFrac,
		&reproRow.packFrac, &reproRow.spermDeg)
	if err == nil {
		// The gamete maximum is compiled into the registry, one key per sex,
		// because it is re-evaluated per-agent (agents may have formulas
		// referencing their own state): males use max_sperm_packs_formula and
		// females max_eggs_formula. The rest are global scalars used directly
		// in reproCfg.
		registry.Compile(systems.MaxGametesKeyF, reproRow.maxEggs)
		registry.Compile(systems.MaxGametesKeyM, reproRow.maxSperm)

		reproVals.maxGametes = evalConstFormula(eval, reproRow.maxEggs, reproVals.maxGametes)
		reproVals.maxSperm = evalConstFormula(eval, reproRow.maxSperm, reproVals.maxSperm)
		reproVals.packs = evalConstFormula(eval, reproRow.packs, reproVals.packs)
		reproVals.paternity = evalConstFormula(eval, reproRow.paternity, reproVals.paternity)
		reproVals.maxStored = evalConstFormula(eval, reproRow.maxStored, reproVals.maxStored)
		reproVals.eggsPerCycle = evalConstFormula(eval, reproRow.eggsPerCycle, reproVals.eggsPerCycle)
		reproVals.fracFert = evalConstFloatFormula(eval, reproRow.fracFert, reproVals.fracFert)
		reproVals.consumption = evalConstFloatFormula(eval, reproRow.consumption, reproVals.consumption)
		reproVals.eggFrac = evalConstFloatFormula(eval, reproRow.eggFrac, reproVals.eggFrac)
		reproVals.packFrac = evalConstFloatFormula(eval, reproRow.packFrac, reproVals.packFrac)
		reproVals.spermDeg = evalConstFloatFormula(eval, reproRow.spermDeg, reproVals.spermDeg)
	} else if errors.Is(err, sql.ErrNoRows) {
		// No reproduction row: still register a default max_gametes so the
		// per-agent lookup has something.
		registry.Compile(systems.MaxGametesKeyF, "10")
		registry.Compile(systems.MaxGametesKeyM, "10")
	} else {
		return nil, fmt.Errorf("engine build: load reproduction: %w", err)
	}

	// Compile gamete cost formulas, keyed by sex so male and female costs are
	// kept separate ("gamete_cost.<M|F>.<nutrientIdx>"). Previously the sex was
	// dropped and whichever row compiled last won for both sexes.
	gameteCostRows, err := db.Conn.Query(
		"SELECT sex, nutrient_id, cost_formula FROM gamete_costs")
	if err == nil {
		defer gameteCostRows.Close()
		for gameteCostRows.Next() {
			var sex string
			var nutID int64
			var costF string
			if err := gameteCostRows.Scan(&sex, &nutID, &costF); err != nil {
				continue
			}
			nIdx, ok := w.Config.NutrientIndex(nutID)
			if !ok {
				continue
			}
			registry.Compile(fmt.Sprintf("gamete_cost.%s.%d", sex, nIdx), costF)
		}
		err = gameteCostRows.Err()
	}
	if err != nil {
		return nil, fmt.Errorf("engine build: load gamete_costs: %w", err)
	}

	// Compile movement tendency formulas (relative-turn weights).
	// The editor stores a turnIndex (0..7) ordered by turn angle; the engine's
	// tendency array uses relative-direction slots (DirNW=0..DirSE=7).
	// turnSlotToEngine maps the DB turnIndex to the engine tendency slot.
	if err := compileTendencies(db, registry, w.Config); err != nil {
		return nil, fmt.Errorf("engine build: load tendencies: %w", err)
	}

	// Compile the behavior-probability interaction matrices (agents, sources,
	// substrates). These modulate VDecision per perceived element in the hot
	// perception loop (see systems.Perceive), mirroring the legacy
	// PromediaProbaDecision accumulation.
	if err := compileInteractionAgents(db, registry, w.Config); err != nil {
		return nil, fmt.Errorf("engine build: load interactions: %w", err)
	}
	if err := compileInteractionSources(db, registry, w.Config); err != nil {
		return nil, fmt.Errorf("engine build: load interactions: %w", err)
	}
	if err := compileInteractionSites(db, registry, w.Config); err != nil {
		return nil, fmt.Errorf("engine build: load interactions: %w", err)
	}
	if err := compileInteractionSubstrates(db, registry, w.Config); err != nil {
		return nil, fmt.Errorf("engine build: load interactions: %w", err)
	}

	// Compile the per-prototype combat/courtship strategy matrices. These make
	// combat/courtship decisions respond to the opponent's last action
	// (legacy Combate[i,j] / Cortejo[i,j]).
	if err := compileCombatMatrices(db, registry); err != nil {
		return nil, fmt.Errorf("engine build: load strategy matrices: %w", err)
	}
	if err := compileCourtshipMatrices(db, registry); err != nil {
		return nil, fmt.Errorf("engine build: load strategy matrices: %w", err)
	}

	// Precompute attractiveness + radius arrays from the DB. Attraction
	// defaults to 0 (no attraction); radii default to cellSize. This ensures
	// agents/resources only attract when the user configures it, instead of a
	// hardcoded constant, while still perceiving at cellSize by default.
	agentAttrArr, agentRadiiArr, agentDyn, err := buildAgentAttractiveness(db, w.Config, registry, eval, cellSize)
	if err != nil {
		return nil, fmt.Errorf("engine build: load attractiveness: %w", err)
	}
	resourceAttrArr, resourceRadiiArr, resourceDyn, err := buildResourceAttractiveness(db, w.Config, registry, eval, cellSize)
	if err != nil {
		return nil, fmt.Errorf("engine build: load attractiveness: %w", err)
	}

	// Precompute the CONSTANT-case substrate perception field (enfoque B): for
	// substrates whose attractiveness/radius formulas do not depend on state,
	// the per-agent radius sweep is computed once here per (perceiver, cell),
	// eliminating the legacy O(agents × radius² × ticks) hot-spot. Dynamic
	// substrate formulas are skipped for now (handled by a later hot-path branch).
	substrateField, dynamicSubstrates, err := buildSubstrateAttractiveness(db, w, registry, eval, cellSize)
	if err != nil {
		return nil, fmt.Errorf("engine build: load attractiveness: %w", err)
	}

	// Build default behavior costs (1 per nutrient per non-rest behavior).
	numBeh := w.Config.NumBehaviors
	numNut := w.Config.NumNutrients
	behaviorCosts := make([]int32, numBeh*numNut)
	for b := 0; b < numBeh; b++ {
		if b == 1 { // Rest has no cost.
			continue
		}
		for n := 0; n < numNut; n++ {
			behaviorCosts[b*numNut+n] = 1
		}
	}

	// Default optimal levels for reproduction.
	optimalLevels := make([]int32, numNut)
	for n := range optimalLevels {
		optimalLevels[n] = 50
	}

	// Default reproduction config.
	gameteCosts := make([]int32, numNut)
	for n := range gameteCosts {
		gameteCosts[n] = 5
	}
	reproCfg := systems.ReproductionConfig{
		MaxGametes:         reproVals.maxGametes,
		GameteCosts:        gameteCosts,
		PacksTransferred:   reproVals.packs,
		MaxStoredPacks:     reproVals.maxStored,
		FractionFertilized: reproVals.fracFert,
		PackFraction:       reproVals.packFrac,
		EggFraction:        reproVals.eggFrac,
		EggsPerCycle:       reproVals.eggsPerCycle,
		Paternity:          reproVals.paternity,
		ConsumptionRate:    reproVals.consumption,
		SpermDegradation:   reproVals.spermDeg,
		// Fallback sex ratio; overridden per-female in ResolveCourtshipDynamics
		// using the mother's prototype sex_ratio_males/females formulas.
		MaleRatio:   50,
		FemaleRatio: 50,
	}

	// Ontogeny config: load real stages from the DB (falls back to sensible
	// defaults only when the stages table is empty).
	stageConfigs, err := buildStagesFromDB(db, w.Config, numNut, eval, registry)
	if err != nil {
		return nil, fmt.Errorf("engine build: load stages: %w", err)
	}
	priorityM, criteriaM, err := buildAssignmentCriteria(db, registry, "M", w.Config.NumPrototypesM)
	if err != nil {
		return nil, fmt.Errorf("engine build: load assignment criteria: %w", err)
	}
	priorityF, criteriaF, err := buildAssignmentCriteria(db, registry, "F", w.Config.NumPrototypesF)
	if err != nil {
		return nil, fmt.Errorf("engine build: load assignment criteria: %w", err)
	}

	// Create the simulation run record only once every table has loaded, so a
	// failed load does not leave an orphan run behind.
	runRepo := storage.NewSimRunRepo(db)
	runID, err := runRepo.Create(cfg.EnvironmentID)
	if err != nil {
		return nil, fmt.Errorf("engine build: create run: %w", err)
	}

	// Build write buffer.
	wb := storage.NewWriteBuffer(db, runID, cfg.WriteBufferCfg)
	ontCfg := systems.OntogenyConfig{
		NumStages:           w.Config.NumStages,
		NumPrototypesM:      w.Config.NumPrototypesM,
		NumPrototypesF:      w.Config.NumPrototypesF,
		Stages:              stageConfigs,
		AssignmentPriorityM: priorityM,
		AssignmentPriorityF: priorityF,
		AssignmentCriteriaM: criteriaM,
		AssignmentCriteriaF: criteriaF,
		Registry:            registry,
		Eval:                eval,
		EnvBuilder:          envBuilder,
	}

	// Genetics config: mutation rates and ranges come from the loci table.
	lociDefs, err := storage.NewLocusRepo(db).List()
	if err != nil {
		return nil, fmt.Errorf("engine build: load loci: %w", err)
	}
	genCfg := buildGeneticsConfig(w.Config.NumLoci, lociDefs)

	// Pre-allocate permutation slice.
	permutation := make([]int, w.Agents.Cap)

	e := &Engine{
		World:             w,
		DB:                db,
		RunID:             runID,
		AgentGrid:         agentGrid,
		ResourceGrid:      resourceGrid,
		Registry:          registry,
		Eval:              eval,
		EnvBuilder:        envBuilder,
		OntogenyCfg:       ontCfg,
		GeneticsCfg:       genCfg,
		ReproCfg:          reproCfg,
		BehaviorCosts:     behaviorCosts,
		OptimalLevels:     optimalLevels,
		Longevity:         cfg.Longevity,
		CombatTimeout:     cfg.CombatTimeout,
		CourtTimeout:      cfg.CourtTimeout,
		WriteBuffer:       wb,
		permutation:       permutation,
		agentRef:          systems.NewAgentRef(numNut, numBeh),
		agentAttrArr:      agentAttrArr,
		resourceAttrArr:   resourceAttrArr,
		agentRadiiArr:     agentRadiiArr,
		resourceRadiiArr:  resourceRadiiArr,
		agentDyn:          agentDyn,
		resourceDyn:       resourceDyn,
		substrateField:    substrateField,
		dynamicSubstrates: dynamicSubstrates,
	}

	initAgentReserves(w, registry, eval, envBuilder)
	return e, nil
}

// initialReserveKeyFmt is the registry key of a nutrient's initial-reserve
// formula (metabolism.initial_formula). It is not part of EvalRefValues because
// it is only evaluated once per agent, at load time.
const initialReserveKeyFmt = "metabolism.%d.initial"

// defaultInitialReserve is used when a nutrient has no metabolism row or its
// formula fails to evaluate (same default as the schema).
const defaultInitialReserve = 50

// initAgentReserves sets the reserves of every initial agent from the
// metabolism initial_formula of each nutrient (Cold Path, once per agent).
//
// Legacy (EditorEntornos.InsertaAgente): per inserted agent and per nutrient,
// Reservas.X := Mediador.ValorEntero['InicialX'], i.e. the formula (one per
// nutrient, with no per-prototype/stage variant) is evaluated with the agent's
// variables, may use randomness, and the result is rounded (Calculate.GetInt).
// Nutrients are evaluated in order, so a formula sees the reserves already set
// for earlier nutrients (the rest start at 0). The legacy does not clamp the
// value to the reserve maximum, and neither do we.
func initAgentReserves(w *world.World, reg *formulas.Registry, eval *formulas.Evaluator, envBuilder *formulas.EnvBuilder) {
	numNut := w.Config.NumNutrients
	a := w.Agents
	envBuilder.SetWorldVars(w)
	for i := 0; i < a.Count; i++ {
		for n := 0; n < numNut; n++ {
			a.Reserves[i*numNut+n] = 0
		}
		for n := 0; n < numNut; n++ {
			// Variables are rebuilt per nutrient so the formula sees the
			// reserves set so far.
			envBuilder.SetAgentVars(w, i)
			a.Reserves[i*numNut+n] = evalInitialReserve(reg, eval, n)
		}
	}
}

// evalInitialReserve evaluates one nutrient's initial-reserve formula and
// rounds it to the nearest integer (halves away from zero, like the legacy
// FormatFloat('0')).
func evalInitialReserve(reg *formulas.Registry, eval *formulas.Evaluator, nutrient int) int32 {
	p := reg.Get(fmt.Sprintf(initialReserveKeyFmt, nutrient))
	if p == nil {
		return defaultInitialReserve
	}
	v, err := eval.RunProgramFloat(p)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return defaultInitialReserve
	}
	return int32(math.Round(v))
}

// Tick executes one simulation cycle.
//
// Phase order and differences with the legacy TProyecto.Itera (Proyectos.pas).
// Legacy: a first pass walks the agents with a "carousel" (random starting
// agent and random direction) doing IncrementaEdad, ProveeValoresReferencia and
// perception (or combat/courtship dynamics). A second pass, in list order, does
// Decide + EstableceInteracciones per agent. A third pass, in list order, does
// Actua, CobraNutrimentos, Actualiza, stage evaluation and Oviposita per agent
// within the same iteration. Deaths are removed and copulations run after that
// pass, then eggs are processed.
//
// Engine: the carousel is replaced by a full random permutation of the agents
// (shuffleAgents), reused by perception, decision, interaction, action and
// oviposition. Decide and EstablishInteraction run fused in one pass per agent,
// as in the legacy, so agents later in the permutation are still undecided and
// can be chosen as combat/courtship targets. The other phases are separate full
// passes over all agents: perception, decide+interact, action, oviposition, then costs, physiology,
// gametogenesis, sperm consumption, combat/courtship resolution, ontogeny,
// removal of dead agents, regeneration. Costs, ageing and physiology run in
// index order after every agent has acted, not interleaved per agent.
//
// Why this is statistically acceptable (fidelity criterion: same parameters,
// statistically similar results, no determinism required):
//   - Perception only reads state that decision, interaction and action change
//     later, so a random order of perception is equivalent to the carousel.
//   - A uniform permutation removes the systematic bias of list order and is a
//     superset of the carousel orders (any start and direction).
//   - Separating perception from the rest means every agent perceives the same
//     snapshot of the world, which is what the legacy perception pass already
//     provides; the only legacy effect lost is that an agent acting early in
//     the list can alter what a later agent in the same tick sees at the
//     action step, an order effect that is random and averages out.
//   - Decide and interaction are NOT separated: the legacy fuses them and the
//     "target still undecided" rule depends on it (see step 4-5).
//   - Ageing happens after acting instead of before perceiving, which shifts
//     every agent by the same single phase and does not change rates.
//
// Do not change the order of phases without updating docs/ARCHITECTURE.md.
func (e *Engine) Tick() {
	w := e.World
	a := w.Agents
	w.Tick++

	// 1. Build perception context for this tick.
	ctx := &systems.PerceptionContext{
		World:             w,
		AgentGrid:         e.AgentGrid,
		ResourceGrid:      e.ResourceGrid,
		Formulas:          e.Registry,
		Eval:              e.Eval,
		EnvBuilder:        e.EnvBuilder,
		ResourceRadii:     e.resourceRadii(),
		ResourceAttr:      e.resourceAttr(),
		AgentRadii:        e.agentRadii(),
		AgentAttr:         e.agentAttrArr,
		AgentDynamic:      e.agentDyn,
		ResourceDynamic:   e.resourceDyn,
		SubstrateField:    e.substrateField,
		DynamicSubstrates: e.dynamicSubstrates,
	}

	// 2. Generate random permutation for agent processing order.
	perm := e.shuffleAgents(a.Count)

	// 2b. Reference values: evaluated once per agent for the whole tick.
	// Agent indices are stable until RemoveDeadAgents (step 13).
	e.refreshRefs()

	// 3. Perceive (in shuffled order).
	for _, idx := range perm {
		if a.Situation[idx] == world.SituationCombat || a.Situation[idx] == world.SituationCourtship {
			// Combat/courtship agents skip perception, but their memory must
			// keep aging (legacy ActualizaMemoria runs for every agent).
			systems.AgeMemory(w, idx)
			continue
		}
		ref := &e.tickRefs[idx]
		ctx.Ref = ref
		a.Speed[idx] = ref.Speed
		systems.Perceive(ctx, idx)
	}

	// 4-5. Decide and establish interactions, fused in ONE pass per agent
	// (legacy: Decide + EstableceInteracciones inside the same loop). The fusion
	// is required: findContiguousAgent only accepts targets that are still
	// StateUndecided, so with separate passes every agent is already decided and
	// no combat or courtship could ever start. A target later in the permutation
	// is still undecided and can be drawn into the interaction (it then decides
	// as a combatant/suitor in its own turn); one already processed is discarded
	// and the initiator rests, as in the legacy. Combat/courtship read the
	// prototype strategy matrices via the decision context.
	dctx := &systems.DecisionContext{
		Registry:   e.Registry,
		Eval:       e.Eval,
		EnvBuilder: e.EnvBuilder,
	}
	for _, idx := range perm {
		systems.Decide(w, idx, dctx)
		systems.EstablishInteraction(w, idx, e.AgentGrid, e.ResourceGrid)
	}

	// 6. Act (all agents). Feeding needs per-agent reference values (feeding
	// gains + reserve caps), so evaluate them just before acting.
	for _, idx := range perm {
		systems.Act(w, idx, &e.tickRefs[idx])
	}

	for _, idx := range perm {
		systems.CountDecisions(w, idx)
	}
	// 6b. Oviposition: females that decided to oviposit deposit their retained
	// fertilized eggs into the world (mirrors the legacy Oviposita call in the
	// action phase). Runs right after Act so egg-laying costs are charged in
	// the same nutrient phase below.
	for _, idx := range perm {
		if systems.IsOvipositDecision(w, idx) {
			ref := &e.tickRefs[idx]
			e.ReproCfg.MaxGametes = ref.MaxGametes
			e.ReproCfg.GameteCosts = ref.GameteCosts
			systems.Oviposit(w, idx, e.ReproCfg, e.GeneticsCfg)
		}
	}

	// 7. Charge nutrient costs (using per-agent evaluated costs).
	for i := 0; i < a.Count; i++ {
		systems.ChargeNutrients(w, i, e.tickRefs[i].BehaviorCosts)
	}

	// 8. Physiological update (age, starvation, old age with dynamic longevity).
	for i := 0; i < a.Count; i++ {
		ref := &e.tickRefs[i]
		systems.UpdateAgent(w, i, ref.Longevity, ref.MinReserves, ref.OptimalReserves)
	}

	// 9. Reproduction: gametogenesis for adults at optimal reserves.
	for i := 0; i < a.Count; i++ {
		if a.StageID[i] == -1 {
			ref := &e.tickRefs[i]
			if systems.IsOptimalForReproduction(a, i, w.Config.NumNutrients, ref.OptimalReserves) {
				e.ReproCfg.MaxGametes = ref.MaxGametes
				e.ReproCfg.GameteCosts = ref.GameteCosts
				systems.Gametogenesis(w, i, e.ReproCfg)
			}
		}
	}

	// 10. Sperm consumption for females.
	for i := 0; i < a.Count; i++ {
		if a.Sex[i] == world.SexFemale && a.StageID[i] == -1 {
			systems.SpermConsumption(w, i, e.ReproCfg, &e.tickRefs[i])
		}
	}

	// 11. Resolve combat/courtship dynamics.
	systems.ResolveCombatDynamics(w, e.CombatTimeout)
	systems.ResolveCourtshipDynamics(
		w, e.CourtTimeout, e.ReproCfg, e.GeneticsCfg,
		e.Registry, e.Eval, e.EnvBuilder, e.agentRef)

	// 12. Ontogeny: egg viability (survive/die per carrier), then eclosion and
	// stage transitions. Viability runs first so non-viable eggs die before
	// they can eclose (mirrors the legacy egg decision preceding EvaluaHuevo).
	systems.EvaluateEggViability(w, e.Registry, e.Eval, e.EnvBuilder)
	systems.AgeEggs(w)
	systems.EvaluateEggs(w, e.OntogenyCfg, e.GeneticsCfg)
	for i := 0; i < a.Count; i++ {
		if a.StageID[i] >= 0 {
			systems.EvaluateStageTransition(w, i, e.OntogenyCfg)
		}
	}

	// 13. Remove dead agents and rebuild spatial grid.
	removed := systems.RemoveDeadAgents(w)
	if removed > 0 {
		e.AgentGrid.Rebuild(a.Count, a.PosX, a.PosY)
	} else {
		// Update grid positions for agents that moved.
		for i := 0; i < a.Count; i++ {
			e.AgentGrid.Move(int32(i), a.PosX[i], a.PosY[i])
		}
	}

	// 14. Regenerate resources.
	systems.RegenerateResources(w)

	// 15. Reset agent states for next tick.
	systems.ResetAgentStates(w)

	// 16. Record results.
	e.recordTick()

	// 17. Callback.
	if e.OnTick != nil {
		e.OnTick(w.Tick)
	}
}

// refreshRefs evaluates the reference values of every live agent into
// tickRefs, once per tick.
func (e *Engine) refreshRefs() {
	w := e.World
	n := w.Agents.Count
	cfg := w.Config
	for len(e.tickRefs) < n {
		e.tickRefs = append(e.tickRefs, *systems.NewAgentRef(cfg.NumNutrients, cfg.NumBehaviors))
	}
	for i := 0; i < n; i++ {
		systems.EvalRefValues(w, i, e.Registry, e.Eval, e.EnvBuilder, &e.tickRefs[i])
	}
}

// Run executes the simulation loop until the context is cancelled or all agents die.
func (e *Engine) Run(ctx context.Context) error {
	for {
		select {
		case <-ctx.Done():
			return e.finish("aborted")
		default:
		}

		if e.World.Agents.Count == 0 {
			return e.finish("finished")
		}

		e.Tick()
	}
}

// RunTicks executes exactly n ticks.
func (e *Engine) RunTicks(n int) {
	for i := 0; i < n; i++ {
		if e.World.Agents.Count == 0 {
			break
		}
		e.Tick()
	}
}

// Finish flushes remaining data and marks the run as complete.
func (e *Engine) finish(status string) error {
	if e.WriteBuffer != nil {
		e.WriteBuffer.Flush()
	}
	if e.DB != nil {
		runRepo := storage.NewSimRunRepo(e.DB)
		runRepo.Finish(e.RunID, int(e.World.Tick), status)
	}
	return nil
}

// Finish is the public version for external callers.
func (e *Engine) Finish(status string) error {
	return e.finish(status)
}

// --- Internal helpers ---

func (e *Engine) resourceRadii() []float64 {
	// Precomputed from attractiveness_sources.radius_formula (default cellSize).
	return e.resourceRadiiArr
}

func (e *Engine) resourceAttr() []int32 {
	// Precomputed from the attractiveness_sources table (default 0 = no
	// attraction). See buildResourceAttractiveness.
	return e.resourceAttrArr
}

func (e *Engine) agentRadii() []float64 {
	// Precomputed from attractiveness_agents.radius_formula (default cellSize).
	return e.agentRadiiArr
}

// shuffleAgents generates a Fisher-Yates permutation of indices [0, count).
func (e *Engine) shuffleAgents(count int) []int {
	if count > len(e.permutation) {
		e.permutation = make([]int, count)
	}
	perm := e.permutation[:count]
	for i := range perm {
		perm[i] = i
	}
	e.World.Rng.Shuffle(count, func(i, j int) {
		perm[i], perm[j] = perm[j], perm[i]
	})
	return perm
}

// recordTick writes population counts to the write buffer.
func (e *Engine) recordTick() {
	if e.WriteBuffer == nil {
		return
	}

	w := e.World
	a := w.Agents
	tick := int(w.Tick)

	// Count agents per stage/prototype.
	counts := make([]storage.TickCount, 0, w.Config.NumPrototypes+1)

	// Count by stage.
	for s := 0; s < w.Config.NumStages; s++ {
		c := 0
		for i := 0; i < a.Count; i++ {
			if a.StageID[i] == int32(s) {
				c++
			}
		}
		if c > 0 {
			stageID := int64(s + 1)
			counts = append(counts, storage.TickCount{Tick: tick, StageID: &stageID, Count: c})
		}
	}

	// Count by prototype (adults). PrototypeID is the DB id - 1; iterate the
	// real prototype IDs instead of assuming they are contiguous.
	protoIDs := append(append([]int32{}, w.Config.ProtoIDsM...), w.Config.ProtoIDsF...)
	if len(protoIDs) == 0 { // config not loaded from a database
		for p := 0; p < w.Config.NumPrototypesM+w.Config.NumPrototypesF; p++ {
			protoIDs = append(protoIDs, int32(p))
		}
	}
	for _, pid := range protoIDs {
		c := 0
		for i := 0; i < a.Count; i++ {
			if a.StageID[i] == -1 && a.PrototypeID[i] == pid {
				c++
			}
		}
		if c > 0 {
			protoID := int64(pid) + 1
			counts = append(counts, storage.TickCount{Tick: tick, PrototypeID: &protoID, Count: c})
		}
	}
	// Total egg count.
	if w.Eggs.Count > 0 {
		counts = append(counts, storage.TickCount{Tick: tick, Count: w.Eggs.Count})
	}

	if len(counts) > 0 {
		e.WriteBuffer.AddTickCounts(tick, counts)
	}
}

// buildDefaultStages creates minimal stage configs.
func buildDefaultStages(numStages, numNutrients int) []systems.StageConfig {
	stages := make([]systems.StageConfig, numStages)
	for i := range stages {
		reqs := make([]int32, numNutrients)
		costs := make([]int32, numNutrients)
		for n := range reqs {
			reqs[n] = 10
			costs[n] = 2
		}
		stages[i] = systems.StageConfig{
			CyclesRequired:  int32((i + 1) * 50),
			NutrientReqs:    reqs,
			NutrientCosts:   costs,
			LogicCyclesReqs: true,
			LogicReqsConds:  false,
			LinkedPrototype: -1,
		}
	}
	return stages
}

// buildPriorityList creates a simple priority list [0, 1, 2, ...].
func buildPriorityList(n int) []int {
	list := make([]int, n)
	for i := range list {
		list[i] = i
	}
	return list
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

// splitCSV splits a comma-separated string into trimmed parts.
// Returns nil for empty input.
func splitCSV(s string) []string {
	if s == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		trimmed := strings.TrimSpace(p)
		if trimmed != "" {
			result = append(result, trimmed)
		}
	}
	return result
}

// turnSlotToEngine maps the editor's turnIndex (0..7, ordered by turn angle)
// to the engine's relative-direction tendency slot (DirNW=0..DirSE=7).
//
// Editor turnIndex:  0=Reverse(180), 1=BackL(135), 2=HardL(90), 3=SlightL(45),
//
//	4=Straight(0),  5=SlightR(45), 6=HardR(90), 7=BackR(135)
//
// Engine slots:      DirNW=0(-45), DirN=1(0), DirNE=2(+45), DirW=3(-90),
//
//	DirE=4(+90),  DirSW=5(-135), DirS=6(180), DirSE=7(+135)
var turnSlotToEngine = [8]int{
	6, // 0 Reverse   -> DirS
	5, // 1 Back-left -> DirSW
	3, // 2 Hard-left -> DirW
	0, // 3 Slight-left -> DirNW
	1, // 4 Straight  -> DirN
	2, // 5 Slight-right -> DirNE
	4, // 6 Hard-right -> DirE
	7, // 7 Back-right -> DirSE
}

// compileTendencies loads movement tendency formulas from the DB and compiles
// them under keys "tendency.<perceiverIdx>.<engineSlot>" so the perception
// system can evaluate base tendencies per agent.
//
// The perceiver index is the unified prototype listing used by the perception
// system: stages [0..NumStages), then males, then females.
func compileTendencies(db *storage.DB, registry *formulas.Registry, cfg world.Config) error {
	// --- Stage tendencies ---
	// Stage perceiverIdx = stageID - 1 (1-based DB id to 0-based index).
	stageRows, err := db.Conn.Query(
		"SELECT stage_id, turn_index, formula FROM stage_tendencies")
	if err == nil {
		defer stageRows.Close()
		for stageRows.Next() {
			var stageID int64
			var turnIndex int
			var formula string
			if err := stageRows.Scan(&stageID, &turnIndex, &formula); err != nil {
				continue
			}
			if turnIndex < 0 || turnIndex > 7 {
				continue
			}
			perceiverIdx := int(stageID - 1)
			slot := turnSlotToEngine[turnIndex]
			registry.Compile(
				fmt.Sprintf("tendency.%d.%d", perceiverIdx, slot), formula)
		}
		err = stageRows.Err()
	}
	if err != nil {
		return fmt.Errorf("stage_tendencies: %w", err)
	}

	// --- Prototype tendencies ---
	// prototype_id -> perceiverIdx, matching the loader's ordering: males
	// first (by sort_order), then females (by sort_order), offset by NumStages.
	protoPerceiver, err := buildProtoPerceiverMap(db, cfg)
	if err != nil {
		return err
	}

	protoRows, err := db.Conn.Query(
		"SELECT prototype_id, turn_index, formula FROM prototype_tendencies")
	if err == nil {
		defer protoRows.Close()
		for protoRows.Next() {
			var protoID int64
			var turnIndex int
			var formula string
			if err := protoRows.Scan(&protoID, &turnIndex, &formula); err != nil {
				continue
			}
			if turnIndex < 0 || turnIndex > 7 {
				continue
			}
			perceiverIdx, ok := protoPerceiver[protoID]
			if !ok {
				continue
			}
			slot := turnSlotToEngine[turnIndex]
			registry.Compile(
				fmt.Sprintf("tendency.%d.%d", perceiverIdx, slot), formula)
		}
		err = protoRows.Err()
	}
	if err != nil {
		return fmt.Errorf("prototype_tendencies: %w", err)
	}
	return nil
}

// buildProtoPerceiverMap returns a map from prototype DB id to the unified
// perceiver index used by the perception system (stages [0..NumStages),
// then males by sort_order, then females by sort_order).
func buildProtoPerceiverMap(db *storage.DB, cfg world.Config) (map[int64]int, error) {
	protoPerceiver := make(map[int64]int)
	assign := func(sex string, base int) error {
		rows, err := db.Conn.Query(
			"SELECT id FROM prototypes WHERE sex = ? ORDER BY sort_order", sex)
		if err != nil {
			return err
		}
		defer rows.Close()
		i := 0
		for rows.Next() {
			var id int64
			if err := rows.Scan(&id); err != nil {
				continue
			}
			protoPerceiver[id] = base + i
			i++
		}
		return rows.Err()
	}
	if err := assign("M", cfg.NumStages); err != nil {
		return nil, fmt.Errorf("prototypes: %w", err)
	}
	if err := assign("F", cfg.NumStages+cfg.NumPrototypesM); err != nil {
		return nil, fmt.Errorf("prototypes: %w", err)
	}
	return protoPerceiver, nil
}

// resolvePerceiverIdx maps a (stageID, prototypeID) pair from an attractiveness
// row to the unified perceiver index. Stage takes precedence (immature agents);
// otherwise the prototype map is used. Returns -1 if it cannot be resolved.
func resolvePerceiverIdx(stageID, protoID *int64, protoMap map[int64]int) int {
	if stageID != nil {
		return int(*stageID - 1) // 1-based DB id -> 0-based stage index.
	}
	if protoID != nil {
		if idx, ok := protoMap[*protoID]; ok {
			return idx
		}
	}
	return -1
}

// evalConstFormula compiles and evaluates a formula with no agent context,
// returning defaultVal on any error. Intended for build-time scalar config
// like attractiveness weights (typically constants).
func evalConstFormula(eval *formulas.Evaluator, formula string, defaultVal int32) int32 {
	reg := formulas.NewRegistry()
	if g := eval.Rand(); g != nil {
		reg.SetRand(g) // Same stream as the engine, so a seed also fixes build-time draws.
	}
	if err := reg.Compile("_tmp", formula); err != nil {
		return defaultVal
	}
	p := reg.Get("_tmp")
	if p == nil {
		return defaultVal
	}
	v, err := eval.RunProgramInt(p)
	if err != nil {
		return defaultVal
	}
	return int32(v)
}

// evalConstFloatFormula is the float64 variant of evalConstFormula, for
// fractional config values (fertilization fraction, degradation rate, etc.).
func evalConstFloatFormula(eval *formulas.Evaluator, formula string, defaultVal float64) float64 {
	reg := formulas.NewRegistry()
	if g := eval.Rand(); g != nil {
		reg.SetRand(g) // Same stream as the engine, so a seed also fixes build-time draws.
	}
	if err := reg.Compile("_tmp", formula); err != nil {
		return defaultVal
	}
	p := reg.Get("_tmp")
	if p == nil {
		return defaultVal
	}
	v, err := eval.RunProgramFloat(p)
	if err != nil {
		return defaultVal
	}
	return v
}

// buildAgentAttractiveness precomputes the agent-to-agent attractiveness and
// perception-radius arrays from the attractiveness_agents table.
// Layout: [observedIdx * NumPrototypes + perceiverIdx].
// Attraction defaults to 0 (no attraction); radius defaults to defaultRadius.
func buildAgentAttractiveness(
	db *storage.DB, cfg world.Config, registry *formulas.Registry,
	eval *formulas.Evaluator, defaultRadius float64,
) (attr []int32, radii []float64, dyn *systems.DynamicPairs, err error) {
	n := cfg.NumPrototypes * cfg.NumPrototypes
	attr = make([]int32, n) // all zeros (no attraction) by default
	radii = make([]float64, n)
	for i := range radii {
		radii[i] = defaultRadius
	}
	pb := newPairBuilder(registry, eval, cfg, n, defaultRadius, attr, radii, systems.AgentAttractKey, systems.AgentRadiusKey)
	protoMap, err := buildProtoPerceiverMap(db, cfg)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("attractiveness_agents: %w", err)
	}
	all := allPerceiverIndices(cfg)

	rows, err := db.Conn.Query(
		`SELECT observed_stage_id, observed_prototype_id,
		        perceiver_stage_id, perceiver_prototype_id,
		        attractiveness_formula, radius_formula
		 FROM attractiveness_agents
		 ORDER BY (perceiver_stage_id IS NULL AND perceiver_prototype_id IS NULL) DESC,
		          (observed_stage_id IS NULL AND observed_prototype_id IS NULL) DESC, id`)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("attractiveness_agents: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var obsStage, obsProto, perStage, perProto *int64
		var formula, radiusFormula string
		if err := rows.Scan(&obsStage, &obsProto, &perStage, &perProto, &formula, &radiusFormula); err != nil {
			continue
		}
		// NULL observed/perceiver = "Any", expanded to every concrete index.
		// Rows arrive "Any" first (ORDER BY above), so a specific row replaces
		// the pair entirely through pb.set (legacy keeps one cell per pair).
		for _, observedIdx := range resolveIdxOrAll(obsStage, obsProto, protoMap, all) {
			for _, perceiverIdx := range resolveIdxOrAll(perStage, perProto, protoMap, all) {
				key := observedIdx*cfg.NumPrototypes + perceiverIdx
				if key < 0 || key >= n {
					continue
				}
				pb.set(key, observedIdx, perceiverIdx, formula, radiusFormula)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, fmt.Errorf("attractiveness_agents: %w", err)
	}
	return attr, radii, pb.finish(), nil
}

// buildResourceAttractiveness precomputes the resource attractiveness and
// perception-radius arrays from the attractiveness_sources table.
// Layout: [resourceType * NumPrototypes + perceiverIdx].
// Attraction defaults to 0 (no attraction); radius defaults to defaultRadius.
func buildResourceAttractiveness(
	db *storage.DB, cfg world.Config, registry *formulas.Registry,
	eval *formulas.Evaluator, defaultRadius float64,
) (attr []int32, radii []float64, dyn *systems.DynamicPairs, err error) {
	// One extra row after the nutrient types holds the oviposition sites
	// (legacy dynamic element 5), see systems.ResourceRow.
	n := (cfg.NumResourceTypes + 1) * cfg.NumPrototypes
	attr = make([]int32, n) // all zeros (no attraction) by default
	radii = make([]float64, n)
	for i := range radii {
		radii[i] = defaultRadius
	}
	pb := newPairBuilder(registry, eval, cfg, n, defaultRadius, attr, radii, systems.ResourceAttractKey, systems.ResourceRadiusKey)
	protoMap, err := buildProtoPerceiverMap(db, cfg)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("attractiveness_sources: %w", err)
	}
	all := allPerceiverIndices(cfg)

	rows, err := db.Conn.Query(
		`SELECT nutrient_id, perceiver_stage_id, perceiver_prototype_id,
		        attractiveness_formula, radius_formula
		 FROM attractiveness_sources
		 ORDER BY (perceiver_stage_id IS NULL AND perceiver_prototype_id IS NULL) DESC, id`)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("attractiveness_sources: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var nutrientID int64
		var perStage, perProto *int64
		var formula, radiusFormula string
		if err := rows.Scan(&nutrientID, &perStage, &perProto, &formula, &radiusFormula); err != nil {
			continue
		}
		resourceType, ok := cfg.NutrientIndex(nutrientID)
		if !ok {
			continue
		}
		// NULL perceiver = "Any", expanded to every perceiver; "Any" rows come
		// first so a specific row replaces the pair (see buildAgentAttractiveness).
		for _, perceiverIdx := range resolveIdxOrAll(perStage, perProto, protoMap, all) {
			key := resourceType*cfg.NumPrototypes + perceiverIdx
			if key < 0 || key >= n {
				continue
			}
			pb.set(key, resourceType, perceiverIdx, formula, radiusFormula)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, nil, nil, fmt.Errorf("attractiveness_sources: %w", err)
	}
	if err := loadSiteAttractiveness(db, cfg, protoMap, all, pb, n); err != nil {
		return nil, nil, nil, err
	}
	return attr, radii, pb.finish(), nil
}

// loadSiteAttractiveness fills the oviposition-site row (legacy row 5 of
// MatrizDinamicosA) from attractiveness_oviposition_sites. "Any" rows come
// first so specific rows replace them, as in the other attractiveness tables.
func loadSiteAttractiveness(db *storage.DB, cfg world.Config, protoMap map[int64]int, all []int, pb *pairBuilder, n int) error {
	rows, err := db.Conn.Query(
		`SELECT perceiver_stage_id, perceiver_prototype_id, attractiveness_formula, radius_formula
		 FROM attractiveness_oviposition_sites
		 ORDER BY (perceiver_stage_id IS NULL AND perceiver_prototype_id IS NULL) DESC, id`)
	if err != nil {
		return fmt.Errorf("attractiveness_oviposition_sites: %w", err)
	}
	defer rows.Close()
	siteRow := cfg.NumResourceTypes
	for rows.Next() {
		var perStage, perProto *int64
		var formula, radiusFormula string
		if err := rows.Scan(&perStage, &perProto, &formula, &radiusFormula); err != nil {
			continue
		}
		for _, perceiverIdx := range resolveIdxOrAll(perStage, perProto, protoMap, all) {
			key := siteRow*cfg.NumPrototypes + perceiverIdx
			if key < 0 || key >= n {
				continue
			}
			pb.set(key, siteRow, perceiverIdx, formula, radiusFormula)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("attractiveness_oviposition_sites: %w", err)
	}
	return nil
}

// pairBuilder fills the attractiveness/radius arrays of agents or resources
// (enfoque B). A pair whose formulas are constant is evaluated once into the
// arrays. A pair with a dynamic formula (variables or Random*) is compiled into
// the registry under its own key and evaluated per perceiver/observed pair in
// the hot path; the array keeps the default radius as its fallback.
type pairBuilder struct {
	registry   *formulas.Registry
	eval       *formulas.Evaluator
	cfg        world.Config
	defRadius  float64
	attr       []int32
	radii      []float64
	attrKeyFn  func(observed, perceiver int) string
	radKeyFn   func(observed, perceiver int) string
	attrKeys   []string
	radiusKeys []string
	anyDynamic bool
}

func newPairBuilder(
	registry *formulas.Registry, eval *formulas.Evaluator, cfg world.Config, n int,
	defRadius float64, attr []int32, radii []float64,
	attrKeyFn, radKeyFn func(observed, perceiver int) string,
) *pairBuilder {
	return &pairBuilder{
		registry: registry, eval: eval, cfg: cfg, defRadius: defRadius,
		attr: attr, radii: radii, attrKeyFn: attrKeyFn, radKeyFn: radKeyFn,
		attrKeys: make([]string, n), radiusKeys: make([]string, n),
	}
}

// set classifies and stores one (observed, perceiver) row at array position key.
// A later row for the same pair replaces the earlier one entirely, including
// its constant/dynamic flag.
func (pb *pairBuilder) set(key, observed, perceiver int, formula, radiusFormula string) {
	pb.attrKeys[key], pb.radiusKeys[key] = "", ""
	if pb.registry.IsConstantFormula(formula) {
		pb.attr[key] = evalConstFormula(pb.eval, formula, 0)
	} else if err := pb.registry.Compile(pb.attrKeyFn(observed, perceiver), formula); err == nil {
		pb.attr[key] = 0
		pb.attrKeys[key] = pb.attrKeyFn(observed, perceiver)
		pb.anyDynamic = true
	} else {
		pb.attr[key] = 0 // Uncompilable: same fallback as evalConstFormula.
	}
	if pb.registry.IsConstantFormula(radiusFormula) {
		pb.radii[key] = pb.cfg.ClampPerceptionRadius(float64(evalConstFormula(pb.eval, radiusFormula, int32(pb.defRadius))))
	} else if err := pb.registry.Compile(pb.radKeyFn(observed, perceiver), radiusFormula); err == nil {
		pb.radii[key] = pb.defRadius // Fallback if the formula errors at run time.
		pb.radiusKeys[key] = pb.radKeyFn(observed, perceiver)
		pb.anyDynamic = true
	} else {
		pb.radii[key] = pb.defRadius
	}
}

// finish returns nil when every pair is constant (the common case, which then
// keeps the original single global query radius). Otherwise it also computes,
// per perceiver, a safe upper bound of the spatial query radius: the largest
// constant radius, or the grid diagonal when any of its pairs has a dynamic
// radius (a formula cannot be bounded at load time), in both cases limited by
// the project's max_perception_radius. The exact per-pair radius (also clipped
// to that cap) is still applied in the hot path.
func (pb *pairBuilder) finish() *systems.DynamicPairs {
	if !pb.anyDynamic {
		return nil
	}
	np := pb.cfg.NumPrototypes
	diag := math.Hypot(float64(pb.cfg.GridWidth), float64(pb.cfg.GridHeight))
	bound := make([]float64, np)
	for key, r := range pb.radii {
		p := key % np
		if pb.radiusKeys[key] != "" {
			r = diag
		}
		// Project cap (max_perception_radius): the formula's radius is clipped
		// to it in the hot path, so the query never needs more.
		r = pb.cfg.ClampPerceptionRadius(r)
		if r > bound[p] {
			bound[p] = r
		}
	}
	return &systems.DynamicPairs{AttrKeys: pb.attrKeys, RadiusKeys: pb.radiusKeys, PerceiverBound: bound}
}

// substrateAttrRow is one classified attractiveness_substrates row: the
// resolved (substrate, perceiver) pair with its constant attractiveness value
// and radius. Only rows whose attractiveness AND radius formulas are constant
// (enfoque B constant case) are collected here.
type substrateAttrRow struct {
	substrateIdx int
	perceiverIdx int
	attr         int32
	radius       float64
	// interVec is the per-behavior constant interaction contribution of this
	// substrate (legacy Influencias[substrate-1, l]) when all its interaction
	// formulas are constant; nil otherwise. When nil, the substrate's
	// interaction is dynamic and handled by the per-agent branch even though its
	// tendency is precomputed here.
	interVec []int32
}

// substrateInterInfo is the precomputed per-behavior interaction vector for one
// (substrate, perceiver) pair plus whether every one of its behavior formulas
// is constant.
type substrateInterInfo struct {
	vec      []int32
	allConst bool
	// dynBeh marks, per behavior, that the surviving (last-applied) formula is
	// dynamic. Tracked per behavior so a specific row overriding an "Any" row
	// replaces its constant/dynamic flag too; allConst is derived from it.
	dynBeh []bool
}

// substrateAttractivenessQuery orders "Any" perceiver rows first (same rule as
// substrateInteractionQuery) so specific rows replace them; id makes it total.
const substrateAttractivenessQuery = `SELECT substrate_id, perceiver_stage_id, perceiver_prototype_id,
		        attractiveness_formula, radius_formula
		 FROM attractiveness_substrates
		 ORDER BY (perceiver_stage_id IS NULL AND perceiver_prototype_id IS NULL) DESC, id`

// substrateInteractionQuery is the single query used by both the Cold Path
// compiler (compileInteractionSubstrates) and the constant builder
// (buildConstantSubstrateInteraction). "Any" perceiver rows come first so
// specific rows override them; rowid makes the order total and deterministic.
const substrateInteractionQuery = `SELECT substrate_id, perceiver_stage_id, perceiver_prototype_id,
		        behavior_index, formula
		 FROM interaction_substrates
		 ORDER BY (perceiver_stage_id IS NULL AND perceiver_prototype_id IS NULL) DESC, rowid`

// buildSubstrateAttractiveness precomputes the CONSTANT-case substrate
// perception field (enfoque B). For every (substrate, perceiver) pair whose
// attractiveness/radius formulas do not depend on agent/world state and are not
// stochastic, it sweeps the substrate map ONCE and records, per (perceiver,
// cell), the heading-independent attractiveness→tendency contribution and the
// set of substrates in range. The hot path then reads this back in O(8) instead
// of re-sweeping O(radius²) per agent per tick.
//
// Rows with dynamic formulas are ignored here; they will be handled by a later
// per-agent hot-path branch. Returns nil when no constant row is configured, so
// perceiveSubstrate falls back to its current-cell behavior.
func buildSubstrateAttractiveness(
	db *storage.DB, w *world.World, registry *formulas.Registry,
	eval *formulas.Evaluator, defaultRadius float64,
) (*systems.SubstrateField, systems.DynamicSubstrateSpec, error) {
	cfg := w.Config
	rows, spec, err := loadSubstrateAttr(db, cfg, registry, eval, defaultRadius)
	if err != nil {
		return nil, nil, err
	}
	if len(rows) == 0 {
		return nil, spec, nil
	}

	// Perceivers with identical effective rows share one storage slot, and
	// perceivers with no rows get none (see SubstrateField memory notes).
	slotOf, numSlots, reps := groupSubstrateRows(rows, cfg.NumPrototypes)
	if numSlots == 0 {
		return nil, spec, nil
	}
	field := systems.NewSharedSubstrateField(
		slotOf, numSlots, cfg.NumBehaviors, cfg.GridWidth, cfg.GridHeight, cfg.NumSubstrates)

	// For each constant (substrate, perceiver) row, sweep every cell of the map
	// that holds that substrate and radiate its attractiveness into the cells
	// within radius, exactly as the legacy per-agent sweep would have, but from
	// the substrate's point of view (equivalent, and computed once).
	for _, row := range rows {
		// Write each slot once, through its representative perceiver.
		if !reps[row.perceiverIdx] {
			continue
		}
		radius := row.radius
		// A row must have a non-negative radius to perceive anything (radius 0
		// perceives the agent's own cell, as in the legacy Dist <= Rad), and
		// must contribute EITHER attractiveness (tendency) OR a constant
		// interaction vector; otherwise it adds nothing and the sweep is pure
		// cost.
		if radius < 0 || (row.attr == 0 && row.interVec == nil) {
			continue
		}
		r := int(math.Ceil(radius))
		for cy := 0; cy < cfg.GridHeight; cy++ {
			for cx := 0; cx < cfg.GridWidth; cx++ {
				if int(w.Substrates.Get(cx, cy)) != row.substrateIdx {
					continue
				}
				accumulateSubstrateCell(field, row, cx, cy, r, radius)
			}
		}
	}
	return field, spec, nil
}

// effectiveSubstrateRow reports whether a row adds anything to the field (the
// same condition buildSubstrateAttractiveness uses to skip a row).
func effectiveSubstrateRow(row substrateAttrRow) bool {
	return row.radius >= 0 && (row.attr != 0 || row.interVec != nil)
}

// groupSubstrateRows assigns storage slots to perceivers. Two perceivers get
// the same slot when their effective rows (substrate, attractiveness, radius
// and interaction vector) are identical, so the field stores that result once.
// A perceiver with no effective rows gets slot -1. reps marks, per perceiver,
// whether it is the representative that must write its slot.
func groupSubstrateRows(rows []substrateAttrRow, numPerceivers int) (slotOf []int, numSlots int, reps []bool) {
	perPerceiver := make([][]substrateAttrRow, numPerceivers)
	for _, r := range rows {
		if r.perceiverIdx < 0 || r.perceiverIdx >= numPerceivers || !effectiveSubstrateRow(r) {
			continue
		}
		perPerceiver[r.perceiverIdx] = append(perPerceiver[r.perceiverIdx], r)
	}
	slotOf = make([]int, numPerceivers)
	reps = make([]bool, numPerceivers)
	bySig := make(map[string]int)
	for p, rs := range perPerceiver {
		if len(rs) == 0 {
			slotOf[p] = -1
			continue
		}
		sort.SliceStable(rs, func(i, j int) bool { return rs[i].substrateIdx < rs[j].substrateIdx })
		var sb strings.Builder
		for _, r := range rs {
			fmt.Fprintf(&sb, "%d|%d|%g|%v;", r.substrateIdx, r.attr, r.radius, r.interVec)
		}
		sig := sb.String()
		slot, ok := bySig[sig]
		if !ok {
			slot = numSlots
			numSlots++
			bySig[sig] = slot
			reps[p] = true
		}
		slotOf[p] = slot
	}
	return slotOf, numSlots, reps
}

// accumulateSubstrateCell radiates the attractiveness of the substrate cell at
// (cx, cy) into every agent-standpoint cell within radius, for one perceiver.
// The tendency points from the standpoint cell TOWARD the substrate cell, with
// weight attr/dist (legacy Atractividad/Dist), stored in absolute angle buckets.
func accumulateSubstrateCell(
	field *systems.SubstrateField, row substrateAttrRow, cx, cy, r int, radius float64,
) {
	for sy := cy - r; sy <= cy+r; sy++ {
		for sx := cx - r; sx <= cx+r; sx++ {
			dist := systems.SubstrateEuclid(sx, sy, cx, cy)
			if dist > radius {
				continue
			}
			// From the agent standpoint (sx,sy), this substrate is perceived.
			field.MarkPerceivedSubstrate(row.perceiverIdx, sx, sy, row.substrateIdx)

			// Interaction: one PromediaProbaDecision contribution per perceived
			// substrate cell (legacy adds it for every cell in radius, including
			// the agent's own cell at dist 0), but only when this substrate's
			// interaction is fully constant. AddInteraction skips the zero
			// weights, as the legacy TPromediador does.
			if row.interVec != nil {
				field.AddInteraction(row.perceiverIdx, sx, sy, row.interVec)
			}

			if dist == 0 || row.attr == 0 {
				continue // Own cell / no attraction: no directional tendency.
			}
			absAngle := systems.AbsoluteAngleOf(float64(sx), float64(sy), float64(cx), float64(cy))
			if absAngle < 0 {
				continue
			}
			w := row.attr / int32(math.Max(1, dist))
			field.AddTendency(row.perceiverIdx, sx, sy, absAngle, w)
		}
	}
}

// loadSubstrateAttr reads attractiveness_substrates and classifies every
// (substrate, perceiver) pair into the enfoque B constant/dynamic split:
//   - Constant tendency/interaction is returned as substrateAttrRow (folded into
//     the SubstrateField by the caller).
//   - Dynamic attractiveness/radius/interaction is recorded in the returned
//     DynamicSubstrateSpec, and the dynamic formulas are compiled into the
//     registry for per-agent evaluation.
//
// A pair may be split: e.g. constant tendency but dynamic interaction produces
// both a row (tendency only, interVec nil) and a spec entry (InterDynamic).
func loadSubstrateAttr(
	db *storage.DB, cfg world.Config, registry *formulas.Registry,
	eval *formulas.Evaluator, defaultRadius float64,
) ([]substrateAttrRow, systems.DynamicSubstrateSpec, error) {
	protoMap, err := buildProtoPerceiverMap(db, cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("attractiveness_substrates: %w", err)
	}
	all := allPerceiverIndices(cfg)
	interMap, err := buildConstantSubstrateInteraction(db, cfg, registry, eval)
	if err != nil {
		return nil, nil, err
	}

	spec := make(systems.DynamicSubstrateSpec, cfg.NumPrototypes)
	for p := range spec {
		spec[p] = make([]*systems.DynamicSubstrate, cfg.NumSubstrates)
	}

	dbRows, err := db.Conn.Query(substrateAttractivenessQuery)
	if err != nil {
		return nil, nil, fmt.Errorf("attractiveness_substrates: %w", err)
	}
	defer dbRows.Close()
	// Legacy has one cell per (substrate, perceiver) and "Inicializar" only
	// pre-fills cells that a later edit overwrites, so a specific row REPLACES
	// the "Any" row (attractiveness, radius and constant/dynamic flag). Rows
	// arrive "Any" first; collect the surviving row per pair before classifying
	// so a replaced row leaves nothing behind in the registry or the spec.
	type attrPair struct{ substrateIdx, perceiverIdx int }
	type attrFormulas struct{ attr, radius string }
	winner := make(map[attrPair]attrFormulas)
	var order []attrPair
	for dbRows.Next() {
		var substrateID int64
		var perStage, perProto *int64
		var formula, radiusFormula string
		if err := dbRows.Scan(&substrateID, &perStage, &perProto, &formula, &radiusFormula); err != nil {
			continue
		}
		substrateIdx, ok := cfg.SubstrateIndex(substrateID)
		if !ok {
			continue
		}
		for _, p := range resolveIdxOrAll(perStage, perProto, protoMap, all) {
			k := attrPair{substrateIdx, p}
			if _, seen := winner[k]; !seen {
				order = append(order, k)
			}
			winner[k] = attrFormulas{formula, radiusFormula}
		}
	}
	if err := dbRows.Err(); err != nil {
		return nil, nil, fmt.Errorf("attractiveness_substrates: %w", err)
	}
	var out []substrateAttrRow
	for _, k := range order {
		substrateIdx, p := k.substrateIdx, k.perceiverIdx
		formula, radiusFormula := winner[k].attr, winner[k].radius
		radiusConst := registry.IsConstantFormula(radiusFormula)
		attrConst := registry.IsConstantFormula(formula)
		var radius float64
		if radiusConst {
			radius = cfg.ClampPerceptionRadius(float64(evalConstFormula(eval, radiusFormula, int32(defaultRadius))))
		}
		var attr int32
		if attrConst {
			attr = evalConstFormula(eval, formula, 0)
		}

		// A pair with no interaction rows is treated as constant-zero
		// interaction (legacy averages in 0 for unconfigured cells), so it
		// stays on the fast constant path instead of forcing a per-agent
		// sweep for nothing.
		interConst := true
		if info, ok := interMap[substrateInterKey{substrateIdx, p}]; ok {
			interConst = info.allConst
		}

		// The radius being dynamic forces the whole pair to the per-agent
		// branch, because we cannot know at load time which cells fall in
		// range. Otherwise fold the constant parts into the field and flag
		// only the dynamic parts.
		fullyConstant := radiusConst && attrConst && interConst

		// constVec returns this pair's constant interaction vector: the
		// configured one when present, else a zero vector (the pair is still
		// registered as perceived; its zero weights are ignored by the
		// TPromediador average and never dilute the other cells).
		constVec := func() []int32 {
			if info, ok := interMap[substrateInterKey{substrateIdx, p}]; ok {
				return info.vec
			}
			return make([]int32, cfg.NumBehaviors)
		}

		if fullyConstant {
			out = append(out, substrateAttrRow{
				substrateIdx: substrateIdx, perceiverIdx: p,
				attr: attr, radius: radius, interVec: constVec(),
			})
			continue
		}

		// Split path: precompute whatever is constant when the radius is
		// constant, and flag the dynamic remainder. When interaction is
		// constant it goes on the field (with count); when dynamic it is
		// left for the per-agent sweep (which supplies the count).
		if radiusConst && (attrConst || interConst) {
			row := substrateAttrRow{substrateIdx: substrateIdx, perceiverIdx: p, radius: radius}
			if attrConst {
				row.attr = attr
			}
			if interConst {
				row.interVec = constVec()
			}
			out = append(out, row)
		}

		// Register dynamic formulas and flag the pair for the per-agent
		// sweep. Radius dynamic → evaluate per-agent; else reuse constant.
		ds := &systems.DynamicSubstrate{
			AttrDynamic:   !attrConst,
			InterDynamic:  !interConst,
			RadiusDynamic: !radiusConst,
			Radius:        radius,
		}
		if !attrConst {
			_ = registry.Compile(systems.SubstrateAttractKey(substrateIdx, p), formula)
		}
		if !radiusConst {
			_ = registry.Compile(systems.SubstrateRadiusKey(substrateIdx, p), radiusFormula)
		}
		spec[p][substrateIdx] = ds
	}
	return out, spec, nil
}

// substrateInterKey keys the constant-interaction map by (substrate, perceiver).
type substrateInterKey struct {
	substrateIdx int
	perceiverIdx int
}

// buildConstantSubstrateInteraction reads interaction_substrates and returns,
// per (substrate, perceiver), the per-behavior interaction vector and whether
// EVERY one of its behavior formulas is constant. Only fully-constant pairs are
// safe to fold into the precomputed field; a pair with any dynamic behavior
// formula is marked allConst=false and left to the per-agent branch.
//
// Mixed substrates do NOT use their own rows: following the legacy
// GetInteraccionSustratos (X>7), a mixed substrate's interaction is the
// fraction-weighted combination of its simple components' formulas. So the
// mixed vector is composed from the simple entries here, and it is constant
// only if every contributing component is constant. This is the single,
// unified criterion shared by the field and the per-agent branch.
//
// NULL perceiver = Any, expanded to all concrete perceiver indices (matching
// compileInteractionSubstrates). A behavior with no row keeps weight 0, which
// still counts as a contribution (legacy averages over all perceived cells).
func buildConstantSubstrateInteraction(
	db *storage.DB, cfg world.Config, registry *formulas.Registry, eval *formulas.Evaluator,
) (map[substrateInterKey]*substrateInterInfo, error) {
	protoMap, err := buildProtoPerceiverMap(db, cfg)
	if err != nil {
		return nil, fmt.Errorf("interaction_substrates: %w", err)
	}
	all := allPerceiverIndices(cfg)
	out := make(map[substrateInterKey]*substrateInterInfo)

	rows, err := db.Conn.Query(substrateInteractionQuery)
	if err != nil {
		return nil, fmt.Errorf("interaction_substrates: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var substrateID int64
		var perStage, perProto *int64
		var behaviorIdx int
		var formula string
		if err := rows.Scan(&substrateID, &perStage, &perProto, &behaviorIdx, &formula); err != nil {
			continue
		}
		substrateIdx, ok := cfg.SubstrateIndex(substrateID)
		if !ok || behaviorIdx < 0 || behaviorIdx >= cfg.NumBehaviors {
			continue
		}
		isConst := registry.IsConstantFormula(formula)
		var val int32
		if isConst {
			val = evalConstFormula(eval, formula, 0)
		}
		for _, p := range resolveIdxOrAll(perStage, perProto, protoMap, all) {
			key := substrateInterKey{substrateIdx, p}
			info := out[key]
			if info == nil {
				info = &substrateInterInfo{
					vec: make([]int32, cfg.NumBehaviors), allConst: true,
					dynBeh: make([]bool, cfg.NumBehaviors),
				}
				out[key] = info
			}
			// A later (more specific) row fully replaces what an earlier "Any"
			// row contributed for this behavior, including its dynamic flag.
			info.vec[behaviorIdx] = val // 0 when dynamic
			info.dynBeh[behaviorIdx] = !isConst
		}
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("interaction_substrates: %w", err)
	}
	for _, info := range out {
		for _, d := range info.dynBeh {
			if d {
				info.allConst = false
				break
			}
		}
	}

	composeMixedSubstrateInteraction(cfg, out)
	return out, nil
}

// composeMixedSubstrateInteraction overrides every mixed substrate's
// interaction entry with the fraction-weighted combination of its simple
// components (legacy GetInteraccionSustratos for X>7). The composed entry is
// constant only if every contributing component's entry is constant; otherwise
// it is marked dynamic so the whole mixed substrate is swept per-agent.
func composeMixedSubstrateInteraction(cfg world.Config, out map[substrateInterKey]*substrateInterInfo) {
	for s := 0; s < cfg.NumSubstrates; s++ {
		if !cfg.IsMixedSubstrate(s) {
			continue
		}
		comps := cfg.SubstrateComposition[s]
		for _, p := range allPerceiverIndices(cfg) {
			combined := make([]int32, cfg.NumBehaviors)
			allConst := true
			acc := make([]float64, cfg.NumBehaviors)
			for _, comp := range comps {
				ci := out[substrateInterKey{comp.SimpleIdx, p}]
				if ci == nil {
					continue // no rows for this component → contributes 0
				}
				if !ci.allConst {
					allConst = false
				}
				for b := 0; b < cfg.NumBehaviors; b++ {
					acc[b] += float64(ci.vec[b]) * comp.Fraction
				}
			}
			for b := 0; b < cfg.NumBehaviors; b++ {
				combined[b] = int32(acc[b] + 0.5) // round, matching hot-path fallback
			}
			out[substrateInterKey{s, p}] = &substrateInterInfo{vec: combined, allConst: allConst}
		}
	}
}

// behaviorNameToIndex maps a canonical behavior name (shared with the editor;
// see world.BuildBehaviorNames) to its behavior-axis index, for a given nutrient
// index (used to resolve the generic "Feed"). Returns -1 if the name is unknown.
// The layout lives in world/behavior_index.go.
func behaviorNameToIndex(name string, nIdx int, cfg world.Config) int {
	return world.BehaviorIndexByName(name, cfg.NumResourceTypes, nIdx)
}

// buildStagesFromDB loads stage configurations from the `stages` and
// `stage_nutrient_requirements` tables, evaluating their formulas. The returned
// slice is ordered by sort_order so its index matches the agent StageID.
// Falls back to buildDefaultStages when the stages table is empty.
func buildStagesFromDB(
	db *storage.DB, cfg world.Config, numNut int,
	eval *formulas.Evaluator, registry *formulas.Registry,
) ([]systems.StageConfig, error) {
	stageRepo := storage.NewStageRepo(db)
	stages, err := stageRepo.List() // Ordered by sort_order.
	if err != nil {
		return nil, fmt.Errorf("stages: %w", err)
	}
	if len(stages) == 0 {
		return buildDefaultStages(cfg.NumStages, numNut), nil
	}

	protoMap, err := buildProtoPerceiverMap(db, cfg)
	if err != nil {
		return nil, err
	}

	// Preload nutrient requirements/costs per stage id.
	// reqByStage[stageID][nutrientIdx] = (requirement, cost).
	type reqCost struct{ req, cost int32 }
	reqByStage := make(map[int64][]reqCost)
	reqRows, rErr := db.Conn.Query(
		`SELECT stage_id, nutrient_id, requirement_formula, cost_formula
		 FROM stage_nutrient_requirements`)
	if rErr == nil {
		defer reqRows.Close()
		for reqRows.Next() {
			var stageID, nutID int64
			var reqF, costF string
			if err := reqRows.Scan(&stageID, &nutID, &reqF, &costF); err != nil {
				continue
			}
			nIdx, ok := cfg.NutrientIndex(nutID)
			if !ok || nIdx >= numNut {
				continue
			}
			if reqByStage[stageID] == nil {
				reqByStage[stageID] = make([]reqCost, numNut)
			}
			reqByStage[stageID][nIdx] = reqCost{
				req:  evalConstFormula(eval, reqF, 0),
				cost: evalConstFormula(eval, costF, 0),
			}
		}
		rErr = reqRows.Err()
	}
	if rErr != nil {
		return nil, fmt.Errorf("stage_nutrient_requirements: %w", rErr)
	}

	result := make([]systems.StageConfig, len(stages))
	for i, s := range stages {
		reqs := make([]int32, numNut)
		costs := make([]int32, numNut)
		if rc := reqByStage[s.ID]; rc != nil {
			for n := 0; n < numNut; n++ {
				reqs[n] = rc[n].req
				costs[n] = rc[n].cost
			}
		}

		linked := -1
		if s.LinkedPrototypeID != nil {
			if idx, ok := protoMap[*s.LinkedPrototypeID]; ok {
				linked = idx
			}
		}

		// Compile the two custom-condition formulas. A "0" formula (the schema
		// default) is treated as unconfigured (empty key → neutral condition).
		cond1Key := fmt.Sprintf("stage.%d.cond1", i)
		cond2Key := fmt.Sprintf("stage.%d.cond2", i)
		if !isNeutralFormula(s.Condition1Formula) {
			_ = registry.Compile(cond1Key, s.Condition1Formula)
		} else {
			cond1Key = ""
		}
		if !isNeutralFormula(s.Condition2Formula) {
			_ = registry.Compile(cond2Key, s.Condition2Formula)
		} else {
			cond2Key = ""
		}

		result[i] = systems.StageConfig{
			CyclesRequired:  evalConstFormula(eval, s.CyclesFormula, 0),
			NutrientReqs:    reqs,
			NutrientCosts:   costs,
			Condition1Key:   cond1Key,
			Condition1Op:    s.Condition1Op,
			Condition1Value: s.Condition1Value,
			Condition2Key:   cond2Key,
			Condition2Op:    s.Condition2Op,
			Condition2Value: s.Condition2Value,
			LogicCyclesReqs: logicIsAnd(s.LogicCyclesReqs),
			LogicReqsConds:  logicIsAnd(s.LogicReqsConds),
			LogicCond1Cond2: logicIsAnd(s.LogicCond1Cond2),
			LinkedPrototype: linked,
		}
	}
	return result, nil
}

// logicIsAnd maps the DB logic string ("AND"/"OR") to the engine's bool
// convention (true = AND).
func logicIsAnd(s string) bool {
	return s != "OR"
}

// isNeutralFormula reports whether a condition formula is the schema default
// ("0") or empty, meaning the condition is effectively unconfigured.
func isNeutralFormula(s string) bool {
	t := strings.TrimSpace(s)
	return t == "" || t == "0"
}

// --- Interaction matrices (behavior-probability) ------------------------------
//
// These mirror the legacy MatrizAgentes / MatrizDinamicos / MatrizSustratos:
// for each element perceived within radius, every behavior column contributes a
// weight to the perceiver's VDecision. Each cell is a formula (evaluated hot in
// the perception loop because it can depend on agent/contender/element state),
// so here we only COMPILE the formulas into the registry under keys the
// perception system looks up.
//
// Key patterns (perceiverIdx/observedIdx are the unified prototype index used
// by the perception system: stages [0..NumStages), then males, then females):
//
//	interaction.agent.<observedIdx>.<perceiverIdx>.<behaviorIdx>
//	interaction.source.<resourceType>.<perceiverIdx>.<behaviorIdx>
//	interaction.substrate.<substrateIdx>.<perceiverIdx>.<behaviorIdx>
//
// A NULL perceiver or observed in the DB means "Any": the formula is compiled
// for every concrete index (expanded at load time), so a specific row always
// wins over an Any row only if it is registered later — callers should register
// Any first. We register Any rows first, then specific rows, so specific
// overrides Any.

// allPerceiverIndices returns every concrete unified perceiver index
// (stages, then males, then females).
func allPerceiverIndices(cfg world.Config) []int {
	out := make([]int, 0, cfg.NumPrototypes)
	for i := 0; i < cfg.NumPrototypes; i++ {
		out = append(out, i)
	}
	return out
}

// compileInteractionAgents loads interaction_agents and compiles each cell's
// formula. observed/perceiver NULL = Any (expanded to all concrete indices,
// registered first so specific rows override).
func compileInteractionAgents(db *storage.DB, registry *formulas.Registry, cfg world.Config) error {
	protoMap, err := buildProtoPerceiverMap(db, cfg)
	if err != nil {
		return fmt.Errorf("interaction_agents: %w", err)
	}
	rows, err := db.Conn.Query(
		`SELECT observed_stage_id, observed_prototype_id,
		        perceiver_stage_id, perceiver_prototype_id,
		        behavior_index, formula
		 FROM interaction_agents
		 ORDER BY (perceiver_stage_id IS NULL AND perceiver_prototype_id IS NULL) DESC,
		          (observed_stage_id IS NULL AND observed_prototype_id IS NULL) DESC, id`)
	if err != nil {
		return fmt.Errorf("interaction_agents: %w", err)
	}
	defer rows.Close()

	all := allPerceiverIndices(cfg)
	for rows.Next() {
		var obsStage, obsProto, perStage, perProto *int64
		var behaviorIdx int
		var formula string
		if err := rows.Scan(&obsStage, &obsProto, &perStage, &perProto, &behaviorIdx, &formula); err != nil {
			continue
		}
		if behaviorIdx < 0 || behaviorIdx >= cfg.NumBehaviors {
			continue
		}

		observedIdxs := resolveIdxOrAll(obsStage, obsProto, protoMap, all)
		perceiverIdxs := resolveIdxOrAll(perStage, perProto, protoMap, all)
		for _, o := range observedIdxs {
			for _, p := range perceiverIdxs {
				_ = registry.Compile(systems.InteractionKeyAgent(o, p, behaviorIdx), formula)
			}
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("interaction_agents: %w", err)
	}
	return nil
}

// compileInteractionSources loads interaction_sources and compiles each cell.
func compileInteractionSources(db *storage.DB, registry *formulas.Registry, cfg world.Config) error {
	protoMap, err := buildProtoPerceiverMap(db, cfg)
	if err != nil {
		return fmt.Errorf("interaction_sources: %w", err)
	}
	rows, err := db.Conn.Query(
		`SELECT nutrient_id, perceiver_stage_id, perceiver_prototype_id,
		        behavior_index, formula
		 FROM interaction_sources
		 ORDER BY (perceiver_stage_id IS NULL AND perceiver_prototype_id IS NULL) DESC, id`)
	if err != nil {
		return fmt.Errorf("interaction_sources: %w", err)
	}
	defer rows.Close()

	all := allPerceiverIndices(cfg)
	for rows.Next() {
		var nutrientID int64
		var perStage, perProto *int64
		var behaviorIdx int
		var formula string
		if err := rows.Scan(&nutrientID, &perStage, &perProto, &behaviorIdx, &formula); err != nil {
			continue
		}
		resourceType, ok := cfg.NutrientIndex(nutrientID)
		if !ok || behaviorIdx < 0 || behaviorIdx >= cfg.NumBehaviors {
			continue
		}
		for _, p := range resolveIdxOrAll(perStage, perProto, protoMap, all) {
			_ = registry.Compile(systems.InteractionKeySource(resourceType, p, behaviorIdx), formula)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("interaction_sources: %w", err)
	}
	return nil
}

// compileInteractionSites loads interaction_oviposition_sites (legacy row 5 of
// MatrizDinamicos) and compiles each cell under the extra source row
// NumResourceTypes (see systems.ResourceRow).
func compileInteractionSites(db *storage.DB, registry *formulas.Registry, cfg world.Config) error {
	protoMap, err := buildProtoPerceiverMap(db, cfg)
	if err != nil {
		return fmt.Errorf("interaction_oviposition_sites: %w", err)
	}
	rows, err := db.Conn.Query(
		`SELECT perceiver_stage_id, perceiver_prototype_id, behavior_index, formula
		 FROM interaction_oviposition_sites
		 ORDER BY (perceiver_stage_id IS NULL AND perceiver_prototype_id IS NULL) DESC, id`)
	if err != nil {
		return fmt.Errorf("interaction_oviposition_sites: %w", err)
	}
	defer rows.Close()
	all := allPerceiverIndices(cfg)
	for rows.Next() {
		var perStage, perProto *int64
		var behaviorIdx int
		var formula string
		if err := rows.Scan(&perStage, &perProto, &behaviorIdx, &formula); err != nil {
			continue
		}
		if behaviorIdx < 0 || behaviorIdx >= cfg.NumBehaviors {
			continue
		}
		for _, p := range resolveIdxOrAll(perStage, perProto, protoMap, all) {
			_ = registry.Compile(systems.InteractionKeySource(cfg.NumResourceTypes, p, behaviorIdx), formula)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("interaction_oviposition_sites: %w", err)
	}
	return nil
}

// compileInteractionSubstrates loads interaction_substrates and compiles each cell.
func compileInteractionSubstrates(db *storage.DB, registry *formulas.Registry, cfg world.Config) error {
	protoMap, err := buildProtoPerceiverMap(db, cfg)
	if err != nil {
		return fmt.Errorf("interaction_substrates: %w", err)
	}
	rows, err := db.Conn.Query(substrateInteractionQuery)
	if err != nil {
		return fmt.Errorf("interaction_substrates: %w", err)
	}
	defer rows.Close()

	all := allPerceiverIndices(cfg)
	for rows.Next() {
		var substrateID int64
		var perStage, perProto *int64
		var behaviorIdx int
		var formula string
		if err := rows.Scan(&substrateID, &perStage, &perProto, &behaviorIdx, &formula); err != nil {
			continue
		}
		substrateIdx, ok := cfg.SubstrateIndex(substrateID)
		if !ok || behaviorIdx < 0 || behaviorIdx >= cfg.NumBehaviors {
			continue
		}
		for _, p := range resolveIdxOrAll(perStage, perProto, protoMap, all) {
			_ = registry.Compile(systems.InteractionKeySubstrate(substrateIdx, p, behaviorIdx), formula)
		}
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("interaction_substrates: %w", err)
	}
	return nil
}

// resolveIdxOrAll resolves a (stageID, protoID) pair to a single unified index,
// or returns all concrete indices when both are NULL ("Any").
func resolveIdxOrAll(stageID, protoID *int64, protoMap map[int64]int, all []int) []int {
	if stageID == nil && protoID == nil {
		return all
	}
	idx := resolvePerceiverIdx(stageID, protoID, protoMap)
	if idx < 0 {
		return nil
	}
	return []int{idx}
}

// --- Combat/Courtship strategy matrices ---------------------------------------
//
// These compile the per-prototype strategy matrices (PrototypeCombat /
// PrototypeCourtship) into the registry. Each cell is a formula giving the
// probability weight of one of my actions given the opponent's last action, so
// combat/courtship decisions respond to what the rival just did (legacy
// Combate[i,j] / Cortejo[i,j]). Keys use the agent's 0-based PrototypeID.

// compileCombatMatrices loads prototype_combat and compiles each cell.
func compileCombatMatrices(db *storage.DB, registry *formulas.Registry) error {
	rows, err := db.Conn.Query(
		`SELECT prototype_id, action, opponent_action, formula FROM prototype_combat`)
	if err != nil {
		return fmt.Errorf("prototype_combat: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var protoID int64
		var action, oppAction int
		var formula string
		if err := rows.Scan(&protoID, &action, &oppAction, &formula); err != nil {
			continue
		}
		pIdx := int(protoID - 1) // 1-based DB id -> 0-based prototype index.
		if pIdx < 0 {
			continue
		}
		_ = registry.Compile(systems.CombatStrategyKey(pIdx, action, oppAction), formula)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("prototype_combat: %w", err)
	}
	return nil
}

// compileCourtshipMatrices loads prototype_courtship and compiles each cell.
func compileCourtshipMatrices(db *storage.DB, registry *formulas.Registry) error {
	rows, err := db.Conn.Query(
		`SELECT prototype_id, action, opponent_action, formula FROM prototype_courtship`)
	if err != nil {
		return fmt.Errorf("prototype_courtship: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var protoID int64
		var action, oppAction int
		var formula string
		if err := rows.Scan(&protoID, &action, &oppAction, &formula); err != nil {
			continue
		}
		pIdx := int(protoID - 1)
		if pIdx < 0 {
			continue
		}
		_ = registry.Compile(systems.CourtshipStrategyKey(pIdx, action, oppAction), formula)
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("prototype_courtship: %w", err)
	}
	return nil
}

// buildAssignmentCriteria loads prototype_assignment_criteria for one sex and
// builds (priority, criteria) for the OntogenyConfig, mirroring the legacy
// JerarquiaM/H + CriteriosM/H:
//   - priority: prototype indices (0-based within the sex) in evaluation order,
//     ordered by the `priority` column ascending.
//   - criteria: indexed by the 0-based prototype index within the sex; each is
//     the compiled criterion formula key, operator and threshold.
//
// Prototype DB ids are mapped to their 0-based index within the sex by
// sort_order (matching the loader's ordering). Criterion formulas are compiled
// under "assign.<M|F>.<protoIdx>".
func buildAssignmentCriteria(
	db *storage.DB, registry *formulas.Registry, sex string, numProtos int,
) ([]int, []systems.AssignmentCriterion, error) {
	if numProtos <= 0 {
		return nil, nil, nil
	}

	// Map prototype DB id -> 0-based index within the sex (by sort_order).
	idToIdx := make(map[int64]int)
	idxRows, err := db.Conn.Query(
		"SELECT id FROM prototypes WHERE sex = ? ORDER BY sort_order", sex)
	if err == nil {
		i := 0
		for idxRows.Next() {
			var id int64
			if err := idxRows.Scan(&id); err == nil {
				idToIdx[id] = i
				i++
			}
		}
		err = idxRows.Err()
		idxRows.Close()
	}
	if err != nil {
		return nil, nil, fmt.Errorf("prototypes: %w", err)
	}

	criteria := make([]systems.AssignmentCriterion, numProtos)

	// priorityByProto[protoIdx] = priority value; default large so unconfigured
	// prototypes sort last but remain present.
	priorityByProto := make([]int, numProtos)
	for i := range priorityByProto {
		priorityByProto[i] = 1 << 30
	}

	rows, err := db.Conn.Query(
		`SELECT prototype_id, priority, formula, operator, threshold
		 FROM prototype_assignment_criteria`)
	if err == nil {
		defer rows.Close()
		for rows.Next() {
			var protoID int64
			var priority int
			var formula, operator string
			var threshold float64
			if err := rows.Scan(&protoID, &priority, &formula, &operator, &threshold); err != nil {
				continue
			}
			pIdx, ok := idToIdx[protoID]
			if !ok {
				continue
			}
			key := fmt.Sprintf("assign.%s.%d", sex, pIdx)
			if isNeutralFormula(formula) {
				key = "" // Unconfigured criterion: never passes, relies on default.
			} else {
				_ = registry.Compile(key, formula)
			}
			criteria[pIdx] = systems.AssignmentCriterion{
				Key:       key,
				Op:        operator,
				Threshold: threshold,
			}
			priorityByProto[pIdx] = priority
		}
		err = rows.Err()
	}
	if err != nil {
		return nil, nil, fmt.Errorf("prototype_assignment_criteria: %w", err)
	}

	// Build the priority-ordered list of prototype indices (stable by priority,
	// then by index).
	priority := make([]int, numProtos)
	for i := range priority {
		priority[i] = i
	}
	sort.SliceStable(priority, func(a, b int) bool {
		return priorityByProto[priority[a]] < priorityByProto[priority[b]]
	})

	return priority, criteria, nil
}

// buildGeneticsConfig fills the per-locus mutation parameters from the loci
// table. `loci` must be in the order used to size the world
// (storage.LocusRepo.List). The legacy keeps continuous and discrete loci in
// separate tables, each with its own mutation parameters; here a locus carries
// one is_continuous flag, so its parameters go to LociCont when continuous and
// to LociDisc when discrete. The other table keeps zero rates, so the shadow
// array of that locus (the engine exposes every locus as both CL* and DL*) is
// inherited without mutation.
func buildGeneticsConfig(numLoci int, loci []storage.Locus) systems.GeneticsConfig {
	cfg := systems.GeneticsConfig{
		NumLoci:  numLoci,
		LociCont: make([]systems.LocusConfig, numLoci),
		LociDisc: make([]systems.LocusConfig, numLoci),
	}
	for i := 0; i < numLoci && i < len(loci); i++ {
		l := loci[i]
		lc := systems.LocusConfig{
			MutationRateDom:  l.MutationRateDom,
			MutationRateRec:  l.MutationRateRec,
			MutationRangeDom: l.MutationRangeDom,
			MutationRangeRec: l.MutationRangeRec,
		}
		if l.IsContinuous {
			cfg.LociCont[i] = lc
		} else {
			cfg.LociDisc[i] = lc
		}
	}
	return cfg
}
