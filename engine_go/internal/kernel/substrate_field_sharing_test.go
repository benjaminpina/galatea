package kernel

import "testing"

// Perceivers with identical effective rows share a slot; perceivers with no
// effective rows get none; different rows get different slots.
func TestGroupSubstrateRowsSharesIdenticalPerceivers(t *testing.T) {
	vec := []int32{0, 0, 5}
	rows := []substrateAttrRow{
		// Perceivers 0, 1 and 3 have the same row.
		{substrateIdx: 1, perceiverIdx: 0, attr: 10, radius: 5, interVec: vec},
		{substrateIdx: 1, perceiverIdx: 1, attr: 10, radius: 5, interVec: vec},
		{substrateIdx: 1, perceiverIdx: 3, attr: 10, radius: 5, interVec: vec},
		// Perceiver 2 differs in radius.
		{substrateIdx: 1, perceiverIdx: 2, attr: 10, radius: 7, interVec: vec},
		// Perceiver 4 only has a row that adds nothing (negative radius).
		{substrateIdx: 1, perceiverIdx: 4, attr: 10, radius: -1, interVec: vec},
		// Perceiver 5 has no row at all.
	}
	slotOf, numSlots, reps := groupSubstrateRows(rows, 6)
	if numSlots != 2 {
		t.Fatalf("numSlots = %d, want 2", numSlots)
	}
	if slotOf[0] != slotOf[1] || slotOf[0] != slotOf[3] {
		t.Errorf("perceivers 0,1,3 should share a slot: %v", slotOf)
	}
	if slotOf[2] == slotOf[0] || slotOf[2] < 0 {
		t.Errorf("perceiver 2 needs its own slot: %v", slotOf)
	}
	if slotOf[4] != -1 || slotOf[5] != -1 {
		t.Errorf("perceivers without effective rows must get -1: %v", slotOf)
	}
	wantReps := []bool{true, false, true, false, false, false}
	for p, w := range wantReps {
		if reps[p] != w {
			t.Errorf("reps[%d] = %v, want %v", p, reps[p], w)
		}
	}
}

// A row with radius 0 perceives the agent's own cell (legacy Dist <= Rad), so
// it is effective; only a negative radius adds nothing.
func TestSubstrateRadiusZeroIsEffective(t *testing.T) {
	vec := []int32{0, 0, 5}
	if !effectiveSubstrateRow(substrateAttrRow{substrateIdx: 1, radius: 0, interVec: vec}) {
		t.Error("radius 0 with an interaction vector must be effective")
	}
	if effectiveSubstrateRow(substrateAttrRow{substrateIdx: 1, radius: -1, interVec: vec}) {
		t.Error("negative radius must not be effective")
	}
}
