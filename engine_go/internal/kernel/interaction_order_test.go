package kernel

import (
	"testing"

	"galatea/engine/internal/kernel/systems"
)

// Item 38: with duplicate rows for the same pair and behavior, the row with
// the highest id wins, because rows load in (Any first, then id) order and
// the last compiled formula replaces the earlier ones.
func TestInteractionDuplicateRowsHighestIDWins(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	_, cfg, reg, _ := builderEnv(t, db)
	const beh = 0
	for _, f := range []string{"1", "2", "3"} {
		if _, err := db.Conn.Exec(`INSERT INTO interaction_agents
			(observed_prototype_id, perceiver_prototype_id, behavior_index, formula)
			VALUES (?, ?, ?, ?)`, protoFemaleID, protoMaleID, beh, f); err != nil {
			t.Fatal(err)
		}
		if _, err := db.Conn.Exec(`INSERT INTO interaction_sources
			(nutrient_id, perceiver_prototype_id, behavior_index, formula)
			VALUES (1, ?, ?, ?)`, protoMaleID, beh, f); err != nil {
			t.Fatal(err)
		}
	}
	if err := compileInteractionAgents(db, reg, cfg); err != nil {
		t.Fatal(err)
	}
	if err := compileInteractionSources(db, reg, cfg); err != nil {
		t.Fatal(err)
	}
	o, p := perFemale, perMale
	if got := reg.Get(systems.InteractionKeyAgent(o, p, beh)); got == nil || got.Source != "3" {
		t.Errorf("agents: winner = %v, want formula 3", got)
	}
	if got := reg.Get(systems.InteractionKeySource(0, p, beh)); got == nil || got.Source != "3" {
		t.Errorf("sources: winner = %v, want formula 3", got)
	}
}
