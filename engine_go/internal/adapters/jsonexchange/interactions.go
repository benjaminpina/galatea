package jsonexchange

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"galatea/engine/internal/adapters/storage"
	"galatea/engine/internal/kernel/world"
)

// InteractionSetExport holds the interaction (decision weights per behavior) and
// attractiveness (attractiveness and radius formulas) matrices of substrates,
// nutrient sources, agents and oviposition sites. References go by name; a
// perceiver or observed stage/prototype that is null means "any".
type InteractionSetExport struct {
	SchemaVersion int    `json:"schema_version"`
	Type          string `json:"type"`

	SubstrateInteraction      []MatrixRowExport `json:"substrate_interaction,omitempty"`
	SubstrateAttractiveness   []MatrixRowExport `json:"substrate_attractiveness,omitempty"`
	SourceInteraction         []MatrixRowExport `json:"source_interaction,omitempty"`
	SourceAttractiveness      []MatrixRowExport `json:"source_attractiveness,omitempty"`
	AgentInteraction          []MatrixRowExport `json:"agent_interaction,omitempty"`
	AgentAttractiveness       []MatrixRowExport `json:"agent_attractiveness,omitempty"`
	OvipositionInteraction    []MatrixRowExport `json:"oviposition_interaction,omitempty"`
	OvipositionAttractiveness []MatrixRowExport `json:"oviposition_attractiveness,omitempty"`
}

// MatrixRowExport is one row of any of the eight matrices. Which fields apply
// depends on the matrix: Substrate (substrate matrices), Nutrient (source
// matrices), ObservedStage/ObservedPrototype (agent matrices), BehaviorIndex and
// Formula (interaction matrices), AttractivenessFormula and RadiusFormula
// (attractiveness matrices).
type MatrixRowExport struct {
	Substrate         *string `json:"substrate,omitempty"`
	Nutrient          *string `json:"nutrient,omitempty"`
	ObservedStage     *string `json:"observed_stage,omitempty"`
	ObservedPrototype *string `json:"observed_prototype,omitempty"`
	PerceiverStage    *string `json:"perceiver_stage"`
	PerceiverProto    *string `json:"perceiver_prototype"`

	BehaviorIndex         *int   `json:"behavior_index,omitempty"`
	Formula               string `json:"formula,omitempty"`
	AttractivenessFormula string `json:"attractiveness_formula,omitempty"`
	RadiusFormula         string `json:"radius_formula,omitempty"`
}

// matrixSpec describes one matrix table. obs is "substrate", "nutrient",
// "agent" or "" (oviposition sites, which have no observed element).
type matrixSpec struct {
	label string
	table string
	obs   string
	// interaction matrices carry behavior_index + formula; attractiveness
	// matrices carry attractiveness_formula + radius_formula.
	interaction bool
	rows        func(*InteractionSetExport) []MatrixRowExport
}

var matrixSpecs = []matrixSpec{
	{"substrate_interaction", "interaction_substrates", "substrate", true,
		func(e *InteractionSetExport) []MatrixRowExport { return e.SubstrateInteraction }},
	{"substrate_attractiveness", "attractiveness_substrates", "substrate", false,
		func(e *InteractionSetExport) []MatrixRowExport { return e.SubstrateAttractiveness }},
	{"source_interaction", "interaction_sources", "nutrient", true,
		func(e *InteractionSetExport) []MatrixRowExport { return e.SourceInteraction }},
	{"source_attractiveness", "attractiveness_sources", "nutrient", false,
		func(e *InteractionSetExport) []MatrixRowExport { return e.SourceAttractiveness }},
	{"agent_interaction", "interaction_agents", "agent", true,
		func(e *InteractionSetExport) []MatrixRowExport { return e.AgentInteraction }},
	{"agent_attractiveness", "attractiveness_agents", "agent", false,
		func(e *InteractionSetExport) []MatrixRowExport { return e.AgentAttractiveness }},
	{"oviposition_interaction", "interaction_oviposition_sites", "", true,
		func(e *InteractionSetExport) []MatrixRowExport { return e.OvipositionInteraction }},
	{"oviposition_attractiveness", "attractiveness_oviposition_sites", "", false,
		func(e *InteractionSetExport) []MatrixRowExport { return e.OvipositionAttractiveness }},
}

