package kernel

import (
	"testing"

	"galatea/engine/internal/kernel/systems"
	"galatea/engine/internal/kernel/world"
)

// Males cap their gametes with max_sperm_packs_formula and females with
// max_eggs_formula (legacy MaximoPaquetes / MaximoHuevos).
func TestGameteMaximumIsPerSex(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	if _, err := db.Conn.Exec(
		"INSERT INTO reproduction (id, max_eggs_formula, max_sperm_packs_formula) VALUES (1, '7', '3') " +
			"ON CONFLICT(id) DO UPDATE SET max_eggs_formula='7', max_sperm_packs_formula='3'"); err != nil {
		t.Fatal(err)
	}
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	w := e.World
	male := w.AddAgent()
	w.Agents.Sex[male] = world.SexMale
	female := w.AddAgent()
	w.Agents.Sex[female] = world.SexFemale

	systems.EvalRefValues(w, male, e.Registry, e.Eval, e.EnvBuilder, e.agentRef)
	if e.agentRef.MaxGametes != 3 {
		t.Errorf("male MaxGametes = %d, want 3 (max_sperm_packs_formula)", e.agentRef.MaxGametes)
	}
	systems.EvalRefValues(w, female, e.Registry, e.Eval, e.EnvBuilder, e.agentRef)
	if e.agentRef.MaxGametes != 7 {
		t.Errorf("female MaxGametes = %d, want 7 (max_eggs_formula)", e.agentRef.MaxGametes)
	}
}
