package kernel

import (
	"testing"

	"galatea/engine/internal/adapters/storage"
)

// setInitialFormulas writes the metabolism initial_formula of nutrient 1
// (Water) and 2 (Sugar) in the setupTestDB project.
func setInitialFormulas(t *testing.T, db *storage.DB, water, sugar string) {
	t.Helper()
	for nut, f := range map[int]string{1: water, 2: sugar} {
		if _, err := db.Conn.Exec(
			`INSERT INTO metabolism (nutrient_id, initial_formula) VALUES (?, ?)
			 ON CONFLICT(nutrient_id) DO UPDATE SET initial_formula = excluded.initial_formula`,
			nut, f); err != nil {
			t.Fatal(err)
		}
	}
}

func reservesOf(t *testing.T, e *Engine, agent, nut int) int32 {
	t.Helper()
	return e.World.Agents.Reserves[agent*e.World.Config.NumNutrients+nut]
}

// A plain integer formula still applies to every initial agent, and a
// formula that is not a plain integer (here a decimal, which the old parser
// turned into 50) is evaluated and rounded like the legacy Calculate.GetInt.
func TestInitialReservesFromFormula(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	setInitialFormulas(t, db, "80", "30.5+0.1*10") // 31.5 -> 32
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if e.World.Agents.Count == 0 {
		t.Fatal("no initial agents")
	}
	for i := 0; i < e.World.Agents.Count; i++ {
		if got := reservesOf(t, e, i, 0); got != 80 {
			t.Errorf("agent %d water = %d, want 80", i, got)
		}
		if got := reservesOf(t, e, i, 1); got != 32 {
			t.Errorf("agent %d sugar = %d, want 32 (rounded)", i, got)
		}
	}
}

// Without a metabolism row the default is 50.
func TestInitialReservesDefaultWithoutMetabolism(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for i := 0; i < e.World.Agents.Count; i++ {
		for n := 0; n < 2; n++ {
			if got := reservesOf(t, e, i, n); got != 50 {
				t.Errorf("agent %d nutrient %d = %d, want 50", i, n, got)
			}
		}
	}
}

// The formula sees the agent's variables: Age differs per agent, and a later
// nutrient sees the reserve already set for an earlier one (legacy order).
func TestInitialReservesUseAgentVariablesAndOrder(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	if _, err := db.Conn.Exec("UPDATE environment_agents SET age = id * 10"); err != nil {
		t.Fatal(err)
	}
	setInitialFormulas(t, db, "Age + 5", "ReserveWater * 2")
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	seen := map[int32]bool{}
	for i := 0; i < e.World.Agents.Count; i++ {
		age := e.World.Agents.Age[i]
		water, sugar := reservesOf(t, e, i, 0), reservesOf(t, e, i, 1)
		if water != age+5 {
			t.Errorf("agent %d water = %d, want Age+5 = %d", i, water, age+5)
		}
		if sugar != water*2 {
			t.Errorf("agent %d sugar = %d, want 2*water = %d", i, sugar, water*2)
		}
		seen[water] = true
	}
	if len(seen) < 2 {
		t.Errorf("reserves did not vary with age: %v", seen)
	}
}

// A random formula is evaluated once per agent, so agents differ.
func TestInitialReservesRandomPerAgent(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	setInitialFormulas(t, db, "Random() * 100000", "10")
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	seen := map[int32]bool{}
	for i := 0; i < e.World.Agents.Count; i++ {
		seen[reservesOf(t, e, i, 0)] = true
	}
	if len(seen) < 2 {
		t.Errorf("random initial reserve gave the same value to all %d agents", e.World.Agents.Count)
	}
}

// A formula that fails to evaluate falls back to the default instead of
// leaving the agent at 0.
func TestInitialReservesInvalidFormulaFallsBack(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	setInitialFormulas(t, db, "1 / 0 +", "7")
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if got := reservesOf(t, e, 0, 0); got != 50 {
		t.Errorf("invalid formula water = %d, want default 50", got)
	}
	if got := reservesOf(t, e, 0, 1); got != 7 {
		t.Errorf("sugar = %d, want 7", got)
	}
}
