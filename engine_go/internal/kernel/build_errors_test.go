package kernel

import (
	"strings"
	"testing"
)

// A database failure while loading a table must stop Build with an error that
// names the table, instead of silently starting with that table skipped. The
// run record is created only after loading, so no orphan run is left behind.
func TestBuildFailsWhenTableCannotBeRead(t *testing.T) {
	tables := []string{
		"custom_functions",
		"stage_tendencies",
		"interaction_agents",
		"prototype_combat",
		"attractiveness_agents",
		"attractiveness_sources",
		"attractiveness_substrates",
		"interaction_substrates",
		"stage_nutrient_requirements",
		"prototype_assignment_criteria",
	}
	for _, table := range tables {
		t.Run(table, func(t *testing.T) {
			db := setupTestDB(t)
			defer db.Close()
			if _, err := db.Conn.Exec("DROP TABLE " + table); err != nil {
				t.Fatalf("drop %s: %v", table, err)
			}
			_, err := Build(db, DefaultEngineConfig(1))
			if err == nil {
				t.Fatalf("Build succeeded with %s missing", table)
			}
			if !strings.Contains(err.Error(), table) {
				t.Errorf("error %q does not name table %s", err, table)
			}
			var runs int
			if err := db.Conn.QueryRow("SELECT COUNT(*) FROM sim_runs").Scan(&runs); err != nil {
				t.Fatal(err)
			}
			if runs != 0 {
				t.Errorf("failed Build left %d sim_runs rows", runs)
			}
		})
	}
}

// A missing reproduction row is not an error: Build falls back to defaults.
func TestBuildWithoutReproductionRowUsesDefaults(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	if _, err := db.Conn.Exec("DELETE FROM reproduction"); err != nil {
		t.Fatal(err)
	}
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	if e.ReproCfg.MaxGametes != 10 {
		t.Errorf("MaxGametes = %d, want default 10", e.ReproCfg.MaxGametes)
	}
}

// Stage and prototype tendencies stored by the editor (turn_index 0..7) are
// compiled under the engine slot. Before the engine schema matched the
// editor's, this query failed silently and no tendency was ever loaded.
func TestBuildLoadsTendencies(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	// turn_index 4 = Straight -> engine slot DirN (1); 0 = Reverse -> DirS (6).
	if _, err := db.Conn.Exec(
		`INSERT INTO stage_tendencies (stage_id, turn_index, formula) VALUES (1, 4, '7')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Conn.Exec(
		`INSERT INTO prototype_tendencies (prototype_id, turn_index, formula) VALUES (?, 0, '9')`,
		protoMaleID); err != nil {
		t.Fatal(err)
	}
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	for key, want := range map[string]int{"tendency.0.1": 7, "tendency.1.6": 9} {
		p := e.Registry.Get(key)
		if p == nil {
			t.Errorf("%s not compiled", key)
			continue
		}
		if got, err := e.Eval.RunProgramInt(p); err != nil || got != want {
			t.Errorf("%s = %d (err %v), want %d", key, got, err, want)
		}
	}
}
