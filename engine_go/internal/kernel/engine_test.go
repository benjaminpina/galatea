package kernel

import (
	"context"
	"testing"
	"time"

	"galatea/engine/internal/adapters/storage"
	"galatea/engine/internal/kernel/systems"
	"galatea/engine/internal/kernel/world"
)

// setupTestDB creates an in-memory DB with a minimal but complete project.
func setupTestDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.OpenMemory()
	if err != nil {
		t.Fatalf("OpenMemory: %v", err)
	}

	projRepo := storage.NewProjectInfoRepo(db)
	projRepo.Init("EngineTest", "Integration test project")

	nutRepo := storage.NewNutrientRepo(db)
	nutRepo.Create("Water", 0, 1)
	nutRepo.Create("Sugar", 0, 2)

	subRepo := storage.NewSubstrateRepo(db)
	subRepo.Create("Grass", 0x00FF00, false, 1)
	subRepo.Create("Sand", 0xFFFF00, false, 2)
	subRepo.Create("Rock", 0x808080, false, 3)

	locRepo := storage.NewLocusRepo(db)
	locRepo.Create(&storage.Locus{Name: "Size", IsContinuous: true, DominantValue: 1, RecessiveValue: 0.5, SortOrder: 1})
	locRepo.Create(&storage.Locus{Name: "Speed", IsContinuous: true, DominantValue: 1, RecessiveValue: 0.5, SortOrder: 2})

	stageRepo := storage.NewStageRepo(db)
	stageRepo.Create(&storage.Stage{
		Name: "Larva", SortOrder: 1, CyclesFormula: "50",
		Condition1Formula: "0", Condition1Op: ">", Condition1Value: 0,
		Condition2Formula: "0", Condition2Op: ">", Condition2Value: 0,
		LogicCyclesReqs: "AND", LogicReqsConds: "AND", LogicCond1Cond2: "AND", Color: 0x00FF00,
	})

	protoRepo := storage.NewPrototypeRepo(db)
	protoRepo.Create(&storage.Prototype{
		Name: "MaleA", Sex: "M", LongevityFormula: "500",
		RefractoryCombatFormula: "10", RefractoryCourtshipFormula: "10",
		SexRatioMalesFormula: "50", SexRatioFemalesFormula: "50", SortOrder: 1,
	})
	protoRepo.Create(&storage.Prototype{
		Name: "FemaleA", Sex: "F", LongevityFormula: "600",
		RefractoryCombatFormula: "10", RefractoryCourtshipFormula: "10",
		SexRatioMalesFormula: "50", SexRatioFemalesFormula: "50", SortOrder: 1,
	})

	// Create environment 30x30.
	envRepo := storage.NewEnvironmentRepo(db)
	envID, _ := envRepo.Create("TestArena", 30, 30, "")

	// Fill substrate map (all cells = substrate 1).
	for y := 0; y < 30; y++ {
		row := ""
		for x := 0; x < 30; x++ {
			if x > 0 {
				row += ","
			}
			row += "1"
		}
		db.Conn.Exec("INSERT INTO substrate_map_rows (environment_id, y_coord, map_data) VALUES (?, ?, ?)", envID, y, row)
	}

	// Place resources.
	envRepo.PlaceSource(&storage.EnvironmentSource{
		EnvironmentID: envID, NutrientID: 1, Name: "spring1",
		PosX: 10, PosY: 10, Quality: 10, Level: 100, MaxLevel: 200, RegenRate: 1.05,
	})
	envRepo.PlaceSource(&storage.EnvironmentSource{
		EnvironmentID: envID, NutrientID: 2, Name: "flower1",
		PosX: 20, PosY: 20, Quality: 8, Level: 80, MaxLevel: 150, RegenRate: 1.1,
	})

	// Place 10 agents (mix of male and female adults).
	for i := 0; i < 10; i++ {
		sex := "M"
		if i%2 == 1 {
			sex = "F"
		}
		protoID := int64(1) // MaleA
		if sex == "F" {
			protoID = 2 // FemaleA
		}
		envRepo.PlaceAgent(&storage.EnvironmentAgent{
			EnvironmentID: envID,
			Name:          "agent" + string(rune('A'+i)),
			PosX:          5 + i*2, PosY: 5 + i*2,
			PrototypeID: &protoID, Sex: sex, Age: 0,
		})
	}

	return db
}

func TestBuild(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	cfg := DefaultEngineConfig(1)
	engine, err := Build(db, cfg)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	if engine.World == nil {
		t.Fatal("World is nil")
	}
	if engine.World.Agents.Count != 10 {
		t.Fatalf("expected 10 agents, got %d", engine.World.Agents.Count)
	}
	if engine.World.Resources.Count != 2 {
		t.Fatalf("expected 2 resources, got %d", engine.World.Resources.Count)
	}
	if engine.RunID <= 0 {
		t.Fatalf("expected positive RunID, got %d", engine.RunID)
	}
}

