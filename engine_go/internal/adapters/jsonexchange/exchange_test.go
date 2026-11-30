package jsonexchange

import (
	"os"
	"path/filepath"
	"testing"

	"galatea/engine/internal/adapters/storage"
)

func writeFile(t *testing.T, body string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "x.json")
	if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestImportPrototypesWithTendenciesAndMatrices(t *testing.T) {
	db, err := storage.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	p := writeFile(t, `{"schema_version":1,"type":"prototype_set","prototypes":[
	  {"name":"A","sex":"M","tendencies":[{"turn_index":4,"formula":"5"},{"turn_index":0,"formula":"0"}],
	   "combat":[{"action":1,"opponent_action":2,"formula":"7"}],
	   "courtship":[{"action":3,"opponent_action":1,"formula":"9"}]},
	  {"name":"Old","sex":"F"}]}`)
	res, err := ImportPrototypes(db, p)
	if err != nil || res.Imported != 2 || len(res.Errors) != 0 {
		t.Fatalf("import: %+v %v", res, err)
	}
	var f string
	if err := db.Conn.QueryRow(`SELECT t.formula FROM prototype_tendencies t JOIN prototypes p ON p.id=t.prototype_id
		WHERE p.name='A' AND t.turn_index=4`).Scan(&f); err != nil || f != "5" {
		t.Errorf("tendency: %q %v", f, err)
	}
	if err := db.Conn.QueryRow(`SELECT c.formula FROM prototype_combat c JOIN prototypes p ON p.id=c.prototype_id
		WHERE p.name='A' AND c.action=1 AND c.opponent_action=2`).Scan(&f); err != nil || f != "7" {
		t.Errorf("combat: %q %v", f, err)
	}
	if err := db.Conn.QueryRow(`SELECT c.formula FROM prototype_courtship c JOIN prototypes p ON p.id=c.prototype_id
		WHERE p.name='A' AND c.action=3 AND c.opponent_action=1`).Scan(&f); err != nil || f != "9" {
		t.Errorf("courtship: %q %v", f, err)
	}
	// A prototype without the new fields (older file) still imports with no rows.
	var n int
	db.Conn.QueryRow(`SELECT COUNT(*) FROM prototype_tendencies t JOIN prototypes p ON p.id=t.prototype_id WHERE p.name='Old'`).Scan(&n)
	if n != 0 {
		t.Errorf("old-format prototype got %d tendencies", n)
	}
	// Re-import skips by name.
	res, _ = ImportPrototypes(db, p)
	if res.Skipped != 2 || res.Imported != 0 {
		t.Errorf("re-import: %+v", res)
	}
}

func TestImportPrototypeRejectsBadTurnIndex(t *testing.T) {
	db, _ := storage.OpenMemory()
	defer db.Close()
	p := writeFile(t, `{"type":"prototype_set","prototypes":[{"name":"B","sex":"M","tendencies":[{"turn_index":9,"formula":"1"}]}]}`)
	res, _ := ImportPrototypes(db, p)
	if len(res.Errors) != 1 {
		t.Fatalf("expected one error, got %+v", res)
	}
}

func TestImportReproduction(t *testing.T) {
	db, err := storage.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if _, err := storage.NewNutrientRepo(db).Create("Water", 0, 0); err != nil {
		t.Fatal(err)
	}
	p := writeFile(t, `{"type":"reproduction_set","reproduction":{"max_eggs_formula":"42","paternity_formula":"7"},
	  "gamete_costs":[{"sex":"F","nutrient":"Water","cost_formula":"3"},{"sex":"M","nutrient":"Nope","cost_formula":"1"}]}`)
	for round := 0; round < 2; round++ { // second round: costs update in place
		res, err := ImportReproduction(db, p)
		if err != nil {
			t.Fatal(err)
		}
		if res.Imported != 2 || len(res.Errors) != 1 {
			t.Fatalf("round %d: %+v", round, res)
		}
	}
	var eggs, pat, perCycle, cost string
	if err := db.Conn.QueryRow(`SELECT max_eggs_formula, paternity_formula, eggs_per_cycle_formula FROM reproduction WHERE id=1`).
		Scan(&eggs, &pat, &perCycle); err != nil {
		t.Fatal(err)
	}
	if eggs != "42" || pat != "7" || perCycle != "1" {
		t.Errorf("reproduction = %q %q %q (absent key must keep default 1)", eggs, pat, perCycle)
	}
	if err := db.Conn.QueryRow(`SELECT cost_formula FROM gamete_costs WHERE sex='F'`).Scan(&cost); err != nil || cost != "3" {
		t.Errorf("gamete cost = %q %v", cost, err)
	}
	if _, err := ImportReproduction(db, writeFile(t, `{"type":"loci_set"}`)); err == nil {
		t.Error("wrong type must fail")
	}
}

func TestImportPrototypeAssignmentCriteria(t *testing.T) {
	db, _ := storage.OpenMemory()
	defer db.Close()
	p := writeFile(t, `{"type":"prototype_set","prototypes":[
	  {"name":"A","sex":"M","assignment_criteria":[
	    {"priority":2,"formula":"Age*2","operator":"<=","threshold":3.5},
	    {"priority":0,"formula":"Energy","operator":"!=","threshold":-1},
	    {"priority":5}]},
	  {"name":"Dup","sex":"F","assignment_criteria":[
	    {"priority":1,"formula":"1"},{"priority":1,"formula":"2"}]}]}`)
	res, err := ImportPrototypes(db, p)
	if err != nil || res.Imported != 2 || len(res.Errors) != 1 {
		t.Fatalf("import: %+v %v", res, err)
	}
	rows, err := db.Conn.Query(`SELECT c.priority, c.formula, c.operator, c.threshold
		FROM prototype_assignment_criteria c JOIN prototypes p ON p.id=c.prototype_id
		WHERE p.name='A' ORDER BY c.priority`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	type row struct {
		prio int
		f, o string
		th   float64
	}
	var got []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.prio, &r.f, &r.o, &r.th); err != nil {
			t.Fatal(err)
		}
		got = append(got, r)
	}
	want := []row{{0, "Energy", "!=", -1}, {2, "Age*2", "<=", 3.5}, {5, "0", ">", 0}}
	if len(got) != len(want) {
		t.Fatalf("got %v want %v", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("row %d: got %v want %v", i, got[i], want[i])
		}
	}
}
