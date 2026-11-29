package world

import "testing"

// RemoveAgent moves the last agent into the vacated slot; its gamete
// endowment must move with it, and a recycled slot must start without the
// previous occupant's gonad state.
func TestRemoveAgentKeepsGameteReserveWithAgent(t *testing.T) {
	cfg := testConfig()
	w := New(cfg)
	nn := cfg.NumNutrients
	for i := 0; i < 3; i++ {
		idx := w.AddAgent()
		w.Agents.GametesCount[idx] = int32(i + 1)
		for n := 0; n < nn; n++ {
			w.Agents.GameteReserve[idx*nn+n] = int32(100*(i+1) + n)
		}
	}
	w.RemoveAgent(0) // agent 2 (count 3) moves to slot 0
	if w.Agents.GametesCount[0] != 3 {
		t.Fatalf("GametesCount[0] = %d, want 3", w.Agents.GametesCount[0])
	}
	for n := 0; n < nn; n++ {
		if got, want := w.Agents.GameteReserve[n], int32(300+n); got != want {
			t.Errorf("GameteReserve[0][%d] = %d, want %d", n, got, want)
		}
	}
	// The slot freed at the end holds the removed agent's data; a new agent
	// reusing it must not inherit it.
	idx := w.AddAgent()
	if idx != 2 {
		t.Fatalf("expected recycled slot 2, got %d", idx)
	}
	if w.Agents.GametesCount[idx] != 0 {
		t.Errorf("recycled slot GametesCount = %d, want 0", w.Agents.GametesCount[idx])
	}
	for n := 0; n < nn; n++ {
		if w.Agents.GameteReserve[idx*nn+n] != 0 {
			t.Errorf("recycled slot GameteReserve[%d] = %d, want 0", n, w.Agents.GameteReserve[idx*nn+n])
		}
	}
}

// A recycled slot must look exactly like a never-used one in memory, time
// counters, decision vectors and the rest of the per-agent state.
func TestAddAgentRecycledSlotIsClean(t *testing.T) {
	cfg := testConfig()
	w := New(cfg)
	a := w.Agents
	idx := w.AddAgent()
	w.AddAgent() // so removing idx 0 swaps data into the freed tail slot
	memSlots := cfg.NumSubstrates + cfg.NumResourceTypes + cfg.NumPrototypes
	for k := 0; k < memSlots; k++ {
		a.MemoryLastPerceived[idx*memSlots+k] = 7
		a.MemoryNumPerceived[idx*memSlots+k] = 7
		a.MemoryLastInteracted[idx*memSlots+k] = 7
		a.MemoryNumInteracted[idx*memSlots+k] = 7
	}
	for k := 0; k < cfg.NumBehaviors; k++ {
		a.MemoryLastBehavior[idx*cfg.NumBehaviors+k] = 7
		a.MemoryNumBehavior[idx*cfg.NumBehaviors+k] = 7
		a.VDecision[idx*cfg.NumBehaviors+k] = 7
	}
	for k := 0; k < 8; k++ {
		a.Tendencies[idx*8+k] = 7
	}
	a.TimeInStage[idx], a.TimeOnSubstrate[idx], a.TimeInInteraction[idx] = 5, 5, 5
	a.Decision[idx], a.LastOpponentAction[idx], a.Age[idx], a.Sex[idx] = 3, 2, 9, SexFemale
	a.Reserves[idx*cfg.NumNutrients] = 50

	w.RemoveAgent(0)
	n := w.AddAgent()
	if n != 1 {
		t.Fatalf("expected recycled slot 1, got %d", n)
	}
	for k := 0; k < memSlots; k++ {
		i := n*memSlots + k
		if a.MemoryLastPerceived[i] != -1 || a.MemoryLastInteracted[i] != -1 ||
			a.MemoryNumPerceived[i] != 0 || a.MemoryNumInteracted[i] != 0 {
			t.Fatalf("perception/interaction memory slot %d not clean", k)
		}
	}
	for k := 0; k < cfg.NumBehaviors; k++ {
		i := n*cfg.NumBehaviors + k
		if a.MemoryLastBehavior[i] != -1 || a.MemoryNumBehavior[i] != 0 || a.VDecision[i] != 0 {
			t.Fatalf("behavior memory/VDecision slot %d not clean", k)
		}
	}
	for k := 0; k < 8; k++ {
		if a.Tendencies[n*8+k] != 0 {
			t.Fatalf("tendency %d not clean", k)
		}
	}
	if a.TimeInStage[n] != 0 || a.TimeOnSubstrate[n] != 0 || a.TimeInInteraction[n] != 0 ||
		a.Decision[n] != 0 || a.LastOpponentAction[n] != 0 || a.Age[n] != 0 ||
		a.Sex[n] != 0 || a.Reserves[n*cfg.NumNutrients] != 0 {
		t.Fatal("scalar state not clean")
	}
}