// nameIDs maps names to ids for the four referenced tables.
type nameIDs struct {
	substrates, nutrients, stages, prototypes map[string]int64
}

func loadNames(db *storage.DB, table string) (map[string]int64, int, error) {
	// table comes from the fixed list in ImportInteractions, never from the file.
	rows, err := db.Conn.Query("SELECT id, name FROM " + table)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	m := map[string]int64{}
	n := 0
	for rows.Next() {
		var id int64
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, 0, err
		}
		m[name] = id
		n++
	}
	return m, n, rows.Err()
}

// ImportInteractions reads an interaction_set JSON file and appends its rows to
// the matrices. A row whose key (observed element, perceiver and, for
// interaction matrices, behavior) already exists in the database, or earlier in
// the file, is skipped and counted in Skipped; existing rows are never changed.
// Rows with an unknown reference or a behavior_index outside the behavior axis
// (world.NumBehaviorsFor of the nutrient count) are reported in Errors and
// skipped; the rest of the file is still imported.
func ImportInteractions(db *storage.DB, filePath string) (*ImportResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("read file: %w", err)
	}
	var export InteractionSetExport
	if err := json.Unmarshal(data, &export); err != nil {
		return nil, fmt.Errorf("parse json: %w", err)
	}
	if export.Type != "interaction_set" {
		return nil, fmt.Errorf("invalid type: expected interaction_set, got %s", export.Type)
	}

	var names nameIDs
	var nNutrients int
	for _, l := range []struct {
		table string
		dst   *map[string]int64
		count *int
	}{
		{"substrates", &names.substrates, nil},
		{"nutrients", &names.nutrients, &nNutrients},
		{"stages", &names.stages, nil},
		{"prototypes", &names.prototypes, nil},
	} {
		m, n, err := loadNames(db, l.table)
		if err != nil {
			return nil, fmt.Errorf("load %s: %w", l.table, err)
		}
		*l.dst = m
		if l.count != nil {
			*l.count = n
		}
	}
	numBehaviors := world.NumBehaviorsFor(nNutrients)

	result := &ImportResult{}
	for _, spec := range matrixSpecs {
		rows := spec.rows(&export)
		if len(rows) == 0 {
			continue
		}
		seen, err := existingKeys(db, spec)
		if err != nil {
			return nil, fmt.Errorf("read %s: %w", spec.table, err)
		}
		for i, r := range rows {
			where := fmt.Sprintf("%s[%d]", spec.label, i)
			ids, err := resolveRow(spec, r, names, numBehaviors)
			if err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", where, err))
				continue
			}
			key := keyOf(ids)
			if seen[key] {
				result.Skipped++
				continue
			}
			if err := insertRow(db, spec, r, ids); err != nil {
				result.Errors = append(result.Errors, fmt.Sprintf("%s: %v", where, err))
				continue
			}
			seen[key] = true
			result.Imported++
		}
	}
	return result, nil
}

// rowIDs are the resolved key columns of a row, in column order. 0 stands for
// NULL ("any"); real ids start at 1.
type rowIDs []int64

func keyOf(ids rowIDs) string {
	parts := make([]string, len(ids))
	for i, v := range ids {
		parts[i] = strconv.FormatInt(v, 10)
	}
	return strings.Join(parts, ",")
}

// keyColumns lists the key columns of a matrix, in the order resolveRow fills
// them.
func keyColumns(spec matrixSpec) []string {
	var cols []string
	switch spec.obs {
	case "substrate":
		cols = append(cols, "substrate_id")
	case "nutrient":
		cols = append(cols, "nutrient_id")
	case "agent":
		cols = append(cols, "observed_stage_id", "observed_prototype_id")
	}
	cols = append(cols, "perceiver_stage_id", "perceiver_prototype_id")
	if spec.interaction {
		cols = append(cols, "behavior_index")
	}
	return cols
}