func TestTickExecutes(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	cfg := DefaultEngineConfig(1)
	engine, err := Build(db, cfg)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// Give agents enough reserves to survive.
	a := engine.World.Agents
	numNut := engine.World.Config.NumNutrients
	for i := 0; i < a.Count; i++ {
		for n := 0; n < numNut; n++ {
			a.Reserves[i*numNut+n] = 100
		}
		a.Speed[i] = 1
		a.Direction[i] = 2
	}

	initialCount := a.Count
	engine.Tick()

	if engine.World.Tick != 1 {
		t.Fatalf("expected tick=1, got %d", engine.World.Tick)
	}
	// Agents should mostly survive one tick (reserves=100, cost=1).
	if a.Count < initialCount-2 {
		t.Fatalf("too many agents died in 1 tick: %d → %d", initialCount, a.Count)
	}
}

func TestRunTicks(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	cfg := DefaultEngineConfig(1)
	engine, err := Build(db, cfg)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// Give agents reserves.
	a := engine.World.Agents
	numNut := engine.World.Config.NumNutrients
	for i := 0; i < a.Count; i++ {
		for n := 0; n < numNut; n++ {
			a.Reserves[i*numNut+n] = 200
		}
		a.Speed[i] = 1
		a.Direction[i] = 2
	}

	engine.RunTicks(100)

	if engine.World.Tick != 100 {
		t.Fatalf("expected tick=100, got %d", engine.World.Tick)
	}
	// With 200 reserves and 1 cost/tick, most should survive 100 ticks.
	// But some may starve due to movement costs etc. At least some should survive.
	if a.Count == 0 {
		t.Fatal("all agents died within 100 ticks — population should be sustainable")
	}
	t.Logf("After 100 ticks: %d agents alive", a.Count)
}

func TestRunContextCancellation(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	cfg := DefaultEngineConfig(1)
	engine, err := Build(db, cfg)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// Give infinite reserves so it never stops naturally.
	a := engine.World.Agents
	numNut := engine.World.Config.NumNutrients
	for i := 0; i < a.Count; i++ {
		for n := 0; n < numNut; n++ {
			a.Reserves[i*numNut+n] = 999999
		}
		a.Speed[i] = 1
		a.Direction[i] = 2
	}

	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	engine.Run(ctx)

	// Should have run multiple ticks before cancellation.
	if engine.World.Tick < 10 {
		t.Fatalf("expected at least 10 ticks, got %d", engine.World.Tick)
	}
	t.Logf("Ran %d ticks before context cancellation", engine.World.Tick)
}

func TestRunStopsWhenAllDead(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	// Starvation needs a minimum above 0 (legacy NivelMinimo is "reserve < min").
	for nut := 1; nut <= 2; nut++ {
		if _, err := db.Conn.Exec(
			`INSERT INTO metabolism (nutrient_id, min_formula) VALUES (?, '1')
			 ON CONFLICT(nutrient_id) DO UPDATE SET min_formula = '1'`, nut); err != nil {
			t.Fatalf("set minimum: %v", err)
		}
	}
	cfg := DefaultEngineConfig(1)
	engine, err := Build(db, cfg)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// Give agents very low reserves — they should die quickly.
	a := engine.World.Agents
	numNut := engine.World.Config.NumNutrients
	for i := 0; i < a.Count; i++ {
		for n := 0; n < numNut; n++ {
			a.Reserves[i*numNut+n] = 3 // Will starve in ~3 ticks.
		}
		a.Speed[i] = 1
		a.Direction[i] = 2
	}

	ctx := context.Background()
	engine.Run(ctx)

	if a.Count != 0 {
		t.Fatalf("expected all agents dead, got %d alive", a.Count)
	}
	if engine.World.Tick < 2 || engine.World.Tick > 10 {
		t.Fatalf("expected death within 2-10 ticks, ran %d", engine.World.Tick)
	}
	t.Logf("All agents died at tick %d", engine.World.Tick)
}

func TestResultsWrittenToDB(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	cfg := DefaultEngineConfig(1)
	cfg.WriteBufferCfg = storage.WriteBufferConfig{MaxRecords: 10000, TickInterval: 10}
	engine, err := Build(db, cfg)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	a := engine.World.Agents
	numNut := engine.World.Config.NumNutrients
	for i := 0; i < a.Count; i++ {
		for n := 0; n < numNut; n++ {
			a.Reserves[i*numNut+n] = 500
		}
		a.Speed[i] = 1
		a.Direction[i] = 2
	}

	engine.RunTicks(50)
	engine.Finish("finished")

	// Check sim_runs.
	var status string
	var totalTicks int
	db.Conn.QueryRow("SELECT status, total_ticks FROM sim_runs WHERE id = ?", engine.RunID).Scan(&status, &totalTicks)
	if status != "finished" {
		t.Fatalf("expected status=finished, got %q", status)
	}
	if totalTicks != 50 {
		t.Fatalf("expected total_ticks=50, got %d", totalTicks)
	}

	// Check tick counts were written.
	var countRows int
	db.Conn.QueryRow("SELECT COUNT(*) FROM sim_tick_counts WHERE run_id = ?", engine.RunID).Scan(&countRows)
	if countRows == 0 {
		t.Fatal("expected tick count rows in DB")
	}
	t.Logf("Written %d tick count records to DB", countRows)
}

