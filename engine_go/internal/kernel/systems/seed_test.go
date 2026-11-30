package systems

import (
	"testing"

	"galatea/engine/internal/kernel/rng"
)

// The genetic and roulette helpers draw only from the generator they receive.
func TestGeneticsHelpersAreSeedable(t *testing.T) {
	run := func(seed uint64) (sexes []uint8, picks []int, geno []float64) {
		r := rng.New(&seed)
		for i := 0; i < 50; i++ {
			sexes = append(sexes, DetermineSex(r, 50, 50))
			picks = append(picks, Roulette(r, []int32{3, 5, 7, 11}))
		}
		g := make([]float64, 20)
		dom := make([]uint8, 20)
		cfg := make([]LocusConfig, 10)
		for i := range cfg {
			cfg[i] = LocusConfig{MutationRateDom: 1, MutationRateRec: 1, MutationRangeDom: 1, MutationRangeRec: 1}
		}
		MutateCont(r, g, dom, 10, cfg)
		return sexes, picks, g
	}
	s1, p1, g1 := run(9)
	s2, p2, g2 := run(9)
	for i := range s1 {
		if s1[i] != s2[i] || p1[i] != p2[i] {
			t.Fatal("same seed gave different draws")
		}
	}
	for i := range g1 {
		if g1[i] != g2[i] {
			t.Fatal("same seed gave different mutations")
		}
	}
	s3, p3, _ := run(10)
	same := true
	for i := range s1 {
		if s1[i] != s3[i] || p1[i] != p3[i] {
			same = false
		}
	}
	if same {
		t.Error("different seeds gave identical draws")
	}
}
