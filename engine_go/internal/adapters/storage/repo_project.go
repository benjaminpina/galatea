package storage

import (
	"database/sql"
	"fmt"
	"math"
)

// ProjectInfoRepo provides operations for the project_info singleton.
type ProjectInfoRepo struct {
	db *DB
}

// NewProjectInfoRepo creates a new ProjectInfoRepo.
func NewProjectInfoRepo(db *DB) *ProjectInfoRepo {
	return &ProjectInfoRepo{db: db}
}

// Init creates the project info record. Call once when creating a new workspace.
func (r *ProjectInfoRepo) Init(name, description string) error {
	_, err := r.db.Conn.Exec(
		"INSERT INTO project_info (id, name, description) VALUES (1, ?, ?)",
		name, description,
	)
	if err != nil {
		return fmt.Errorf("project_info init: %w", err)
	}
	return nil
}

// Get retrieves the project info.
func (r *ProjectInfoRepo) Get() (*ProjectInfo, error) {
	p := &ProjectInfo{}
	var seed sql.NullInt64
	err := r.db.Conn.QueryRow(
		"SELECT name, description, max_perception_radius, seed, created_at, updated_at FROM project_info WHERE id = 1",
	).Scan(&p.Name, &p.Description, &p.MaxPerceptionRadius, &seed, &p.CreatedAt, &p.UpdatedAt)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("project_info get: %w", err)
	}
	if seed.Valid && seed.Int64 >= 0 {
		s := uint64(seed.Int64)
		p.Seed = &s
	}
	return p, nil
}

// Update modifies the project info.
func (r *ProjectInfoRepo) Update(name, description string) error {
	_, err := r.db.Conn.Exec(
		"UPDATE project_info SET name = ?, description = ?, updated_at = datetime('now') WHERE id = 1",
		name, description,
	)
	if err != nil {
		return fmt.Errorf("project_info update: %w", err)
	}
	return nil
}

// SetMaxPerceptionRadius sets the cap on perception radii, in cells (0 = none).
func (r *ProjectInfoRepo) SetMaxPerceptionRadius(cells int) error {
	if cells < 0 {
		return fmt.Errorf("project_info: max_perception_radius must be >= 0, got %d", cells)
	}
	_, err := r.db.Conn.Exec(
		"UPDATE project_info SET max_perception_radius = ?, updated_at = datetime('now') WHERE id = 1", cells,
	)
	if err != nil {
		return fmt.Errorf("project_info set max_perception_radius: %w", err)
	}
	return nil
}

// SetSeed stores the project's random seed. nil clears it (random runs).
// Seeds above math.MaxInt64 do not fit a SQLite integer and are rejected.
func (r *ProjectInfoRepo) SetSeed(seed *uint64) error {
	var v any
	if seed != nil {
		if *seed > math.MaxInt64 {
			return fmt.Errorf("project_info: seed must be <= %d, got %d", int64(math.MaxInt64), *seed)
		}
		v = int64(*seed)
	}
	_, err := r.db.Conn.Exec(
		"UPDATE project_info SET seed = ?, updated_at = datetime('now') WHERE id = 1", v,
	)
	if err != nil {
		return fmt.Errorf("project_info set seed: %w", err)
	}
	return nil
}