func TestEnginePerformance(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping performance test in short mode")
	}

	db := setupTestDB(t)
	defer db.Close()

	cfg := DefaultEngineConfig(1)
	cfg.WriteBufferCfg = storage.WriteBufferConfig{MaxRecords: 100000, TickInterval: 1000}
	engine, err := Build(db, cfg)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}

	// Give agents large reserves so they don't die.
	a := engine.World.Agents
	numNut := engine.World.Config.NumNutrients
	for i := 0; i < a.Count; i++ {
		for n := 0; n < numNut; n++ {
			a.Reserves[i*numNut+n] = 999999
		}
		a.Speed[i] = 1
		a.Direction[i] = 2
	}

	start := time.Now()
	engine.RunTicks(1000)
	elapsed := time.Since(start)

	tps := float64(1000) / elapsed.Seconds()
	t.Logf("10 agents × 1000 ticks in %v (%.0f TPS)", elapsed, tps)

	if tps < 1000 {
		t.Logf("WARNING: TPS %.0f is below expected minimum of 1000", tps)
	}
}

// TestTurnSlotToEngineMapping verifies the relative-turn index (editor order,
// ordered by turn angle) maps to the correct engine tendency slot.
func TestTurnSlotToEngineMapping(t *testing.T) {
	// Engine slots: DirNW=0, DirN=1, DirNE=2, DirW=3, DirE=4, DirSW=5, DirS=6, DirSE=7.
	cases := []struct {
		turnIndex int
		name      string
		wantSlot  int
	}{
		{0, "Reverse (180)", 6},     // DirS
		{1, "Back-left (135)", 5},   // DirSW
		{2, "Hard-left (90)", 3},    // DirW
		{3, "Slight-left (45)", 0},  // DirNW
		{4, "Straight (0)", 1},      // DirN
		{5, "Slight-right (45)", 2}, // DirNE
		{6, "Hard-right (90)", 4},   // DirE
		{7, "Back-right (135)", 7},  // DirSE
	}
	for _, c := range cases {
		got := turnSlotToEngine[c.turnIndex]
		if got != c.wantSlot {
			t.Errorf("turnIndex %d (%s): got engine slot %d, want %d",
				c.turnIndex, c.name, got, c.wantSlot)
		}
	}

	// Sanity: the mapping must be a bijection over 0..7.
	seen := make(map[int]bool)
	for _, slot := range turnSlotToEngine {
		if slot < 0 || slot > 7 {
			t.Fatalf("engine slot out of range: %d", slot)
		}
		if seen[slot] {
			t.Fatalf("duplicate engine slot in mapping: %d", slot)
		}
		seen[slot] = true
	}
	if len(seen) != 8 {
		t.Fatalf("mapping does not cover all 8 slots, got %d", len(seen))
	}
}

// Item 21: the egg viability formulas of an oviposition site travel from the
// database to the engine and decide the fate of the eggs laid in it.
func TestSiteEggViabilityFromDatabase(t *testing.T) {
	for _, tc := range []struct {
		name, survive, die string
		wantEggs           int
	}{
		{"default survives", "", "", 1},
		{"die weight kills", "0", "5", 0},
		{"survive weight keeps", "5", "0", 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := setupTestDB(t)
			defer db.Close()
			if _, err := storage.NewEnvironmentRepo(db).PlaceOvipositionSite(&storage.OvipositionSite{
				EnvironmentID: 1, Name: "S", PosX: 3, PosY: 3, Quality: 10, Capacity: 5,
				EggSurviveFormula: tc.survive, EggDieFormula: tc.die,
			}); err != nil {
				t.Fatal(err)
			}
			e, err := Build(db, DefaultEngineConfig(1))
			if err != nil {
				t.Fatalf("Build: %v", err)
			}
			site := -1
			for i := 0; i < e.World.Resources.Count; i++ {
				if e.World.Resources.TypeID[i] == world.ResourceTypeOvipositionSite {
					site = i
				}
			}
			if site < 0 {
				t.Fatal("site not loaded")
			}
			e.World.Eggs.Count = 1
			e.World.Eggs.CarrierAgentIdx[0] = -1
			e.World.Eggs.CarrierResourceIdx[0] = int32(site)
			systems.EvaluateEggViability(e.World, e.Registry, e.Eval, e.EnvBuilder)
			if got := e.World.Eggs.Count; got != tc.wantEggs {
				t.Fatalf("eggs left = %d, want %d", got, tc.wantEggs)
			}
		})
	}
}
