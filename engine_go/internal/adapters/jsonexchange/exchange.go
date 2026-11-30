// Package jsonexchange provides JSON import/export for simulation components.
// It enables sharing of substrates, loci, and prototypes between projects.
package jsonexchange

import (
	"encoding/json"
	"fmt"
	"math"
	"os"

	"galatea/engine/internal/adapters/storage"
)

// SubstrateSetExport represents an exported set of substrates.
type SubstrateSetExport struct {
	SchemaVersion int                      `json:"schema_version"`
	Type          string                   `json:"type"`
	Substrates    []SubstrateExport        `json:"substrates"`
	Compositions  []MixedCompositionExport `json:"compositions"`
}

// SubstrateExport represents a single substrate in export format.
type SubstrateExport struct {
	Name      string `json:"name"`
	Color     int    `json:"color"`
	IsMixed   bool   `json:"is_mixed"`
	SortOrder int    `json:"sort_order"`
}

// MixedCompositionExport represents a composition entry.
type MixedCompositionExport struct {
	MixedName  string `json:"mixed_name"`
	SimpleName string `json:"simple_name"`
	Percentage int    `json:"percentage"`
}

// LociSetExport represents an exported set of genetic loci.
type LociSetExport struct {
	SchemaVersion int           `json:"schema_version"`
	Type          string        `json:"type"`
	Loci          []LocusExport `json:"loci"`
}

// LocusExport represents a single locus in export format.
type LocusExport struct {
	Name             string  `json:"name"`
	IsContinuous     bool    `json:"is_continuous"`
	DominantValue    float64 `json:"dominant_value"`
	RecessiveValue   float64 `json:"recessive_value"`
	MutationRateDom  float64 `json:"mutation_rate_dom"`
	MutationRateRec  float64 `json:"mutation_rate_rec"`
	MutationRangeDom float64 `json:"mutation_range_dom"`
	MutationRangeRec float64 `json:"mutation_range_rec"`
	SortOrder        int     `json:"sort_order"`
}

// PrototypeSetExport represents an exported set of prototypes.
type PrototypeSetExport struct {
	SchemaVersion int               `json:"schema_version"`
	Type          string            `json:"type"`
	Prototypes    []PrototypeExport `json:"prototypes"`
}

// PrototypeExport represents a single prototype in export format.
type PrototypeExport struct {
	Name                       string `json:"name"`
	Sex                        string `json:"sex"`
	Color                      int    `json:"color"`
	LongevityFormula           string `json:"longevity_formula"`
	RefractoryCombatFormula    string `json:"refractory_combat_formula"`
	RefractoryCourtshipFormula string `json:"refractory_courtship_formula"`
	SexRatioMalesFormula       string `json:"sex_ratio_males_formula"`
	SexRatioFemalesFormula     string `json:"sex_ratio_females_formula"`
	SortOrder                  int    `json:"sort_order"`
	// Optional: files written before item 22 do not have them.
	Tendencies []TendencyExport     `json:"tendencies,omitempty"`
	Combat     []StrategyCellExport `json:"combat,omitempty"`
	Courtship  []StrategyCellExport `json:"courtship,omitempty"`
	// Optional: files written before item 45 do not have it.
	AssignmentCriteria []AssignmentCriterionExport `json:"assignment_criteria,omitempty"`
}

// AssignmentCriterionExport is one prototype_assignment_criteria row: the
// ontogeny compares Formula against Threshold with Operator to pick the
// prototype on hatching; Priority orders the criteria.
type AssignmentCriterionExport struct {
	Priority  int      `json:"priority"`
	Formula   *string  `json:"formula"`
	Operator  *string  `json:"operator"`
	Threshold *float64 `json:"threshold"`
}

// TendencyExport is one relative-turn tendency formula (turn_index 0..7).
type TendencyExport struct {
	TurnIndex int    `json:"turn_index"`
	Formula   string `json:"formula"`
}

// StrategyCellExport is one cell of a combat or courtship strategy matrix.
type StrategyCellExport struct {
	Action         int    `json:"action"`
	OpponentAction int    `json:"opponent_action"`
	Formula        string `json:"formula"`
}

