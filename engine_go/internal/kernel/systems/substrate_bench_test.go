package systems

import (
	"fmt"
	"runtime"
	"testing"

	"galatea/engine/internal/kernel/world"
)

// Benchmarks for the substrate-perception cost (PENDIENTES ítem 3).
//
// Run:
//
//	go test ./internal/kernel/systems -run xxx -bench Substrate -benchmem
//
// Each case perceives with 200 agents scattered over the map and reports
// ns/op and allocs/op PER AGENT (the loop body is one agent). Modes:
//
//	field   - constant case: precomputed SubstrateField only
//	dynamic - per-agent sweep (one dynamic substrate, radius 5)
//	none    - no field, no dynamic spec (current-cell fallback)

const benchRadius = 5

// benchWorld builds a world with a size×size map, `perceivers` prototypes, and
// 200 agents. Substrate 1 forms sparse 3x3 patches; the rest is substrate 0.
func benchWorld(size, perceivers int) *world.World {
	cfg := testCfg()
	cfg.GridWidth = size
	cfg.GridHeight = size
	cfg.NumPrototypes = perceivers
	cfg.NumPrototypesM = perceivers / 2
	cfg.NumPrototypesF = perceivers - 1 - perceivers/2
	cfg.InitialCapacity = 256
	w := world.New(cfg)
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			sub := int32(0)
			if x%17 < 3 && y%13 < 3 {
				sub = 1
			}
			w.Substrates.Set(x, y, sub)
		}
	}
	for i := 0; i < 200; i++ {
		idx := w.AddAgent()
		w.Agents.PosX[idx] = float64((i*37 + 11) % size)
		w.Agents.PosY[idx] = float64((i*53 + 7) % size)
		w.Agents.StageID[idx] = 0
		w.Agents.PrototypeID[idx] = int32(i % perceivers)
		w.Agents.Direction[idx] = 2
	}
	return w
}

// benchField fills a field the way buildSubstrateAttractiveness does for one
// constant row of substrate 1 (attr 10, radius benchRadius, constant
// interaction), for every perceiver in `perceivers`.
func fillBenchField(f *SubstrateField, w *world.World, perceivers []int) {
	cfg := w.Config
	vec := make([]int32, cfg.NumBehaviors)
	vec[2] = 5
	for _, p := range perceivers {
		for cy := 0; cy < cfg.GridHeight; cy++ {
			for cx := 0; cx < cfg.GridWidth; cx++ {
				if w.Substrates.Get(cx, cy) != 1 {
					continue
				}
				for sy := cy - benchRadius; sy <= cy+benchRadius; sy++ {
					for sx := cx - benchRadius; sx <= cx+benchRadius; sx++ {
						dist := SubstrateEuclid(sx, sy, cx, cy)
						if dist > benchRadius {
							continue
						}
						f.MarkPerceivedSubstrate(p, sx, sy, 1)
						f.AddInteraction(p, sx, sy, vec)
						if dist == 0 {
							continue
						}
						ang := AbsoluteAngleOf(float64(sx), float64(sy), float64(cx), float64(cy))
						if ang >= 0 {
							f.AddTendency(p, sx, sy, ang, int32(10/maxInt(1, int(dist))))
						}
					}
				}
			}
		}
	}
}

func benchContext(b *testing.B, w *world.World, mode string) *PerceptionContext {
	b.Helper()
	cfg := w.Config
	PrecomputeKeys(maxInt(cfg.NumPrototypes, cfg.NumSubstrates), cfg.NumPrototypes, cfg.NumBehaviors)
	ctx := setupPerceptionContext(w)
	switch mode {
	case "field":
		ctx.SubstrateField = benchBuildField(w)
	case "dynamic":
		if err := ctx.Formulas.Compile(SubstrateAttractKey(1, 0), "10"); err != nil {
			b.Fatal(err)
		}
		spec := make(DynamicSubstrateSpec, cfg.NumPrototypes)
		for p := range spec {
			spec[p] = make([]*DynamicSubstrate, cfg.NumSubstrates)
			spec[p][1] = &DynamicSubstrate{AttrDynamic: true, Radius: benchRadius}
			if p > 0 {
				if err := ctx.Formulas.Compile(SubstrateAttractKey(1, p), "10"); err != nil {
					b.Fatal(err)
				}
			}
		}
		ctx.DynamicSubstrates = spec
	}
	ctx.EnvBuilder.SetWorldVars(w)
	return ctx
}

