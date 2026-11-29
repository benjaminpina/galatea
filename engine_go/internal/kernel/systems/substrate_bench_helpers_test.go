package systems

import "galatea/engine/internal/kernel/world"

// benchBuildField builds the field for the benchmark world: one constant
// substrate row (substrate 1) that applies identically to every perceiver, so
// all perceivers share a single slot (what buildSubstrateAttractiveness does
// for "any perceiver" rows).
func benchBuildField(w *world.World) *SubstrateField {
	cfg := w.Config
	slotOf := make([]int, cfg.NumPrototypes) // all zero: one shared slot
	f := NewSharedSubstrateField(slotOf, 1, cfg.NumBehaviors, cfg.GridWidth, cfg.GridHeight, cfg.NumSubstrates)
	fillBenchField(f, w, []int{0}) // write once, through the representative
	return f
}

// benchBuildFieldPerPerceiver builds the pre-optimization layout (one slot per
// perceiver) to quantify the memory the sharing saves.
func benchBuildFieldPerPerceiver(w *world.World) *SubstrateField {
	cfg := w.Config
	f := NewSubstrateField(cfg.NumPrototypes, cfg.NumBehaviors, cfg.GridWidth, cfg.GridHeight, cfg.NumSubstrates)
	all := make([]int, cfg.NumPrototypes)
	for i := range all {
		all[i] = i
	}
	fillBenchField(f, w, all)
	return f
}