// ReproductionSetExport is the reproduction singleton plus the gamete costs,
// which refer to nutrients by name.
type ReproductionSetExport struct {
	SchemaVersion int                `json:"schema_version"`
	Type          string             `json:"type"`
	Reproduction  map[string]string  `json:"reproduction"`
	GameteCosts   []GameteCostExport `json:"gamete_costs"`
}

// GameteCostExport is the cost formula of one gamete of the given sex ('M' or
// 'F') for the nutrient with the given name.
type GameteCostExport struct {
	Sex         string `json:"sex"`
	Nutrient    string `json:"nutrient"`
	CostFormula string `json:"cost_formula"`
}

// reproductionColumns are the columns of the reproduction singleton that a
// reproduction_set may set. Only these names reach the SQL text.
var reproductionColumns = []string{
	"max_eggs_formula", "max_sperm_packs_formula", "packs_transferred_formula",
	"fraction_fertilized_formula", "paternity_formula", "max_stored_packs_formula",
	"consumption_rate_formula", "eggs_per_cycle_formula", "egg_fraction_formula",
	"pack_fraction_formula", "sperm_degradation_formula",
}

// ImportResult holds the outcome of an import operation.
type ImportResult struct {
	Imported int
	Skipped  int
	Errors   []string
}

// ImportSubstrates reads a substrate JSON file and inserts into the database.
func ImportSubstrates(db *storage.DB, filePath string) (*ImportResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	var export SubstrateSetExport
	if err := json.Unmarshal(data, &export); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	if export.Type != "substrate_set" {
		return nil, fmt.Errorf("invalid type: expected substrate_set, got %s", export.Type)
	}

	repo := storage.NewSubstrateRepo(db)
	existing, _ := repo.List()
	existingNames := make(map[string]bool)
	for _, s := range existing {
		existingNames[s.Name] = true
	}

	result := &ImportResult{}
	for _, sub := range export.Substrates {
		if existingNames[sub.Name] {
			result.Skipped++
			continue
		}
		_, err := repo.Create(sub.Name, sub.Color, sub.IsMixed, sub.SortOrder)
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("substrate %s: %v", sub.Name, err))
			continue
		}
		result.Imported++
	}

	// Import compositions.
	if len(export.Compositions) > 0 {
		allSubs, _ := repo.List()
		nameToID := make(map[string]int64)
		for _, s := range allSubs {
			nameToID[s.Name] = s.ID
		}
		for _, comp := range export.Compositions {
			mixedID := nameToID[comp.MixedName]
			simpleID := nameToID[comp.SimpleName]
			if mixedID > 0 && simpleID > 0 {
				repo.AddComposition(mixedID, simpleID, comp.Percentage)
			}
		}
	}

	return result, nil
}

// ImportLoci reads a loci JSON file and inserts into the database.
func ImportLoci(db *storage.DB, filePath string) (*ImportResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	var export LociSetExport
	if err := json.Unmarshal(data, &export); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	if export.Type != "loci_set" {
		return nil, fmt.Errorf("invalid type: expected loci_set, got %s", export.Type)
	}

	repo := storage.NewLocusRepo(db)
	existing, _ := repo.List()
	existingNames := make(map[string]bool)
	for _, l := range existing {
		existingNames[l.Name] = true
	}

	result := &ImportResult{}
	for _, locus := range export.Loci {
		if existingNames[locus.Name] {
			result.Skipped++
			continue
		}
		_, err := repo.Create(&storage.Locus{
			Name:             locus.Name,
			IsContinuous:     locus.IsContinuous,
			DominantValue:    locus.DominantValue,
			RecessiveValue:   locus.RecessiveValue,
			MutationRateDom:  locus.MutationRateDom,
			MutationRateRec:  locus.MutationRateRec,
			MutationRangeDom: locus.MutationRangeDom,
			MutationRangeRec: locus.MutationRangeRec,
			SortOrder:        locus.SortOrder,
		})
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("locus %s: %v", locus.Name, err))
			continue
		}
		result.Imported++
	}

	return result, nil
}

