package jsonexchange

import (
	"testing"

	"galatea/engine/internal/adapters/storage"
)

func TestImportProjectSettings(t *testing.T) {
	db, err := storage.OpenMemory()
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	repo := storage.NewProjectInfoRepo(db)
	if err := repo.Init("P", ""); err != nil {
		t.Fatal(err)
	}

	res, err := ImportProjectSettings(db, writeFile(t,
		`{"schema_version":1,"type":"project_settings","seed":42,"max_perception_radius":30}`))
	if err != nil || res.Imported != 2 || len(res.Errors) != 0 {
		t.Fatalf("import: %+v %v", res, err)
	}
	if p, _ := repo.Get(); p.Seed == nil || *p.Seed != 42 || p.MaxPerceptionRadius != 30 {
		t.Fatalf("stored: seed=%v cap=%d", p.Seed, p.MaxPerceptionRadius)
	}

	// Absent keys keep their value.
	if _, err := ImportProjectSettings(db, writeFile(t, `{"type":"project_settings"}`)); err != nil {
		t.Fatal(err)
	}
	if p, _ := repo.Get(); p.Seed == nil || *p.Seed != 42 || p.MaxPerceptionRadius != 30 {
		t.Fatalf("absent keys changed values: seed=%v cap=%d", p.Seed, p.MaxPerceptionRadius)
	}

	// Invalid values are reported, not applied, and do not abort.
	res, err = ImportProjectSettings(db, writeFile(t,
		`{"type":"project_settings","seed":-5,"max_perception_radius":-1}`))
	if err != nil || len(res.Errors) != 2 || res.Imported != 0 {
		t.Fatalf("invalid: %+v %v", res, err)
	}
	if p, _ := repo.Get(); p.Seed == nil || *p.Seed != 42 || p.MaxPerceptionRadius != 30 {
		t.Fatal("invalid values were applied")
	}

	// seed null clears it.
	if _, err := ImportProjectSettings(db, writeFile(t, `{"type":"project_settings","seed":null}`)); err != nil {
		t.Fatal(err)
	}
	if p, _ := repo.Get(); p.Seed != nil {
		t.Fatalf("seed not cleared: %v", *p.Seed)
	}

	if _, err := ImportProjectSettings(db, writeFile(t, `{"type":"other"}`)); err == nil {
		t.Error("wrong type must fail")
	}
}
