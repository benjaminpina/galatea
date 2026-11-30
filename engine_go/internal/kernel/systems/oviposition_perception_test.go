package systems

import (
	"testing"

	"galatea/engine/internal/kernel/world"
)

// placeSiteAndSource puts an agent at (25,25) facing north, a nutrient source
// and an oviposition site both within the perception radius.
func placeSiteAndSource(w *world.World) int {
	cfg := w.Config
	w.Resources.PosX[0], w.Resources.PosY[0] = 25, 24 // north
	w.Resources.TypeID[0] = 0
	w.Resources.Level[0], w.Resources.Quality[0] = 50, 10
	w.Resources.PosX[1], w.Resources.PosY[1] = 25, 22 // north, farther
	w.Resources.TypeID[1] = world.ResourceTypeOvipositionSite
	w.Resources.Level[1], w.Resources.MaxLevel[1] = 0, 5
	w.Resources.Count = 2
	idx := w.AddAgent()
	w.Agents.PosX[idx], w.Agents.PosY[idx] = 25, 25
	w.Agents.Direction[idx] = 2
	w.Agents.Speed[idx] = 1
	w.Agents.StageID[idx] = 0
	w.Agents.Reserves[idx*cfg.NumNutrients] = 50
	return idx
}

// Item 29: oviposition sites must not panic perceiveResources even when the
// radius/attractiveness arrays have no row for them (negative TypeID).
func TestPerceiveSiteWithoutRowDoesNotPanic(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	idx := placeSiteAndSource(w)
	ctx := setupPerceptionContext(w) // arrays without the extra site row
	Perceive(ctx, idx)
	if w.Agents.Tendencies[idx*8+DirN] <= 0 {
		t.Fatal("the nutrient source must still attract")
	}
}

// Item 29: sites use the extra row (legacy dynamic element 5): attractiveness
// feeds the tendencies and the interaction row feeds VDecision.
func TestPerceiveSiteUsesExtraRow(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	idx := placeSiteAndSource(w)
	ctx := setupPerceptionContext(w)
	rows := cfg.NumResourceTypes + 1
	ctx.ResourceRadii = make([]float64, rows*cfg.NumPrototypes)
	ctx.ResourceAttr = make([]int32, rows*cfg.NumPrototypes)
	for i := range ctx.ResourceRadii {
		ctx.ResourceRadii[i] = 10
	}
	// Sources attract nothing; only the site row (index NumResourceTypes) does.
	siteKey := cfg.NumResourceTypes*cfg.NumPrototypes + 0
	ctx.ResourceAttr[siteKey] = 40
	oviposit := 1 // Rest: not gated by contiguity filters.
	if err := ctx.Formulas.Compile(InteractionKeySource(cfg.NumResourceTypes, 0, oviposit), "9"); err != nil {
		t.Fatal(err)
	}
	Perceive(ctx, idx)
	if got := w.Agents.Tendencies[idx*8+DirN]; got <= 0 {
		t.Fatalf("forward tendency = %d, want > 0 from the site attractiveness", got)
	}
	if got := w.Agents.VDecision[idx*cfg.NumBehaviors+oviposit]; got != 9 {
		t.Fatalf("Rest VDecision = %d, want 9 from the site interaction row", got)
	}
}
