package systems

import (
	"testing"

	"galatea/engine/internal/kernel/world"
)

// Item 40 (legacy CalculaMutacion*): with rate 1 an allele moves by exactly
// +Range or -Range (dominant or recessive parameters by its dominance); with
// rate 0 it never changes.
func TestMutateExactStepAndRate(t *testing.T) {
	r := testRng()
	cfg := []LocusConfig{{MutationRateDom: 1, MutationRateRec: 1, MutationRangeDom: 0.5, MutationRangeRec: 2}}
	seenUp, seenDown := false, false
	for i := 0; i < 200; i++ {
		g := []float64{10, 10}
		MutateCont(r, g, []uint8{1, 0}, 1, cfg)
		switch g[0] {
		case 10.5:
			seenUp = true
		case 9.5:
			seenDown = true
		default:
			t.Fatalf("dominant allele = %v, want 10±0.5", g[0])
		}
		if g[1] != 12 && g[1] != 8 {
			t.Fatalf("recessive allele = %v, want 10±2", g[1])
		}
		d := []int32{10, 10}
		MutateDisc(r, d, []uint8{1, 0}, 1, cfg)
		if (d[0] != 11 && d[0] != 9) || (d[1] != 12 && d[1] != 8) { // 0.5 rounds to 1.
			t.Fatalf("discrete = %v, want [10±1 10±2]", d)
		}
	}
	if !seenUp || !seenDown {
		t.Errorf("both signs must occur: up=%v down=%v", seenUp, seenDown)
	}
	zero := []LocusConfig{{MutationRangeDom: 5, MutationRangeRec: 5}}
	g := []float64{1, 2}
	d := []int32{1, 2}
	for i := 0; i < 100; i++ {
		MutateCont(r, g, []uint8{1, 0}, 1, zero)
		MutateDisc(r, d, []uint8{1, 0}, 1, zero)
	}
	if g[0] != 1 || g[1] != 2 || d[0] != 1 || d[1] != 2 {
		t.Errorf("rate 0 mutated: %v %v", g, d)
	}
}

// Item 40: FertilizeGametes applies the configured mutation. With rate 1 the
// offspring genotype differs from the plain cross; with rate 0 it equals it.
func TestFertilizeAppliesMutationRate(t *testing.T) {
	cfg := testCfg()
	run := func(rate float64) FertilizedEggGeno {
		w := world.New(cfg)
		f := item19Female(w, 1, 1) // all-zero genotypes: the cross is all zeros.
		rc, gc := item19Cfgs(cfg, 1)
		for i := 0; i < cfg.NumLoci; i++ {
			gc.LociCont[i] = LocusConfig{MutationRateDom: rate, MutationRateRec: rate, MutationRangeDom: 1, MutationRangeRec: 1}
			gc.LociDisc[i] = gc.LociCont[i]
		}
		if n := FertilizeGametes(w, f, 1, rc, gc); n != 1 {
			t.Fatalf("fertilized %d", n)
		}
		egg, _ := w.Agents.PopFertilizedEgg(f)
		return FertilizedEggGeno{egg.GenotypeCont, egg.GenotypeDisc}
	}
	for i := 0; i < 20; i++ {
		none := run(0)
		for k := range none.cont {
			if none.cont[k] != 0 || none.disc[k] != 0 {
				t.Fatalf("rate 0 changed the genotype: %v %v", none.cont, none.disc)
			}
		}
		all := run(1)
		for k := range all.cont {
			if all.cont[k] == 0 || all.disc[k] == 0 {
				t.Fatalf("rate 1 left allele %d unchanged: %v %v", k, all.cont, all.disc)
			}
		}
	}
}

type FertilizedEggGeno struct {
	cont []float64
	disc []int32
}
