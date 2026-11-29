package kernel

import (
	"testing"

	"galatea/engine/internal/kernel/systems"
)

// Legacy keeps one cell per (observed, perceiver) pair; "Inicializar" only
// pre-fills cells that later edits overwrite. So a specific row REPLACES the
// "Any" row (attractiveness, radius and constant/dynamic flag), never adds.

// countSubstrateRows returns the field rows of one (substrate, perceiver) pair.
func countSubstrateRows(rows []substrateAttrRow, s, p int) (n int, last substrateAttrRow) {
	for _, r := range rows {
		if r.substrateIdx == s && r.perceiverIdx == p {
			n++
			last = r
		}
	}
	return
}

func TestSubstrateAttrSpecificReplacesAny(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	// Specific row inserted BEFORE the Any row: order must not matter.
	insertAttr(t, db, idGrass, nil, i64(protoMaleID), "8", "6")
	insertAttr(t, db, idGrass, nil, nil, "3", "4")
	_, cfg, reg, eval := builderEnv(t, db)
	rows, spec, err := loadSubstrateAttr(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}

	n, r := countSubstrateRows(rows, 0, perMale)
	if n != 1 || r.attr != 8 || r.radius != 6 {
		t.Errorf("Male/Grass: n=%d row=%+v, want one row attr=8 radius=6 (replace, not sum)", n, r)
	}
	for _, p := range []int{perStage, perFemale} {
		n, r := countSubstrateRows(rows, 0, p)
		if n != 1 || r.attr != 3 || r.radius != 4 {
			t.Errorf("perceiver %d/Grass: n=%d row=%+v, want the Any row attr=3 radius=4", p, n, r)
		}
	}
	if spec[perMale][0] != nil {
		t.Error("constant specific row must not leave a dynamic spec")
	}
}

// A constant specific row replaces a dynamic Any row, including its flag and
// without leaving the dynamic formula compiled.
func TestSubstrateAttrSpecificReplacesDynamicAny(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	insertAttr(t, db, idGrass, nil, nil, dynFormula, "4")
	insertAttr(t, db, idGrass, nil, i64(protoMaleID), "8", "6")
	_, cfg, reg, eval := builderEnv(t, db)
	rows, spec, err := loadSubstrateAttr(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}

	if spec[perMale][0] != nil {
		t.Errorf("Male/Grass spec = %+v, want nil (constant replaced dynamic)", spec[perMale][0])
	}
	if reg.Get(systems.SubstrateAttractKey(0, perMale)) != nil {
		t.Error("replaced dynamic formula is still compiled for Male/Grass")
	}
	if n, r := countSubstrateRows(rows, 0, perMale); n != 1 || r.attr != 8 {
		t.Errorf("Male/Grass: n=%d row=%+v, want attr=8", n, r)
	}
	if ds := spec[perFemale][0]; ds == nil || !ds.AttrDynamic {
		t.Errorf("Female/Grass spec = %+v, want AttrDynamic from the Any row", ds)
	}
}

func TestSubstrateAttrOnlyAnyExpandsToAll(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	insertAttr(t, db, idSand, nil, nil, "5", "7")
	_, cfg, reg, eval := builderEnv(t, db)
	rows, _, err := loadSubstrateAttr(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	for p := 0; p < cfg.NumPrototypes; p++ {
		if n, r := countSubstrateRows(rows, idxSand, p); n != 1 || r.attr != 5 || r.radius != 7 {
			t.Errorf("perceiver %d/Sand: n=%d row=%+v, want attr=5 radius=7", p, n, r)
		}
	}
}

func TestAgentAttrSpecificReplacesAny(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	// Specific first, then Any on both axes, then Any observed only.
	insertAgentAttr(t, db, protoFemaleID, protoMaleID, "8", "6")
	if _, err := db.Conn.Exec(`INSERT INTO attractiveness_agents
		(environment_id, attractiveness_formula, radius_formula) VALUES (1, '3', '4')`); err != nil {
		t.Fatal(err)
	}
	_, cfg, reg, eval := builderEnv(t, db)
	attr, radii, dyn, err := buildAgentAttractiveness(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	np := cfg.NumPrototypes
	if dyn != nil {
		t.Error("all-constant configuration must not create dynamic pairs")
	}
	if k := perFemale*np + perMale; attr[k] != 8 || radii[k] != 6 {
		t.Errorf("specific pair: attr=%d radius=%v, want 8 and 6", attr[k], radii[k])
	}
	for o := 0; o < np; o++ {
		for p := 0; p < np; p++ {
			if o == perFemale && p == perMale {
				continue
			}
			if k := o*np + p; attr[k] != 3 || radii[k] != 4 {
				t.Errorf("pair obs=%d per=%d: attr=%d radius=%v, want Any 3 and 4", o, p, attr[k], radii[k])
			}
		}
	}
}

func TestAgentAttrOnlyAny(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	if _, err := db.Conn.Exec(`INSERT INTO attractiveness_agents
		(environment_id, attractiveness_formula, radius_formula) VALUES (1, 'ContenderAge', '9')`); err != nil {
		t.Fatal(err)
	}
	_, cfg, reg, eval := builderEnv(t, db)
	_, radii, dyn, err := buildAgentAttractiveness(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	if dyn == nil {
		t.Fatal("dynamic Any row must produce dynamic pairs")
	}
	np := cfg.NumPrototypes
	for k := 0; k < np*np; k++ {
		if dyn.AttrKeys[k] == "" || radii[k] != 9 {
			t.Errorf("pair %d: attrKey=%q radius=%v, want dynamic with radius 9", k, dyn.AttrKeys[k], radii[k])
		}
	}
}

func TestSourceAttrSpecificReplacesAny(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	insertSourceAttr(t, db, 1, protoMaleID, "8", "6")
	if _, err := db.Conn.Exec(`INSERT INTO attractiveness_sources
		(environment_id, nutrient_id, attractiveness_formula, radius_formula) VALUES (1, 1, '3', '4')`); err != nil {
		t.Fatal(err)
	}
	_, cfg, reg, eval := builderEnv(t, db)
	attr, radii, _, err := buildResourceAttractiveness(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	if attr[perMale] != 8 || radii[perMale] != 6 {
		t.Errorf("specific: attr=%d radius=%v, want 8 and 6", attr[perMale], radii[perMale])
	}
	for _, p := range []int{perStage, perFemale} {
		if attr[p] != 3 || radii[p] != 4 {
			t.Errorf("perceiver %d: attr=%d radius=%v, want Any 3 and 4", p, attr[p], radii[p])
		}
	}
}

func TestSourceAttrOnlyAny(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	if _, err := db.Conn.Exec(`INSERT INTO attractiveness_sources
		(environment_id, nutrient_id, attractiveness_formula, radius_formula) VALUES (1, 1, '3', '4')`); err != nil {
		t.Fatal(err)
	}
	_, cfg, reg, eval := builderEnv(t, db)
	attr, radii, _, err := buildResourceAttractiveness(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	for p := 0; p < cfg.NumPrototypes; p++ {
		if attr[p] != 3 || radii[p] != 4 {
			t.Errorf("perceiver %d: attr=%d radius=%v, want 3 and 4", p, attr[p], radii[p])
		}
	}
}
