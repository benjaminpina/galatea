package storage

import "testing"

func TestProjectMaxPerceptionRadius(t *testing.T) {
	db := mustOpenMemory(t)
	repo := NewProjectInfoRepo(db)
	if err := repo.Init("P", ""); err != nil {
		t.Fatal(err)
	}
	p, err := repo.Get()
	if err != nil || p.MaxPerceptionRadius != 0 {
		t.Fatalf("default = %v, %v; want 0", p, err)
	}
	if err := repo.SetMaxPerceptionRadius(25); err != nil {
		t.Fatal(err)
	}
	if p, _ = repo.Get(); p.MaxPerceptionRadius != 25 {
		t.Fatalf("stored = %d, want 25", p.MaxPerceptionRadius)
	}
	if err := repo.SetMaxPerceptionRadius(-1); err == nil {
		t.Error("negative cap must be rejected")
	}
	// A database created before the column existed gets it on open.
	if _, err := db.Conn.Exec(`ALTER TABLE project_info DROP COLUMN max_perception_radius`); err != nil {
		t.Fatal(err)
	}
	if err := db.ensureColumns(); err != nil {
		t.Fatal(err)
	}
	if p, err = repo.Get(); err != nil || p.MaxPerceptionRadius != 0 {
		t.Fatalf("after re-add = %v, %v; want default 0", p, err)
	}
}
