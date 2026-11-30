package systems

import (
	"fmt"
	"math"
	"testing"
)

// Benchmarks for the cost of a dynamic perception radius (PENDIENTES ítem 24,
// part 3).
//
//	go test ./internal/kernel/systems -run xxx -bench DynamicRadius -benchmem
//
// Agents/sources: a dynamic radius makes the spatial query bound the grid
// diagonal (pairBuilder.finish), so every candidate in the world is returned
// and its radius formula is evaluated. Substrates: the sweep visits
// (2r+1)^2 cells with r the largest radius the formulas return.

func BenchmarkDynamicRadiusAgents(b *testing.B) {
	for _, size := range []int{100, 500} {
		for _, mode := range []string{"const", "dynamic"} {
			b.Run(fmt.Sprintf("%dx%d/%s", size, size, mode), func(b *testing.B) {
				w := benchWorld(size, 5)
				ctx := benchContext(b, w, "none")
				cfg := w.Config
				if mode == "dynamic" {
					n := cfg.NumPrototypes * cfg.NumPrototypes
					radiusKeys := make([]string, n)
					for i := range radiusKeys {
						radiusKeys[i] = fmt.Sprintf("agent_radius.%d", i)
						if err := ctx.Formulas.Compile(radiusKeys[i], "10 + Age*0"); err != nil {
							b.Fatal(err)
						}
					}
					diag := math.Hypot(float64(size), float64(size))
					bound := make([]float64, cfg.NumPrototypes)
					for i := range bound {
						bound[i] = diag
					}
					ctx.AgentDynamic = &DynamicPairs{RadiusKeys: radiusKeys, PerceiverBound: bound}
				}
				n := w.Agents.Count
				b.ReportAllocs()
				b.ResetTimer()
				for i := 0; i < b.N; i++ {
					idx := i % n
					resetInteractionAccumulators(ctx, cfg.NumBehaviors)
					resetPerceivedThisTick(ctx, cfg.MemPerceptionSlots())
					ctx.EnvBuilder.SetAgentVars(w, idx)
					perceiveAgents(ctx, idx)
				}
			})
		}
	}
}

func BenchmarkDynamicRadiusSubstrates(b *testing.B) {
	for _, radius := range []int{5, 15, 50} {
		b.Run(fmt.Sprintf("500x500/r%d", radius), func(b *testing.B) {
			w := benchWorld(500, 5)
			ctx := benchContext(b, w, "dynamic")
			cfg := w.Config
			for p := range ctx.DynamicSubstrates {
				if spec := ctx.DynamicSubstrates[p][1]; spec != nil {
					spec.RadiusDynamic = true
					spec.Radius = float64(radius)
					key := SubstrateRadiusKey(1, p)
					if err := ctx.Formulas.Compile(key, fmt.Sprintf("%d + Age*0", radius)); err != nil {
						b.Fatal(err)
					}
				}
			}
			n := w.Agents.Count
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				idx := i % n
				resetInteractionAccumulators(ctx, cfg.NumBehaviors)
				resetPerceivedThisTick(ctx, cfg.MemPerceptionSlots())
				ctx.EnvBuilder.SetAgentVars(w, idx)
				perceiveSubstrate(ctx, idx)
			}
		})
	}
}
