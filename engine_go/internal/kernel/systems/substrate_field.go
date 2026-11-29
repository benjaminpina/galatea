package systems

import (
	"math/bits"
)

// SubstrateField holds the precomputed substrate-perception result for the
// CONSTANT case of the enfoque B optimization.
//
// The legacy ProveePercepcionesSustratos sweeps, for every agent and every
// tick, the square of cells around the agent within each substrate's perception
// radius, accumulating an Attractiveness/Distance tendency into the octant of
// the perceived cell and one interaction contribution per cell. That sweep is
// O(agents × radius² × ticks) and is one of the two hot spots the new engine
// exists to eliminate.
//
// When a substrate's attractiveness/radius formulas are CONSTANT (do not depend
// on agent/world state and are not stochastic), the entire sweep result for a
// given perceiver depends only on WHERE the agent stands, not on when. So we
// compute it ONCE at load time, per (perceiver, cell), and the hot path just
// reads it back and rotates the tendencies by the agent's heading.
//
// Tendencies are stored in ABSOLUTE angle buckets (0..7 clockwise from North,
// matching dirAngleTable), because they do not depend on heading. At runtime
// the agent's facing rotates each absolute bucket into the relative tendency
// slot (DirNW..DirSE), exactly as accumulateTendency would have via
// relativeDirection.
//
// The field carries the CONSTANT-case tendency (attractiveness→direction) and,
// when the substrate's interaction formulas are also constant, the interaction
// contribution to the behavior-probability average (legacy PromediaProbaDecision:
// one contribution per substrate cell in range; like TPromediador, zero values
// are not counted). Substrates whose attractiveness,
// radius, or interaction formulas are DYNAMIC are excluded from the field and
// handled by the per-agent branch in perceiveSubstrate.
//
// Memory: the arrays are sized by SLOTS, not perceivers. Perceivers whose
// constant rows are identical (the usual case when rows are "any perceiver")
// share one slot, and perceivers with no rows get no slot at all. See
// NewSharedSubstrateField and MemoryBytes.
type SubstrateField struct {
	// slotOf maps a perceiver index to its storage slot, or -1 when the
	// perceiver has no constant substrate rows (it contributes nothing).
	slotOf        []int32
	numPerceivers int // number of storage slots
	numBehaviors  int
	width         int
	height        int

	// tendAbs holds, per (perceiver, cell), the SUM of the non-zero
	// attractivenesses in each of the 8 absolute-angle buckets, and tendCount
	// how many there were (the TPromediador numerator and denominator).
	// Layout of both: [(perceiver*cells + cellY*width + cellX)*8 + absAngle].
	tendAbs   []int32
	tendCount []int32

	// interSum holds, per (perceiver, cell), the summed interaction weight per
	// behavior over all constant substrate cells in range. Layout:
	// [(perceiver*cells + cell)*numBehaviors + behavior].
	interSum []int32

	// interCount holds, per (perceiver, cell) and behavior, how many constant
	// substrate cells in range contributed a NON-ZERO weight (the
	// PromediaProbaDecision denominator for the field's share, since
	// TPromediador ignores zeros). Same layout as interSum.
	interCount []int32

	// perceivedMask holds, per (perceiver, cell), a bitmask of substrate indices
	// perceived within range from that cell (bit i set → substrate index i was
	// in radius). Layout: [(perceiver*cells + cell) * maskWords + word].
	// This lets the hot path mark substrate perception memory without a re-scan.
	perceivedMask []uint64
	maskWords     int
}

// HasSubstrateField reports whether a usable constant field was built.
func (f *SubstrateField) HasSubstrateField() bool {
	return f != nil && len(f.tendAbs) > 0
}

// MemoryBytes returns the heap held by the field's backing arrays.
func (f *SubstrateField) MemoryBytes() int {
	if f == nil {
		return 0
	}
	return 4*len(f.tendAbs) + 4*len(f.tendCount) + 4*len(f.interSum) + 4*len(f.interCount) + 8*len(f.perceivedMask)
}

// NewSubstrateField allocates a zeroed field with one slot per perceiver.
func NewSubstrateField(numPerceivers, numBehaviors, width, height, numSubstrates int) *SubstrateField {
	slotOf := make([]int, numPerceivers)
	for i := range slotOf {
		slotOf[i] = i
	}
	return NewSharedSubstrateField(slotOf, numPerceivers, numBehaviors, width, height, numSubstrates)
}

// NewSharedSubstrateField allocates a zeroed field with numSlots storage slots.
// slotOf[perceiver] is the slot that perceiver reads, or -1 for none. Writers
// (AddTendency, AddInteraction, MarkPerceivedSubstrate) take a perceiver index
// and write into its slot, so callers must write once per slot (through one
// representative perceiver), not once per perceiver.
func NewSharedSubstrateField(slotOf []int, numSlots, numBehaviors, width, height, numSubstrates int) *SubstrateField {
	numPerceivers := numSlots
	m := make([]int32, len(slotOf))
	for i, s := range slotOf {
		m[i] = int32(s)
	}
	cells := width * height
	maskWords := (numSubstrates + 63) / 64
	if maskWords < 1 {
		maskWords = 1
	}
	return &SubstrateField{
		slotOf:        m,
		numPerceivers: numPerceivers,
		numBehaviors:  numBehaviors,
		width:         width,
		height:        height,
		tendAbs:       make([]int32, numPerceivers*cells*8),
		tendCount:     make([]int32, numPerceivers*cells*8),
		interSum:      make([]int32, numPerceivers*cells*numBehaviors),
		interCount:    make([]int32, numPerceivers*cells*numBehaviors),
		perceivedMask: make([]uint64, numPerceivers*cells*maskWords),
		maskWords:     maskWords,
	}
}