func runSubstrateBench(b *testing.B, size, perceivers int, mode string) {
	w := benchWorld(size, perceivers)
	ctx := benchContext(b, w, mode)
	n := w.Agents.Count
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		idx := i % n
		resetInteractionAccumulators(ctx, w.Config.NumBehaviors)
		resetPerceivedThisTick(ctx, w.Config.MemPerceptionSlots())
		perceiveSubstrate(ctx, idx)
	}
}

func BenchmarkSubstratePerception(b *testing.B) {
	for _, size := range []int{100, 500} {
		for _, perc := range []int{5, 20} {
			for _, mode := range []string{"field", "dynamic", "none"} {
				b.Run(fmt.Sprintf("%s/%dx%d/perc%d", mode, size, size, perc), func(b *testing.B) {
					runSubstrateBench(b, size, perc, mode)
				})
			}
		}
	}
}

// BenchmarkPerceiveFull measures the whole Perceive pipeline (including
// SetAgentVars) with and without the field, on 100x100 with 5 perceivers.
func BenchmarkPerceiveFull(b *testing.B) {
	for _, mode := range []string{"field", "dynamic", "none"} {
		b.Run(mode, func(b *testing.B) {
			w := benchWorld(100, 5)
			ctx := benchContext(b, w, mode)
			n := w.Agents.Count
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				Perceive(ctx, i%n)
			}
		})
	}
}

// TestSubstrateFieldMemoryReport logs the heap held by a field for the
// reference sizes. It reports measurements; it asserts nothing.
func TestSubstrateFieldMemoryReport(t *testing.T) {
	for _, size := range []int{100, 500} {
		for _, perc := range []int{5, 20} {
			w := benchWorld(size, perc)
			var before, after runtime.MemStats
			runtime.GC()
			runtime.ReadMemStats(&before)
			f := benchBuildField(w)
			runtime.GC()
			runtime.ReadMemStats(&after)
			old := benchBuildFieldPerPerceiver(w)
			t.Logf("field %dx%d perceivers=%d: shared %.1f MB (heap delta %.1f MB), one slot per perceiver %.1f MB",
				size, size, perc, float64(f.MemoryBytes())/1e6,
				float64(after.HeapAlloc-before.HeapAlloc)/1e6, float64(old.MemoryBytes())/1e6)
			runtime.KeepAlive(f)
		}
	}
}

// TestPerceiveSubstrateDynamicZeroAllocs pins the Hot Path rule: the per-agent
// dynamic substrate sweep must not allocate.
func TestPerceiveSubstrateDynamicZeroAllocs(t *testing.T) {
	b := &testing.B{}
	w := benchWorld(100, 5)
	ctx := benchContext(b, w, "dynamic")
	n := w.Agents.Count
	i := 0
	allocs := testing.AllocsPerRun(200, func() {
		resetInteractionAccumulators(ctx, w.Config.NumBehaviors)
		resetPerceivedThisTick(ctx, w.Config.MemPerceptionSlots())
		perceiveSubstrate(ctx, i%n)
		i++
	})
	if allocs != 0 {
		t.Fatalf("dynamic substrate sweep allocates %.1f times per agent, want 0", allocs)
	}
}

// TestPerceiveZeroAllocs pins the Hot Path rule for the whole Perceive
// pipeline (SetAgentVars, base tendencies, substrate and filters).
func TestPerceiveZeroAllocs(t *testing.T) {
	b := &testing.B{}
	for _, mode := range []string{"field", "dynamic", "none"} {
		w := benchWorld(100, 5)
		ctx := benchContext(b, w, mode)
		n := w.Agents.Count
		i := 0
		Perceive(ctx, 0) // warm up (first-use caches)
		allocs := testing.AllocsPerRun(200, func() {
			Perceive(ctx, i%n)
			i++
		})
		if allocs != 0 {
			t.Errorf("%s: Perceive allocates %.1f times per agent, want 0", mode, allocs)
		}
	}
}
