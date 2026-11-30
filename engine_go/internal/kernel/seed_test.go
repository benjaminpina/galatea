package kernel

import (
	"testing"

	"galatea/engine/internal/adapters/storage"
)

// seedRun builds the reference project in a fresh in-memory database and runs
// it, returning per-tick counts plus a checksum of agent positions and
// reserves. The checksum catches divergence that counts alone would miss.
func seedRun(t *testing.T, seed *uint64, ticks int) [][3]int64 {
	return seedRunProject(t, seed, nil, ticks)
}

// seedRunProject is seedRun with the seed stored in project_info (projectSeed)
// in addition to the EngineConfig seed (seed, the CLI flag).
func seedRunProject(t *testing.T, seed, projectSeed *uint64, ticks int) [][3]int64 {
	t.Helper()
	db, err := storage.OpenMemory()
	if err != nil {
		t.Fatalf("OpenMemory: %v", err)
	}
	defer db.Close()
	populateReferenceProject(t, db)
	if projectSeed != nil {
		if err := storage.NewProjectInfoRepo(db).SetSeed(projectSeed); err != nil {
			t.Fatalf("SetSeed: %v", err)
		}
	}
	cfg := DefaultEngineConfig(1)
	cfg.Seed = seed
	e, err := Build(db, cfg)
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	a := e.World.Agents
	numNut := e.World.Config.NumNutrients
	for i := 0; i < a.Count; i++ {
		for n := 0; n < numNut; n++ {
			a.Reserves[i*numNut+n] = 1000
		}
	}
	series := make([][3]int64, 0, ticks)
	for k := 0; k < ticks; k++ {
		e.Tick()
		var sum int64
		for i := 0; i < a.Count; i++ {
			sum += int64(a.PosX[i]*131) + int64(a.PosY[i]*977) + int64(a.Reserves[i*numNut])
		}
		series = append(series, [3]int64{int64(a.Count), int64(e.World.Eggs.Count), sum})
	}
	return series
}

func sameSeries(a, b [][3]int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// The same seed and project give exactly the same series; without a seed two
// runs differ.
func TestSeedReproducibility(t *testing.T) {
	const ticks = 300
	seed := uint64(12345)
	first := seedRun(t, &seed, ticks)
	second := seedRun(t, &seed, ticks)
	if !sameSeries(first, second) {
		t.Fatal("same seed produced different series")
	}
	other := uint64(54321)
	if sameSeries(first, seedRun(t, &other, ticks)) {
		t.Error("different seeds produced the same series")
	}
	if sameSeries(seedRun(t, nil, ticks), seedRun(t, nil, ticks)) {
		t.Error("two unseeded runs produced the same series")
	}
}

// A seed stored in the project makes Build reproducible with no EngineConfig
// seed, and an explicit EngineConfig seed (the CLI flag) takes priority.
func TestProjectSeedReproducibility(t *testing.T) {
	const ticks = 300
	ps := uint64(777)
	first := seedRunProject(t, nil, &ps, ticks)
	if !sameSeries(first, seedRunProject(t, nil, &ps, ticks)) {
		t.Fatal("project seed produced different series")
	}
	// The flag wins: the same flag seed gives the same series whatever the
	// project seed is, and that series equals the flag-only run.
	flag := uint64(12345)
	other := uint64(999)
	a := seedRunProject(t, &flag, &ps, ticks)
	b := seedRunProject(t, &flag, &other, ticks)
	if !sameSeries(a, b) || !sameSeries(a, seedRun(t, &flag, ticks)) {
		t.Error("EngineConfig seed must override the project seed")
	}
	if sameSeries(a, first) {
		t.Error("flag seed and project seed gave the same series")
	}
}
