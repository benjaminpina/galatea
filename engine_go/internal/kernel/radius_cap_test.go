package kernel

import (
	"math"
	"testing"

	"galatea/engine/internal/adapters/storage"
)

// Tests for project_info.max_perception_radius (PENDIENTES ítem 25).

func setRadiusCap(t *testing.T, db *storage.DB, cells int) {
	t.Helper()
	if err := storage.NewProjectInfoRepo(db).SetMaxPerceptionRadius(cells); err != nil {
		t.Fatal(err)
	}
}

// The loader reads the cap; the default (0) means no cap.
func TestRadiusCapLoadedIntoConfig(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	if got := e.World.Config.MaxPerceptionRadius; got != 0 {
		t.Fatalf("default cap = %v, want 0 (none)", got)
	}
	setRadiusCap(t, db, 7)
	e, err = Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	if got := e.World.Config.MaxPerceptionRadius; got != 7 {
		t.Fatalf("cap = %v, want 7", got)
	}
}

// Without a cap the query bound of a dynamic radius is the grid diagonal; with
// a cap it is the cap (or less).
func TestRadiusCapBoundsDynamicQuery(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	insertAgentAttr(t, db, protoFemaleID, protoMaleID, "100", "ContenderAge")
	_, e := pairTendency(t, db, 2, 0)
	cfg := e.World.Config
	diag := math.Hypot(float64(cfg.GridWidth), float64(cfg.GridHeight))
	maxBound := func() float64 {
		m := 0.0
		for _, b := range e.agentDyn.PerceiverBound {
			m = math.Max(m, b)
		}
		return m
	}
	if got := maxBound(); got != diag {
		t.Fatalf("uncapped bound = %v, want diagonal %v", got, diag)
	}
	setRadiusCap(t, db, 6)
	_, e = pairTendency(t, db, 2, 0)
	for p, b := range e.agentDyn.PerceiverBound {
		if b > 6 {
			t.Errorf("perceiver %d bound = %v, want <= 6", p, b)
		}
	}
	if got := maxBound(); got != 6 {
		t.Errorf("capped bound = %v, want 6", got)
	}
}

// A dynamic radius larger than the cap is clipped to it; a smaller one is not.
func TestRadiusCapClipsDynamicAgentRadius(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	insertAgentAttr(t, db, protoFemaleID, protoMaleID, "100", "ContenderAge")
	// Uncapped (same as TestAgentRadiusDynamicDependsOnContender): perceived.
	if got, _ := pairTendency(t, db, 20, 25); got != 5 {
		t.Fatalf("uncapped: tendency=%d, want 5", got)
	}
	setRadiusCap(t, db, 10)
	// Radius 25 is clipped to 10: a contender at distance 20 is not perceived.
	if got, _ := pairTendency(t, db, 20, 25); got != 0 {
		t.Errorf("cap 10, radius 25, dist 20: tendency=%d, want 0", got)
	}
	// At distance 8 it still is: 100/8 = 12.
	if got, _ := pairTendency(t, db, 8, 25); got != 12 {
		t.Errorf("cap 10, radius 25, dist 8: tendency=%d, want 12", got)
	}
	// A radius below the cap is untouched: radius 5 < dist 8.
	if got, _ := pairTendency(t, db, 8, 5); got != 0 {
		t.Errorf("radius 5, dist 8: tendency=%d, want 0", got)
	}
}

// A constant radius larger than the cap is clipped too.
func TestRadiusCapClipsConstantAgentRadius(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	insertAgentAttr(t, db, protoFemaleID, protoMaleID, "80", "30")
	if got, _ := pairTendency(t, db, 20, 0); got != 4 {
		t.Fatalf("uncapped: tendency=%d, want 4", got)
	}
	setRadiusCap(t, db, 10)
	if got, _ := pairTendency(t, db, 20, 0); got != 0 {
		t.Errorf("cap 10, constant radius 30, dist 20: tendency=%d, want 0", got)
	}
	if got, _ := pairTendency(t, db, 10, 0); got != 8 {
		t.Errorf("cap 10, dist 10: tendency=%d, want 8", got)
	}
}

// Constant substrate radii (the precomputed field) are clipped.
func TestRadiusCapClipsSubstrateRows(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	insertAttr(t, db, idGrass, nil, nil, "2", "30")
	setRadiusCap(t, db, 9)
	_, cfg, reg, eval := builderEnv(t, db)
	rows, _, err := loadSubstrateAttr(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range rows {
		if r.substrateIdx == 0 {
			found = true
			if r.radius != 9 {
				t.Errorf("row radius = %v, want 9", r.radius)
			}
		}
	}
	if !found {
		t.Fatal("no row for Grass")
	}
}
