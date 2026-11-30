package kernel

import "testing"

// BenchmarkTick measures a whole Tick on the test project (reserves are
// raised so no agent dies and the population stays constant).
func BenchmarkTick(b *testing.B) {
	db := setupTestDB(&testing.T{})
	defer db.Close()
	cfg := DefaultEngineConfig(1)
	engine, err := Build(db, cfg)
	if err != nil {
		b.Fatalf("Build: %v", err)
	}
	a := engine.World.Agents
	numNut := engine.World.Config.NumNutrients
	for i := 0; i < a.Count; i++ {
		for n := 0; n < numNut; n++ {
			a.Reserves[i*numNut+n] = 999999
		}
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for j := 0; j < a.Count; j++ { // keep the population alive
			a.Age[j] = 0
			for n := 0; n < numNut; n++ {
				a.Reserves[j*numNut+n] = 999999
			}
		}
		engine.Tick()
	}
	b.StopTimer()
	b.Logf("agents at end: %d", a.Count)
}
