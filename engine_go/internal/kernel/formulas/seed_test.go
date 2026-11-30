package formulas

import (
	"testing"

	"galatea/engine/internal/kernel/rng"
)

// Every stochastic formula function draws from the registry generator, so a
// seeded registry repeats its values and an unseeded one does not.
func TestStochasticFunctionsUseRegistrySeed(t *testing.T) {
	const src = "Random() + RandG(0, 1) + Dice(1000) + RandInt(1, 100000) + Bernoulli(0.5)"
	draw := func(seed *uint64) []float64 {
		reg := NewRegistry()
		reg.SetRand(rng.New(seed))
		if err := reg.Compile("f", src); err != nil {
			t.Fatal(err)
		}
		eval := NewEvaluator(64)
		out := make([]float64, 20)
		for i := range out {
			v, err := eval.RunProgramFloat(reg.Get("f"))
			if err != nil {
				t.Fatal(err)
			}
			out[i] = v
		}
		return out
	}
	equal := func(a, b []float64) bool {
		for i := range a {
			if a[i] != b[i] {
				return false
			}
		}
		return true
	}
	seed := uint64(7)
	if !equal(draw(&seed), draw(&seed)) {
		t.Error("same seed gave different formula values")
	}
	if equal(draw(nil), draw(nil)) {
		t.Error("unseeded registries gave the same formula values")
	}
}
