package jsonexchange

import (
	"fmt"
	"testing"

	"galatea/engine/internal/adapters/storage"
	"galatea/engine/internal/kernel/world"
)

// interactionsDB builds an empty project with one substrate, two nutrients, a
// stage and two prototypes. Ids are shifted on purpose so that name resolution
// is exercised (nothing may rely on id == position).
func interactionsDB(t *testing.T) *storage.DB {
	t.Helper()
	db, err := storage.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	for _, s := range []string{
		`INSERT INTO substrates (id, name) VALUES (7, 'Soil')`,
		`INSERT INTO nutrients (id, name) VALUES (5, 'Water'), (9, 'Food')`,
		`INSERT INTO stages (id, name) VALUES (3, 'Adult')`,
		`INSERT INTO prototypes (id, name, sex) VALUES (11, 'Male1', 'M'), (12, 'Fem1', 'F')`,
	} {
		if _, err := db.Conn.Exec(s); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

const interactionSetJSON = `{"schema_version":1,"type":"interaction_set",
 "substrate_interaction":[{"substrate":"Soil","perceiver_stage":"Adult","perceiver_prototype":null,"behavior_index":1,"formula":"2"}],
 "substrate_attractiveness":[{"substrate":"Soil","perceiver_stage":null,"perceiver_prototype":"Male1","attractiveness_formula":"3","radius_formula":"4"}],
 "source_interaction":[{"nutrient":"Food","perceiver_stage":null,"perceiver_prototype":null,"behavior_index":3,"formula":"5"}],
 "source_attractiveness":[{"nutrient":"Water","perceiver_stage":null,"perceiver_prototype":null,"attractiveness_formula":"6","radius_formula":"7"}],
 "agent_interaction":[{"observed_stage":null,"observed_prototype":"Fem1","perceiver_stage":"Adult","perceiver_prototype":null,"behavior_index":8,"formula":"9"}],
 "agent_attractiveness":[{"observed_stage":"Adult","observed_prototype":null,"perceiver_stage":null,"perceiver_prototype":"Male1","attractiveness_formula":"10","radius_formula":"11"}],
 "oviposition_interaction":[{"perceiver_stage":null,"perceiver_prototype":"Fem1","behavior_index":9,"formula":"12"}],
 "oviposition_attractiveness":[{"perceiver_stage":"Adult","perceiver_prototype":null,"attractiveness_formula":"13","radius_formula":"14"}]}`

func scalar(t *testing.T, db *storage.DB, q string) string {
	t.Helper()
	var s string
	if err := db.Conn.QueryRow(q).Scan(&s); err != nil {
		t.Fatalf("%s: %v", q, err)
	}
	return s
}

func TestImportInteractionsIntoEmptyProject(t *testing.T) {
	db := interactionsDB(t)
	res, err := ImportInteractions(db, writeFile(t, interactionSetJSON))
	if err != nil || res.Imported != 8 || res.Skipped != 0 || len(res.Errors) != 0 {
		t.Fatalf("import: %+v %v", res, err)
	}
	checks := map[string]string{
		`SELECT i.formula||'/'||i.behavior_index||'/'||s.name||'/'||COALESCE(i.perceiver_prototype_id,'null')
		   FROM interaction_substrates i JOIN stages s ON s.id=i.perceiver_stage_id`: "2/1/Adult/null",
		`SELECT a.attractiveness_formula||'/'||a.radius_formula||'/'||p.name||'/'||COALESCE(a.perceiver_stage_id,'null')
		   FROM attractiveness_substrates a JOIN prototypes p ON p.id=a.perceiver_prototype_id`: "3/4/Male1/null",
		`SELECT n.name||'/'||i.behavior_index||'/'||i.formula FROM interaction_sources i JOIN nutrients n ON n.id=i.nutrient_id`:                   "Food/3/5",
		`SELECT n.name||'/'||a.attractiveness_formula||'/'||a.radius_formula FROM attractiveness_sources a JOIN nutrients n ON n.id=a.nutrient_id`: "Water/6/7",
		`SELECT p.name||'/'||COALESCE(i.observed_stage_id,'null')||'/'||i.behavior_index||'/'||i.formula
		   FROM interaction_agents i JOIN prototypes p ON p.id=i.observed_prototype_id`: "Fem1/null/8/9",
		`SELECT s.name||'/'||COALESCE(a.observed_prototype_id,'null')||'/'||a.attractiveness_formula||'/'||a.radius_formula
		   FROM attractiveness_agents a JOIN stages s ON s.id=a.observed_stage_id`: "Adult/null/10/11",
		`SELECT p.name||'/'||i.behavior_index||'/'||i.formula
		   FROM interaction_oviposition_sites i JOIN prototypes p ON p.id=i.perceiver_prototype_id`: "Fem1/9/12",
		`SELECT s.name||'/'||a.attractiveness_formula||'/'||a.radius_formula
		   FROM attractiveness_oviposition_sites a JOIN stages s ON s.id=a.perceiver_stage_id`: "Adult/13/14",
	}
	for q, want := range checks {
		if got := scalar(t, db, q); got != want {
			t.Errorf("got %q, want %q for %s", got, want, q)
		}
	}

	// Re-import: every row is a duplicate and nothing changes.
	res, err = ImportInteractions(db, writeFile(t, interactionSetJSON))
	if err != nil || res.Imported != 0 || res.Skipped != 8 || len(res.Errors) != 0 {
		t.Fatalf("re-import: %+v %v", res, err)
	}
	if got := scalar(t, db, `SELECT COUNT(*) FROM interaction_agents`); got != "1" {
		t.Errorf("interaction_agents has %s rows after re-import", got)
	}
}

func TestImportInteractionsReportsBadRowsAndContinues(t *testing.T) {
	db := interactionsDB(t)
	// 2 nutrients: the axis has world.NumBehaviorsFor(2) entries.
	max := world.NumBehaviorsFor(2)
	body := fmt.Sprintf(`{"type":"interaction_set",
	 "substrate_interaction":[
	  {"substrate":"Nope","perceiver_stage":null,"perceiver_prototype":null,"behavior_index":0,"formula":"1"},
	  {"substrate":"Soil","perceiver_stage":"NoStage","perceiver_prototype":null,"behavior_index":0,"formula":"1"},
	  {"substrate":"Soil","perceiver_stage":null,"perceiver_prototype":"NoProto","behavior_index":0,"formula":"1"},
	  {"substrate":"Soil","perceiver_stage":null,"perceiver_prototype":null,"behavior_index":%d,"formula":"1"},
	  {"substrate":"Soil","perceiver_stage":null,"perceiver_prototype":null,"behavior_index":-1,"formula":"1"},
	  {"substrate":"Soil","perceiver_stage":null,"perceiver_prototype":null,"formula":"1"},
	  {"substrate":"Soil","perceiver_stage":null,"perceiver_prototype":null,"behavior_index":%d,"formula":"ok"}],
	 "source_attractiveness":[{"nutrient":"Gone","perceiver_stage":null,"perceiver_prototype":null}],
	 "agent_interaction":[{"observed_stage":"Ghost","perceiver_stage":null,"perceiver_prototype":null,"behavior_index":0}],
	 "oviposition_attractiveness":[{"perceiver_stage":null,"perceiver_prototype":null}]}`, max, max-1)
	res, err := ImportInteractions(db, writeFile(t, body))
	if err != nil {
		t.Fatal(err)
	}
	// Valid rows: the last substrate row (the axis maximum) and the site row.
	if res.Imported != 2 || len(res.Errors) != 8 {
		t.Fatalf("result: %+v", res)
	}
	if got := scalar(t, db, `SELECT formula FROM interaction_substrates`); got != "ok" {
		t.Errorf("stored formula %q", got)
	}
	// Defaults for omitted formulas.
	if got := scalar(t, db, `SELECT attractiveness_formula||'/'||radius_formula FROM attractiveness_oviposition_sites`); got != "0/5" {
		t.Errorf("defaults %q", got)
	}
	if _, err := ImportInteractions(db, writeFile(t, `{"type":"other"}`)); err == nil {
		t.Error("wrong type must fail")
	}
}