// ImportPrototypes reads a prototype JSON file and inserts into the database.
func ImportPrototypes(db *storage.DB, filePath string) (*ImportResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}

	var export PrototypeSetExport
	if err := json.Unmarshal(data, &export); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	if export.Type != "prototype_set" {
		return nil, fmt.Errorf("invalid type: expected prototype_set, got %s", export.Type)
	}

	repo := storage.NewPrototypeRepo(db)
	existing, _ := repo.List("")
	existingNames := make(map[string]bool)
	for _, p := range existing {
		existingNames[p.Name] = true
	}

	result := &ImportResult{}
	for _, proto := range export.Prototypes {
		if existingNames[proto.Name] {
			result.Skipped++
			continue
		}
		id, err := repo.Create(&storage.Prototype{
			Name:                       proto.Name,
			Sex:                        proto.Sex,
			Color:                      proto.Color,
			LongevityFormula:           proto.LongevityFormula,
			RefractoryCombatFormula:    proto.RefractoryCombatFormula,
			RefractoryCourtshipFormula: proto.RefractoryCourtshipFormula,
			SexRatioMalesFormula:       proto.SexRatioMalesFormula,
			SexRatioFemalesFormula:     proto.SexRatioFemalesFormula,
			SortOrder:                  proto.SortOrder,
		})
		if err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("prototype %s: %v", proto.Name, err))
			continue
		}
		if err := importPrototypeTables(db, id, proto); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("prototype %s: %v", proto.Name, err))
		}
		result.Imported++
	}

	return result, nil
}

// importPrototypeTables inserts the tendencies, the combat/courtship
// strategy matrices and the assignment criteria of a freshly created prototype.
func importPrototypeTables(db *storage.DB, protoID int64, proto PrototypeExport) error {
	for _, t := range proto.Tendencies {
		if t.TurnIndex < 0 || t.TurnIndex > 7 {
			return fmt.Errorf("tendency turn_index %d out of range 0..7", t.TurnIndex)
		}
		if _, err := db.Conn.Exec(
			"INSERT INTO prototype_tendencies (prototype_id, turn_index, formula) VALUES (?, ?, ?)",
			protoID, t.TurnIndex, t.Formula); err != nil {
			return fmt.Errorf("tendency %d: %w", t.TurnIndex, err)
		}
	}
	for _, m := range []struct {
		table string
		cells []StrategyCellExport
	}{
		{"prototype_combat", proto.Combat},
		{"prototype_courtship", proto.Courtship},
	} {
		for _, c := range m.cells {
			if _, err := db.Conn.Exec(
				"INSERT INTO "+m.table+" (prototype_id, action, opponent_action, formula) VALUES (?, ?, ?, ?)",
				protoID, c.Action, c.OpponentAction, c.Formula); err != nil {
				return fmt.Errorf("%s (%d,%d): %w", m.table, c.Action, c.OpponentAction, err)
			}
		}
	}
	seen := map[int]bool{}
	for _, c := range proto.AssignmentCriteria {
		// (prototype_id, priority) is unique; a repeat is a file error.
		if seen[c.Priority] {
			return fmt.Errorf("duplicate assignment criterion priority %d", c.Priority)
		}
		seen[c.Priority] = true
		// Absent fields take the schema defaults.
		formula, op, threshold := "0", ">", 0.0
		if c.Formula != nil {
			formula = *c.Formula
		}
		if c.Operator != nil {
			op = *c.Operator
		}
		if c.Threshold != nil {
			threshold = *c.Threshold
		}
		if _, err := db.Conn.Exec(
			`INSERT INTO prototype_assignment_criteria (prototype_id, priority, formula, operator, threshold)
			 VALUES (?, ?, ?, ?, ?)`,
			protoID, c.Priority, formula, op, threshold); err != nil {
			return fmt.Errorf("assignment criterion %d: %w", c.Priority, err)
		}
	}
	return nil
}

