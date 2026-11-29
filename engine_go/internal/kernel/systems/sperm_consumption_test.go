package systems

import (
	"testing"

	"galatea/engine/internal/kernel/world"
)

func spermFemale(t *testing.T, packReserve, paternity int32) (*world.World, int) {
	t.Helper()
	cfg := testCfg()
	w := world.New(cfg)
	f := w.AddAgent()
	w.Agents.Sex[f] = world.SexFemale
	res := make([]int32, cfg.NumNutrients)
	for n := range res {
		res[n] = packReserve
	}
	w.Agents.AddSpermPack(f, world.SpermPack{Reserves: res, Paternity: paternity})
	return w, f
}

// The female's reserve never exceeds her maximum through pack consumption;
// the excess taken from the pack is lost.
func TestSpermConsumptionCapsFemaleAtMaxReserve(t *testing.T) {
	w, f := spermFemale(t, 100, 100)
	nn := w.Config.NumNutrients
	ref := NewAgentRef(nn, w.Config.NumBehaviors)
	for n := 0; n < nn; n++ {
		ref.MaxReserves[n] = 50
		w.Agents.Reserves[f*nn+n] = 45
	}
	SpermConsumption(w, f, ReproductionConfig{ConsumptionRate: 0.5}, ref)
	for n := 0; n < nn; n++ {
		if got := w.Agents.Reserves[f*nn+n]; got != 50 {
			t.Errorf("nutrient %d: reserve %d, want capped at 50", n, got)
		}
		if got := w.Agents.SpermPacks[f][0].Reserves[n]; got != 50 {
			t.Errorf("nutrient %d: pack %d, want 50 (50 taken, excess lost)", n, got)
		}
	}
	// A reserve already above the maximum is not reduced.
	w.Agents.Reserves[f*nn] = 70
	SpermConsumption(w, f, ReproductionConfig{ConsumptionRate: 0.5}, ref)
	if got := w.Agents.Reserves[f*nn]; got != 70 {
		t.Errorf("reserve above max was changed to %d", got)
	}
}

// Rounding follows the legacy Round(x*rate); the 1-unit floor applies only to
// the tail, and packs deplete in finite time.
func TestSpermConsumptionRoundingAndFiniteDepletion(t *testing.T) {
	if got := spermStep(100, 0.1); got != 10 {
		t.Errorf("spermStep(100, 0.1) = %d, want 10", got)
	}
	if got := spermStep(25, 0.1); got != 2 { // 2.5 rounds to even
		t.Errorf("spermStep(25, 0.1) = %d, want 2", got)
	}
	if got := spermStep(3, 0.1); got != 1 { // Round gives 0, floor of 1
		t.Errorf("spermStep(3, 0.1) = %d, want 1", got)
	}
	if got := spermStep(0, 0.1); got != 0 {
		t.Errorf("spermStep(0, 0.1) = %d, want 0", got)
	}
	if got := spermStep(1, 5); got != 1 {
		t.Errorf("spermStep must not exceed x, got %d", got)
	}

	w, f := spermFemale(t, 500, 1000)
	nn := w.Config.NumNutrients
	ref := NewAgentRef(nn, w.Config.NumBehaviors)
	for n := 0; n < nn; n++ {
		ref.MaxReserves[n] = 1 << 30
	}
	cfg := ReproductionConfig{ConsumptionRate: 0.1, SpermDegradation: 0.05}
	for tick := 0; tick < 5000 && w.Agents.SpermPackCount(f) > 0; tick++ {
		SpermConsumption(w, f, cfg, ref)
	}
	if c := w.Agents.SpermPackCount(f); c != 0 {
		t.Fatalf("pack not depleted in 5000 ticks (%d left)", c)
	}
}
