package kernel

import "testing"

// Nutrient IDs need not be contiguous or start at 1. After deleting Water
// (ID 1), Sugar (ID 2) is index 0, and every nutrient-keyed table must resolve
// through the same ID -> index mapping (metabolism, feeding gains, sources).
func TestNutrientNonContiguousIDs(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	if _, err := db.Conn.Exec("DELETE FROM nutrients WHERE id = 1"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Conn.Exec(
		"INSERT INTO nutrients (id, name, color, sort_order) VALUES (7, 'Protein', 0, 3)"); err != nil {
		t.Fatal(err)
	}
	// Nutrient IDs are now 2 (index 0) and 7 (index 1).
	for _, q := range []string{
		"INSERT INTO metabolism (nutrient_id, initial_formula) VALUES (2, '77')",
		"INSERT INTO metabolism (nutrient_id, initial_formula) VALUES (7, '88')",
		"INSERT INTO feeding_gains (nutrient_id, gain_formula) VALUES (7, '13')",
		`INSERT INTO environment_sources (environment_id, nutrient_id, name, pos_x, pos_y)
		 VALUES (1, 7, 'src', 3, 4)`,
	} {
		if _, err := db.Conn.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	cfg := e.World.Config
	if cfg.NumNutrients != 2 {
		t.Fatalf("NumNutrients = %d, want 2", cfg.NumNutrients)
	}
	for id, want := range map[int64]int{2: 0, 7: 1} {
		if idx, ok := cfg.NutrientIndex(id); !ok || idx != want {
			t.Errorf("NutrientIndex(%d) = %d,%v, want %d,true", id, idx, ok, want)
		}
	}
	if _, ok := cfg.NutrientIndex(1); ok {
		t.Error("NutrientIndex(1): deleted nutrient must not resolve")
	}
	if e.World.Agents.Count == 0 {
		t.Fatal("no initial agents")
	}
	if got := reservesOf(t, e, 0, 0); got != 77 {
		t.Errorf("initial reserve of nutrient ID 2 = %d, want 77", got)
	}
	if got := reservesOf(t, e, 0, 1); got != 88 {
		t.Errorf("initial reserve of nutrient ID 7 = %d, want 88", got)
	}
	if p := e.Registry.Get("feeding_gain.1"); p == nil {
		t.Error("feeding gain of nutrient ID 7 must be compiled under index 1")
	}
	if p := e.Registry.Get("feeding_gain.6"); p != nil {
		t.Error("feeding gain must not be keyed by ID-1")
	}
	found := false
	for i := 0; i < e.World.Resources.Count; i++ {
		if e.World.Resources.PosX[i] == 3 && e.World.Resources.PosY[i] == 4 {
			found = true
			if got := e.World.Resources.TypeID[i]; got != 1 {
				t.Errorf("source of nutrient ID 7: TypeID = %d, want 1", got)
			}
		}
	}
	if !found {
		t.Error("source not loaded")
	}
}