// ImportReproduction reads a reproduction_set JSON file. The reproduction row
// is a singleton, so the formulas in the file REPLACE the current ones (keys
// that are absent keep their value). Gamete costs are matched to nutrients by
// name; costs for unknown nutrients are reported in Errors.
func ImportReproduction(db *storage.DB, filePath string) (*ImportResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	var export ReproductionSetExport
	if err := json.Unmarshal(data, &export); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	if export.Type != "reproduction_set" {
		return nil, fmt.Errorf("invalid type: expected reproduction_set, got %s", export.Type)
	}
	if _, err := db.Conn.Exec("INSERT OR IGNORE INTO reproduction (id) VALUES (1)"); err != nil {
		return nil, fmt.Errorf("ensure reproduction row: %w", err)
	}
	for _, col := range reproductionColumns {
		val, ok := export.Reproduction[col]
		if !ok {
			continue
		}
		// col comes from the fixed whitelist above, never from the file.
		if _, err := db.Conn.Exec("UPDATE reproduction SET "+col+" = ? WHERE id = 1", val); err != nil {
			return nil, fmt.Errorf("set %s: %w", col, err)
		}
	}
	result := &ImportResult{Imported: 1}
	for _, c := range export.GameteCosts {
		var nutID int64
		err := db.Conn.QueryRow("SELECT id FROM nutrients WHERE name = ?", c.Nutrient).Scan(&nutID)
		if err != nil || (c.Sex != "M" && c.Sex != "F") {
			result.Errors = append(result.Errors,
				fmt.Sprintf("gamete cost %s/%s: unknown nutrient or sex", c.Sex, c.Nutrient))
			continue
		}
		if _, err := db.Conn.Exec(
			`INSERT INTO gamete_costs (sex, nutrient_id, cost_formula) VALUES (?, ?, ?)
			 ON CONFLICT(sex, nutrient_id) DO UPDATE SET cost_formula = excluded.cost_formula`,
			c.Sex, nutID, c.CostFormula); err != nil {
			result.Errors = append(result.Errors, fmt.Sprintf("gamete cost %s/%s: %v", c.Sex, c.Nutrient, err))
			continue
		}
		result.Imported++
	}
	return result, nil
}

// ProjectSettingsExport holds the project-wide settings of project_info.
// A key that is absent keeps the current value. "seed": null clears the seed
// (random runs).
type ProjectSettingsExport struct {
	SchemaVersion       int             `json:"schema_version"`
	Type                string          `json:"type"`
	Seed                json.RawMessage `json:"seed,omitempty"`
	MaxPerceptionRadius *int            `json:"max_perception_radius,omitempty"`
}

// ImportProjectSettings reads a project_settings JSON file. The settings are a
// singleton, so the values in the file REPLACE the current ones. Invalid values
// (negative or oversized seed, negative cap) are reported in Errors and skipped.
func ImportProjectSettings(db *storage.DB, filePath string) (*ImportResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	var export ProjectSettingsExport
	if err := json.Unmarshal(data, &export); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	if export.Type != "project_settings" {
		return nil, fmt.Errorf("invalid type: expected project_settings, got %s", export.Type)
	}
	repo := storage.NewProjectInfoRepo(db)
	if p, err := repo.Get(); err != nil {
		return nil, err
	} else if p == nil {
		return nil, fmt.Errorf("project has no project_info row")
	}
	result := &ImportResult{}
	if len(export.Seed) > 0 {
		if string(export.Seed) == "null" {
			if err := repo.SetSeed(nil); err != nil {
				return nil, err
			}
			result.Imported++
		} else {
			var v int64
			if err := json.Unmarshal(export.Seed, &v); err != nil || v < 0 || v > math.MaxInt64 {
				result.Errors = append(result.Errors, fmt.Sprintf("seed %s: must be an integer >= 0 or null", export.Seed))
			} else {
				u := uint64(v)
				if err := repo.SetSeed(&u); err != nil {
					return nil, err
				}
				result.Imported++
			}
		}
	}
	if export.MaxPerceptionRadius != nil {
		if err := repo.SetMaxPerceptionRadius(*export.MaxPerceptionRadius); err != nil {
			result.Errors = append(result.Errors, err.Error())
		} else {
			result.Imported++
		}
	}
	return result, nil
}
