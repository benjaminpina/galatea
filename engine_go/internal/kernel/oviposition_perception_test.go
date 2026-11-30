package kernel

import (
	"testing"

	"galatea/engine/internal/kernel/systems"
	"galatea/engine/internal/kernel/world"
)

// Item 29: a Tick with nutrient sources and oviposition sites inside the query
// radius must not panic (negative TypeID used to index the radius arrays).
func TestTickWithSourcesAndSitesNearby(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	w := e.World
	if w.Agents.Count == 0 {
		t.Skip("test database spawns no agents")
	}
	ax, ay := w.Agents.PosX[0], w.Agents.PosY[0]
	for i, typ := range []int32{0, world.ResourceTypeOvipositionSite} {
		s := w.Resources.Count
		w.Resources.Count++
		w.Resources.PosX[s], w.Resources.PosY[s] = ax+float64(i), ay
		w.Resources.TypeID[s] = typ
		w.Resources.Level[s], w.Resources.MaxLevel[s] = 1, 10
		e.ResourceGrid.Insert(int32(s), w.Resources.PosX[s], w.Resources.PosY[s])
	}
	for i := 0; i < 3; i++ {
		e.Tick()
	}
}

// Item 29: the oviposition-site tables fill the extra row (legacy row 5) of
// the attractiveness arrays and the interaction registry, with "Any" replaced
// by specific rows. Without rows the site row keeps its defaults.
func TestSiteRowLoadedFromTables(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	_, cfg, reg, eval := builderEnv(t, db)
	attr, radii, _, err := buildResourceAttractiveness(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	base := cfg.NumResourceTypes * cfg.NumPrototypes
	if len(attr) != base+cfg.NumPrototypes {
		t.Fatalf("len(attr) = %d, want %d (one extra row for sites)", len(attr), base+cfg.NumPrototypes)
	}
	for p := 0; p < cfg.NumPrototypes; p++ {
		if attr[base+p] != 0 || radii[base+p] != 15 {
			t.Fatalf("default site row: attr=%d radius=%v, want 0 and 15", attr[base+p], radii[base+p])
		}
	}
	if _, err := db.Conn.Exec(`INSERT INTO attractiveness_oviposition_sites
		(attractiveness_formula, radius_formula) VALUES ('3', '4')`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Conn.Exec(`INSERT INTO attractiveness_oviposition_sites
		(perceiver_prototype_id, attractiveness_formula, radius_formula) VALUES (?, '8', '6')`, protoMaleID); err != nil {
		t.Fatal(err)
	}
	attr, radii, _, err = buildResourceAttractiveness(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	if attr[base+perMale] != 8 || radii[base+perMale] != 6 {
		t.Errorf("specific: attr=%d radius=%v, want 8 and 6", attr[base+perMale], radii[base+perMale])
	}
	for _, p := range []int{perStage, perFemale} {
		if attr[base+p] != 3 || radii[base+p] != 4 {
			t.Errorf("perceiver %d: attr=%d radius=%v, want Any 3 and 4", p, attr[base+p], radii[base+p])
		}
	}
	// Nutrient rows are untouched.
	if attr[perMale] != 0 {
		t.Errorf("nutrient row changed: %d", attr[perMale])
	}

	oviposit := cfg.BehaviorIdx(world.BehOffOviposit)
	if _, err := db.Conn.Exec(`INSERT INTO interaction_oviposition_sites
		(behavior_index, formula) VALUES (?, '5')`, oviposit); err != nil {
		t.Fatal(err)
	}
	if err := compileInteractionSites(db, reg, cfg); err != nil {
		t.Fatal(err)
	}
	for p := 0; p < cfg.NumPrototypes; p++ {
		if reg.Get(systems.InteractionKeySource(cfg.NumResourceTypes, p, oviposit)) == nil {
			t.Errorf("perceiver %d: site interaction not compiled", p)
		}
	}
}
