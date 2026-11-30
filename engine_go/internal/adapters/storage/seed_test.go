package storage

import "testing"

func TestProjectSeed(t *testing.T) {
	db := mustOpenMemory(t)
	repo := NewProjectInfoRepo(db)
	if err := repo.Init("P", ""); err != nil {
		t.Fatal(err)
	}
	if p, err := repo.Get(); err != nil || p.Seed != nil {
		t.Fatalf("default = %+v, %v; want nil seed", p, err)
	}
	s := uint64(42)
	if err := repo.SetSeed(&s); err != nil {
		t.Fatal(err)
	}
	if p, _ := repo.Get(); p.Seed == nil || *p.Seed != 42 {
		t.Fatalf("stored = %v, want 42", p.Seed)
	}
	zero := uint64(0)
	if err := repo.SetSeed(&zero); err != nil {
		t.Fatal(err)
	}
	if p, _ := repo.Get(); p.Seed == nil || *p.Seed != 0 {
		t.Fatalf("seed 0 must be kept, got %v", p.Seed)
	}
	big := uint64(1) << 63
	if err := repo.SetSeed(&big); err == nil {
		t.Error("seed above MaxInt64 must be rejected")
	}
	if err := repo.SetSeed(nil); err != nil {
		t.Fatal(err)
	}
	if p, _ := repo.Get(); p.Seed != nil {
		t.Fatalf("cleared seed = %v, want nil", p.Seed)
	}
	if _, err := db.Conn.Exec("UPDATE project_info SET seed = -1"); err == nil {
		t.Error("negative seed must violate the CHECK")
	}
	// A database created before the column existed gets it on open.
	if _, err := db.Conn.Exec(`ALTER TABLE project_info DROP COLUMN seed`); err != nil {
		t.Fatal(err)
	}
	if err := db.ensureColumns(); err != nil {
		t.Fatal(err)
	}
	if p, err := repo.Get(); err != nil || p.Seed != nil {
		t.Fatalf("after re-add = %+v, %v; want nil seed", p, err)
	}
}