// AddInteraction adds one substrate cell's per-behavior interaction contribution
// at the standpoint (perceiver, x, y). Each behavior's count grows only when its
// weight is non-zero (TPromediador ignores zeros). Values beyond numBehaviors
// are ignored.
func (f *SubstrateField) AddInteraction(perceiver, x, y int, perBehavior []int32) {
	base := f.cellBase(perceiver, x, y)
	if base < 0 {
		return
	}
	off := base * f.numBehaviors
	for b := 0; b < f.numBehaviors && b < len(perBehavior); b++ {
		if perBehavior[b] == 0 {
			continue
		}
		f.interSum[off+b] += perBehavior[b]
		f.interCount[off+b]++
	}
}

// MarkPerceivedSubstrate records that, from (perceiver, x, y), substrate index
// s was within perception range.
func (f *SubstrateField) MarkPerceivedSubstrate(perceiver, x, y, s int) {
	base := f.cellBase(perceiver, x, y)
	if base < 0 || s < 0 {
		return
	}
	word := s / 64
	if word >= f.maskWords {
		return
	}
	f.perceivedMask[base*f.maskWords+word] |= 1 << uint(s%64)
}

// cellBase returns the flat (perceiver, cell) base index, or -1 if out of range.
func (f *SubstrateField) cellBase(perceiver, x, y int) int {
	if perceiver < 0 || perceiver >= len(f.slotOf) {
		return -1
	}
	perceiver = int(f.slotOf[perceiver]) // storage slot
	if perceiver < 0 || perceiver >= f.numPerceivers {
		return -1
	}
	if x < 0 || x >= f.width || y < 0 || y >= f.height {
		return -1
	}
	return perceiver*(f.width*f.height) + y*f.width + x
}

// AddTendency accumulates an absolute-angle tendency at (perceiver, x, y). A
// zero weight is ignored (TPromediador does not count it).
func (f *SubstrateField) AddTendency(perceiver, x, y, absAngle int, weight int32) {
	base := f.cellBase(perceiver, x, y)
	if base < 0 || absAngle < 0 || absAngle >= 8 || weight == 0 {
		return
	}
	f.tendAbs[base*8+absAngle] += weight
	f.tendCount[base*8+absAngle]++
}

// applyTo folds the precomputed field for the agent standing at (x, y) into the
// perception accumulators: heading-rotated tendencies, constant interaction
// contributions, and substrate perception memory. It mirrors a per-agent
// substrate sweep (for the constant substrates) at O(8 + numBehaviors) cost.
func (f *SubstrateField) applyTo(ctx *PerceptionContext, idx, perceiver, x, y int) {
	base := f.cellBase(perceiver, x, y)
	if base < 0 {
		return
	}
	a := ctx.World.Agents
	cfg := ctx.World.Config
	aDir := a.Direction[idx]

	// Rotate absolute-angle sums and counts into the agent's relative slots.
	// They are averaged later with the dynamic contributions
	// (applyTendencyAverages).
	angAgent := dirAngleTable[aDir]
	tOff := base * 8
	for absAngle := 0; absAngle < 8; absAngle++ {
		n := f.tendCount[tOff+absAngle]
		if n == 0 {
			continue
		}
		relAngle := (absAngle - angAgent + 8) % 8
		slot := angleRelTable[relAngle]
		ctx.tendSum[slot] += f.tendAbs[tOff+absAngle]
		ctx.tendCount[slot] += n
	}

	// Fold the constant interaction contributions into the running behavior
	// average. The field stored, per behavior, the SUM and the count of non-zero
	// weights; adding both to the tick accumulators lets
	// applyInteractionAverages divide by the total (legacy PromediaProbaDecision).
	iOff := base * f.numBehaviors
	for b := 0; b < cfg.NumBehaviors && b < f.numBehaviors; b++ {
		ctx.interSum[b] += f.interSum[iOff+b]
		ctx.interCount[b] += f.interCount[iOff+b]
	}

	// Mark substrate perception memory for every substrate that was in range
	// from this cell (decoded from the precomputed bitmask, no re-scan).
	mOff := base * f.maskWords
	for word := 0; word < f.maskWords; word++ {
		w := f.perceivedMask[mOff+word]
		for w != 0 {
			b := bits.TrailingZeros64(w)
			s := word*64 + b
			markPerceived(ctx, cfg.MemSlotSubstrate(s))
			w &= w - 1 // clear lowest set bit
		}
	}
}

// AbsoluteAngleOf returns the absolute clockwise-from-North angle bucket (0..7)
// of the vector from (ax,ay) to (tx,ty), or -1 if the points coincide. It is
// the heading-independent counterpart used when precomputing the field.
func AbsoluteAngleOf(ax, ay, tx, ty float64) int {
	dx := tx - ax
	dy := ty - ay
	if dx == 0 && dy == 0 {
		return -1
	}
	absDir := computeAbsoluteDirection(dx, dy)
	return dirAngleTable[absDir]
}

// SubstrateEuclid is the distance helper used by the precompute. It is the same
// rounded legacy Distancia the hot path uses, so the precomputed field and the
// per-agent sweep agree.
func SubstrateEuclid(x1, y1, x2, y2 int) float64 {
	return distance(float64(x1), float64(y1), float64(x2), float64(y2))
}