func existingKeys(db *storage.DB, spec matrixSpec) (map[string]bool, error) {
	cols := keyColumns(spec)
	// Columns and table come from the fixed specs above, never from the file.
	rows, err := db.Conn.Query("SELECT " + strings.Join(cols, ", ") + " FROM " + spec.table)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	seen := map[string]bool{}
	for rows.Next() {
		vals := make([]sql.NullInt64, len(cols))
		ptrs := make([]any, len(cols))
		for i := range vals {
			ptrs[i] = &vals[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		ids := make(rowIDs, len(cols))
		for i, v := range vals {
			if v.Valid {
				ids[i] = v.Int64
			}
		}
		seen[keyOf(ids)] = true
	}
	return seen, rows.Err()
}

// lookup resolves an optional name. A nil name is "any" (0). An unknown name is
// an error.
func lookup(m map[string]int64, kind string, name *string) (int64, error) {
	if name == nil {
		return 0, nil
	}
	id, ok := m[*name]
	if !ok {
		return 0, fmt.Errorf("unknown %s %q", kind, *name)
	}
	return id, nil
}

func resolveRow(spec matrixSpec, r MatrixRowExport, n nameIDs, numBehaviors int) (rowIDs, error) {
	var ids rowIDs
	switch spec.obs {
	case "substrate":
		if r.Substrate == nil {
			return nil, fmt.Errorf("missing substrate")
		}
		id, err := lookup(n.substrates, "substrate", r.Substrate)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	case "nutrient":
		if r.Nutrient == nil {
			return nil, fmt.Errorf("missing nutrient")
		}
		id, err := lookup(n.nutrients, "nutrient", r.Nutrient)
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	case "agent":
		s, err := lookup(n.stages, "observed stage", r.ObservedStage)
		if err != nil {
			return nil, err
		}
		p, err := lookup(n.prototypes, "observed prototype", r.ObservedPrototype)
		if err != nil {
			return nil, err
		}
		ids = append(ids, s, p)
	}
	s, err := lookup(n.stages, "perceiver stage", r.PerceiverStage)
	if err != nil {
		return nil, err
	}
	p, err := lookup(n.prototypes, "perceiver prototype", r.PerceiverProto)
	if err != nil {
		return nil, err
	}
	ids = append(ids, s, p)
	if spec.interaction {
		if r.BehaviorIndex == nil {
			return nil, fmt.Errorf("missing behavior_index")
		}
		b := *r.BehaviorIndex
		if b < 0 || b >= numBehaviors {
			return nil, fmt.Errorf("behavior_index %d out of range 0..%d", b, numBehaviors-1)
		}
		ids = append(ids, int64(b))
	}
	return ids, nil
}

func insertRow(db *storage.DB, spec matrixSpec, r MatrixRowExport, ids rowIDs) error {
	cols := keyColumns(spec)
	args := make([]any, 0, len(cols)+2)
	for i, v := range ids {
		// Every key column except behavior_index is a nullable id (0 = NULL).
		if spec.interaction && i == len(ids)-1 {
			args = append(args, v)
		} else if v == 0 {
			args = append(args, nil)
		} else {
			args = append(args, v)
		}
	}
	if spec.interaction {
		cols = append(cols, "formula")
		args = append(args, orDefault(r.Formula, "0"))
	} else {
		cols = append(cols, "attractiveness_formula", "radius_formula")
		args = append(args, orDefault(r.AttractivenessFormula, "0"), orDefault(r.RadiusFormula, "5"))
	}
	marks := strings.TrimSuffix(strings.Repeat("?, ", len(cols)), ", ")
	// Table and columns come from the fixed specs above, never from the file.
	_, err := db.Conn.Exec("INSERT INTO "+spec.table+" ("+strings.Join(cols, ", ")+") VALUES ("+marks+")", args...)
	return err
}

func orDefault(v, def string) string {
	if v == "" {
		return def
	}
	return v
}
