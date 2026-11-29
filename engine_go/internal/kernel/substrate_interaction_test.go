package kernel

import (
	"testing"

	"galatea/engine/internal/adapters/storage"
	"galatea/engine/internal/kernel/formulas"
	"galatea/engine/internal/kernel/spatial"
	"galatea/engine/internal/kernel/systems"
	"galatea/engine/internal/kernel/world"
)

// Fixture layout (from setupTestDB + substrateFixture):
//
//	substrate ids/indices: Grass 1/0, Sand 2/1, Rock 3/2, Mud (mixed 50% Grass +
//	50% Sand) 4/3.
//	perceiver indices: stage "Larva" = 0, prototype MaleA (id 1) = 1,
//	prototype FemaleA (id 2) = 2.
const (
	idGrass, idSand, idRock, idMud = 1, 2, 3, 4
	idxSand, idxRock, idxMud       = 1, 2, 3
	perStage                       = 0
	perMale                        = 1
	perFemale                      = 2
	protoMaleID                    = 1
	protoFemaleID                  = 2
	dynFormula                     = "Random()" // stochastic → dynamic
)

// substrateFixture returns setupTestDB plus a mixed substrate "Mud".
func substrateFixture(t *testing.T) *storage.DB {
	t.Helper()
	db := setupTestDB(t)
	repo := storage.NewSubstrateRepo(db)
	mud, err := repo.Create("Mud", 0x553311, true, 4)
	if err != nil || mud != idMud {
		t.Fatalf("create Mud: id=%d err=%v", mud, err)
	}
	if _, err := repo.AddComposition(idMud, idGrass, 50); err != nil {
		t.Fatal(err)
	}
	if _, err := repo.AddComposition(idMud, idSand, 50); err != nil {
		t.Fatal(err)
	}
	return db
}

func i64(v int64) *int64 { return &v }

// insertInter inserts one interaction_substrates row (nil stage+proto = "Any").
func insertInter(t *testing.T, db *storage.DB, substrate int64, stage, proto *int64, beh int, formula string) {
	t.Helper()
	_, err := db.Conn.Exec(
		`INSERT INTO interaction_substrates
		 (environment_id, substrate_id, perceiver_stage_id, perceiver_prototype_id, behavior_index, formula)
		 VALUES (1, ?, ?, ?, ?, ?)`, substrate, stage, proto, beh, formula)
	if err != nil {
		t.Fatalf("insert interaction: %v", err)
	}
}

// insertAttr inserts one attractiveness_substrates row.
func insertAttr(t *testing.T, db *storage.DB, substrate int64, stage, proto *int64, attr, radius string) {
	t.Helper()
	_, err := db.Conn.Exec(
		`INSERT INTO attractiveness_substrates
		 (environment_id, substrate_id, perceiver_stage_id, perceiver_prototype_id,
		  attractiveness_formula, radius_formula)
		 VALUES (1, ?, ?, ?, ?, ?)`, substrate, stage, proto, attr, radius)
	if err != nil {
		t.Fatalf("insert attractiveness: %v", err)
	}
}

// cellValueFor returns the value stored in substrate_map_rows for a cell that
// the engine must see as the given 0-based substrate index. The editor stores
// 1-based substrate IDs (0 = empty cell) and loadSubstrateMap converts them to
// 0-based indices in one place.
func cellValueFor(idx int) int { return idx + 1 }

// setSubstrateMap overwrites the 30x30 map with fn(x,y) = 0-based substrate index.
func setSubstrateMap(t *testing.T, db *storage.DB, fn func(x, y int) int) {
	t.Helper()
	for y := 0; y < 30; y++ {
		row := ""
		for x := 0; x < 30; x++ {
			if x > 0 {
				row += ","
			}
			row += string(rune('0' + cellValueFor(fn(x, y))))
		}
		if _, err := db.Conn.Exec(
			"UPDATE substrate_map_rows SET map_data = ? WHERE environment_id = 1 AND y_coord = ?", row, y); err != nil {
			t.Fatal(err)
		}
	}
}

// builderEnv builds an engine (to obtain the loaded Config) and returns the
// pieces the Cold Path builders need, with a fresh registry/evaluator.
func builderEnv(t *testing.T, db *storage.DB) (*Engine, world.Config, *formulas.Registry, *formulas.Evaluator) {
	t.Helper()
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	return e, e.World.Config, formulas.NewRegistry(), formulas.NewEvaluator(16)
}

func interInfo(m map[substrateInterKey]*substrateInterInfo, substrateIdx, perceiver int) *substrateInterInfo {
	return m[substrateInterKey{substrateIdx, perceiver}]
}

// (a) A specific row overrides the "Any" row for that behavior, regardless of
// insertion order, and the override replaces the constant/dynamic flag too.
func TestSubstrateInteractionSpecificOverridesAny(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	// Specific rows are inserted BEFORE the "Any" rows on purpose: without the
	// shared ORDER BY the later "Any" row would clobber them.
	insertInter(t, db, idGrass, nil, i64(protoMaleID), 0, "7")          // const over const
	insertInter(t, db, idGrass, nil, i64(protoMaleID), 2, "5")          // const over dynamic
	insertInter(t, db, idGrass, nil, i64(protoFemaleID), 3, dynFormula) // dynamic over const
	insertInter(t, db, idGrass, nil, nil, 0, "3")
	insertInter(t, db, idGrass, nil, nil, 2, dynFormula)
	insertInter(t, db, idGrass, nil, nil, 3, "9")
	_, cfg, reg, eval := builderEnv(t, db)

	m, err := buildConstantSubstrateInteraction(db, cfg, reg, eval)
	if err != nil {
		t.Fatal(err)
	}

	male := interInfo(m, 0, perMale)
	if male.vec[0] != 7 {
		t.Errorf("male beh0 = %d, want 7 (specific over Any)", male.vec[0])
	}
	if male.vec[2] != 5 || male.dynBeh[2] {
		t.Errorf("male beh2 = %d dyn=%v, want 5 const (constant specific replaces dynamic Any)",
			male.vec[2], male.dynBeh[2])
	}
	if male.vec[3] != 9 {
		t.Errorf("male beh3 = %d, want 9 (Any, no override)", male.vec[3])
	}
	if !male.allConst {
		t.Error("male pair must be allConst: its only dynamic Any row was fully replaced")
	}

	female := interInfo(m, 0, perFemale)
	if female.vec[0] != 3 {
		t.Errorf("female beh0 = %d, want 3 (Any)", female.vec[0])
	}
	if female.allConst {
		t.Error("female pair must be dynamic: Any beh2 and specific beh3 are dynamic")
	}

	stage := interInfo(m, 0, perStage)
	if stage.allConst {
		t.Error("stage pair inherits dynamic Any beh2, must not be allConst")
	}

	// The constant vector must equal what the compiled registry evaluates.
	compileReg := formulas.NewRegistry()
	if err := compileInteractionSubstrates(db, compileReg, cfg); err != nil {
		t.Fatal(err)
	}
	for _, p := range []int{perStage, perMale, perFemale} {
		info := interInfo(m, 0, p)
		for b := 0; b < cfg.NumBehaviors; b++ {
			if info.dynBeh[b] {
				continue
			}
			prog := compileReg.Get(systems.InteractionKeySubstrate(0, p, b))
			if prog == nil {
				if info.vec[b] != 0 {
					t.Errorf("p=%d b=%d: vec=%d but no compiled program", p, b, info.vec[b])
				}
				continue
			}
			got, err := eval.RunProgramInt(prog)
			if err != nil || int32(got) != info.vec[b] {
				t.Errorf("p=%d b=%d: constant vec %d != compiled %d (err=%v)", p, b, info.vec[b], got, err)
			}
		}
	}
}

// (b) A mixed substrate composed from constant components is constant and
// holds the fraction-weighted (rounded) combination.
func TestMixedSubstrateInteractionConstantComposition(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	insertInter(t, db, idGrass, nil, nil, 0, "10")
	insertInter(t, db, idSand, nil, nil, 0, "21")
	insertInter(t, db, idMud, nil, nil, 0, "99") // mixed own rows must be ignored
	_, cfg, reg, eval := builderEnv(t, db)

	m, err := buildConstantSubstrateInteraction(db, cfg, reg, eval)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []int{perStage, perMale, perFemale} {
		mud := interInfo(m, 3, p)
		if mud == nil || !mud.allConst {
			t.Fatalf("p=%d: Mud must be present and constant, got %+v", p, mud)
		}
		// 10*0.5 + 21*0.5 = 15.5 → rounds to 16.
		if mud.vec[0] != 16 {
			t.Errorf("p=%d: Mud beh0 = %d, want 16", p, mud.vec[0])
		}
	}
}

// (c) A mixed substrate with one dynamic component is dynamic, and
// loadSubstrateAttr sends it to the per-agent branch while keeping its constant
// tendency in the field rows.
func TestMixedSubstrateDynamicComponentFallsToPerAgent(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	insertInter(t, db, idGrass, nil, nil, 0, "10")
	insertInter(t, db, idSand, nil, nil, 0, dynFormula)
	insertAttr(t, db, idMud, nil, nil, "4", "3")
	_, cfg, reg, eval := builderEnv(t, db)

	m, err := buildConstantSubstrateInteraction(db, cfg, reg, eval)
	if err != nil {
		t.Fatal(err)
	}
	if interInfo(m, 3, perMale).allConst {
		t.Fatal("Mud with a dynamic component must not be allConst")
	}

	rows, spec, err := loadSubstrateAttr(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	ds := spec[perMale][3]
	if ds == nil || !ds.InterDynamic || ds.AttrDynamic || ds.RadiusDynamic {
		t.Fatalf("Mud spec = %+v, want only InterDynamic", ds)
	}
	found := false
	for _, r := range rows {
		if r.substrateIdx == 3 && r.perceiverIdx == perMale {
			found = true
			if r.attr != 4 || r.radius != 3 || r.interVec != nil {
				t.Errorf("Mud row = %+v, want attr 4 radius 3 and no constant interaction", r)
			}
		}
	}
	if !found {
		t.Error("constant tendency of Mud must still be folded into the field rows")
	}
	// Grass (constant) must stay off the per-agent branch.
	if spec[perMale][0] != nil {
		t.Errorf("Grass must not be dynamic, got %+v", spec[perMale][0])
	}
}

// (d) A dynamic radius sends the whole pair to the per-agent branch: no field
// row is produced for it, and attr/interaction are not folded into the field.
func TestDynamicRadiusSendsPairToPerAgent(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	insertInter(t, db, idGrass, nil, nil, 0, "10")
	insertAttr(t, db, idGrass, nil, i64(protoMaleID), "2", dynFormula)
	insertAttr(t, db, idSand, nil, i64(protoFemaleID), "2", "4") // constant control
	_, cfg, reg, eval := builderEnv(t, db)

	rows, spec, err := loadSubstrateAttr(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.substrateIdx == 0 && r.perceiverIdx == perMale {
			t.Errorf("pair with dynamic radius leaked into the field: %+v", r)
		}
	}
	ds := spec[perMale][0]
	if ds == nil || !ds.RadiusDynamic {
		t.Fatalf("Grass/Male spec = %+v, want RadiusDynamic", ds)
	}
	// The dynamic radius formula must be compiled for per-agent evaluation.
	if reg.Get(systems.SubstrateRadiusKey(0, perMale)) == nil {
		t.Error("dynamic radius formula was not compiled under SubstrateRadiusKey")
	}
	// Constant control pair stays in the field.
	ctl := false
	for _, r := range rows {
		if r.substrateIdx == 1 && r.perceiverIdx == perFemale && r.radius == 4 && r.attr == 2 {
			ctl = true
		}
	}
	if !ctl || spec[perFemale][1] != nil {
		t.Error("constant control pair must remain on the field path")
	}
}

// (e) A pair with no interaction rows is constant zero and, like every zero
// (legacy TPromediador), is ignored by the PromediaProbaDecision average: it
// does not dilute the cells that do contribute.
func TestPairWithoutInteractionRowsIgnoredInAverage(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	insertInter(t, db, idSand, nil, nil, 0, "10")
	insertAttr(t, db, idSand, nil, nil, "0", "1")
	insertAttr(t, db, idRock, nil, nil, "2", "1") // no interaction rows for Rock
	_, cfg, reg, eval := builderEnv(t, db)

	rows, spec, err := loadSubstrateAttr(db, cfg, reg, eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if r.substrateIdx == 2 {
			if r.interVec == nil {
				t.Fatalf("Rock row must carry a zero interaction vector: %+v", r)
			}
			for b, v := range r.interVec {
				if v != 0 {
					t.Errorf("Rock interVec[%d] = %d, want 0", b, v)
				}
			}
		}
	}
	for p := range spec {
		if spec[p][2] != nil {
			t.Errorf("Rock perceiver %d must stay constant, got %+v", p, spec[p][2])
		}
	}

	// End to end: agent on Sand with one Rock neighbor at radius 1.
	// Cells in range: center + 4 neighbors. With Rock: 4 sand (10 each) + 1 rock
	// (0, ignored) → 40/4 = 10. Without Rock (all sand) → 50/5 = 10.
	vWith := perceiveInteractionBeh0(t, func(x, y int) int {
		if x == 11 && y == 10 {
			return idxRock
		}
		return idxSand
	})
	vWithout := perceiveInteractionBeh0(t, func(x, y int) int { return idxSand })
	if vWith != 10 || vWithout != 10 {
		t.Errorf("zeros must not dilute the average: all-sand=%d with-rock=%d, want 10 and 10",
			vWithout, vWith)
	}
}

// perceiveInteractionBeh0 builds a fresh fixture (Sand interaction beh0=10,
// attractiveness rows for Sand and Rock radius 1), places one agent at (10,10)
// and returns VDecision[behavior 0] after Perceive.
func perceiveInteractionBeh0(t *testing.T, mapFn func(x, y int) int) int32 {
	t.Helper()
	db := substrateFixture(t)
	defer db.Close()
	insertInter(t, db, idSand, nil, nil, 0, "10")
	insertAttr(t, db, idSand, nil, nil, "0", "1")
	insertAttr(t, db, idRock, nil, nil, "2", "1")
	setSubstrateMap(t, db, mapFn)
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	isolateAgents(e)
	a := e.World.Agents
	a.PosX[0], a.PosY[0] = 10, 10
	a.StageID[0] = 0
	a.Direction[0] = 2
	ctx := e.testPerceptionContext(e.substrateField, e.dynamicSubstrates)
	systems.Perceive(ctx, 0)
	return a.VDecision[0*e.World.Config.NumBehaviors+0]
}

// isolateAgents keeps only agent 0 and removes resources so that perception
// reflects substrates alone.
func isolateAgents(e *Engine) {
	w := e.World
	for w.Agents.Count > 1 {
		w.RemoveAgent(w.Agents.Count - 1)
	}
	w.Resources.Count = 0
	e.ResourceGrid = spatial.NewGrid(15, w.Resources.Cap)
}

// testPerceptionContext mirrors the context Tick builds, with a chosen
// substrate field / dynamic spec so both paths can be compared.
func (e *Engine) testPerceptionContext(f *systems.SubstrateField, d systems.DynamicSubstrateSpec) *systems.PerceptionContext {
	return &systems.PerceptionContext{
		World: e.World, AgentGrid: e.AgentGrid, ResourceGrid: e.ResourceGrid,
		Formulas: e.Registry, Eval: e.Eval, EnvBuilder: e.EnvBuilder,
		ResourceRadii: e.resourceRadii(), ResourceAttr: e.resourceAttr(),
		AgentRadii: e.agentRadii(), AgentAttr: e.agentAttrArr,
		AgentDynamic: e.agentDyn, ResourceDynamic: e.resourceDyn,
		SubstrateField: f, DynamicSubstrates: d, Ref: e.agentRef,
	}
}

// (f) Equivalence: for a fully constant configuration, the precomputed field
// yields the same tendencies, interaction and perception memory as the
// per-agent sweep.
func TestSubstrateFieldEquivalentToPerAgentSweep(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	// Interaction: Any rows plus a specific override, over simple and mixed.
	insertInter(t, db, idGrass, nil, nil, 0, "10")
	insertInter(t, db, idGrass, nil, nil, 1, "4")
	insertInter(t, db, idSand, nil, nil, 0, "21")
	insertInter(t, db, idSand, nil, i64(protoMaleID), 1, "8")
	insertInter(t, db, idRock, i64(1), nil, 0, "-3")
	// Attractiveness: mix of Any / stage / prototype, all constant.
	insertAttr(t, db, idGrass, nil, nil, "3", "3")
	insertAttr(t, db, idSand, nil, nil, "5", "4")
	insertAttr(t, db, idRock, i64(1), nil, "-6", "2")
	insertAttr(t, db, idMud, nil, i64(protoFemaleID), "7", "3")
	// All four substrates, including index 0 (Grass): Grass, Sand, Rock, Mud.
	setSubstrateMap(t, db, func(x, y int) int { return (x/3 + y/2) % 4 })

	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	if !e.substrateField.HasSubstrateField() {
		t.Fatal("expected a precomputed field for the constant configuration")
	}
	for p, row := range e.dynamicSubstrates {
		for s, d := range row {
			if d != nil {
				t.Fatalf("configuration must be fully constant, got dynamic spec p=%d s=%d: %+v", p, s, d)
			}
		}
	}

	// Reference sweep spec: every configured (substrate, perceiver) pair is swept
	// per agent with the SAME constant formulas, and no field is used.
	cfg := e.World.Config
	sweep := make(systems.DynamicSubstrateSpec, cfg.NumPrototypes)
	rows, _, err := loadSubstrateAttr(db, cfg, e.Registry, e.Eval, 15)
	if err != nil {
		t.Fatal(err)
	}
	for p := range sweep {
		sweep[p] = make([]*systems.DynamicSubstrate, cfg.NumSubstrates)
	}
	for _, r := range rows {
		sweep[r.perceiverIdx][r.substrateIdx] = &systems.DynamicSubstrate{
			AttrDynamic: true, InterDynamic: true, Radius: r.radius,
		}
		// Register the constant formulas under the per-agent keys.
		compileAttrForSweep(t, db, e, r.substrateIdx, r.perceiverIdx)
	}

	positions := [][2]int{{0, 0}, {29, 29}, {10, 10}, {14, 3}, {7, 22}, {1, 15}, {28, 5}}
	a := e.World.Agents
	slots := cfg.MemPerceptionSlots()
	nb := cfg.NumBehaviors
	for n, pos := range positions {
		for _, perc := range []int{perStage, perMale, perFemale} {
			for dir := uint8(1); dir <= 8; dir += 3 {
				isolateAgents(e)
				setupProbe := func() {
					a.PosX[0], a.PosY[0] = float64(pos[0]), float64(pos[1])
					a.Direction[0] = dir
					if perc == perStage {
						a.StageID[0] = 0
					} else {
						a.StageID[0] = -1
						a.PrototypeID[0] = 0
						if perc == perMale {
							a.Sex[0] = world.SexMale
						} else {
							a.Sex[0] = world.SexFemale
						}
					}
					for s := 0; s < slots; s++ {
						a.MemoryLastPerceived[s] = -1
						a.MemoryNumPerceived[s] = 0
					}
				}
				setupProbe()
				systems.Perceive(e.testPerceptionContext(e.substrateField, e.dynamicSubstrates), 0)
				fTend := append([]int32(nil), a.Tendencies[0:8]...)
				fVD := append([]int32(nil), a.VDecision[0:nb]...)
				fMem := append([]int32(nil), a.MemoryLastPerceived[0:slots]...)

				setupProbe()
				systems.Perceive(e.testPerceptionContext(nil, sweep), 0)
				for i := 0; i < 8; i++ {
					if a.Tendencies[i] != fTend[i] {
						t.Errorf("pos#%d %v perc=%d dir=%d: tendency[%d] field=%d sweep=%d",
							n, pos, perc, dir, i, fTend[i], a.Tendencies[i])
					}
				}
				for b := 0; b < nb; b++ {
					if a.VDecision[b] != fVD[b] {
						t.Errorf("pos#%d %v perc=%d dir=%d: VDecision[%d] field=%d sweep=%d",
							n, pos, perc, dir, b, fVD[b], a.VDecision[b])
					}
				}
				for s := 0; s < slots; s++ {
					if int32(a.MemoryLastPerceived[s]) != fMem[s] {
						t.Errorf("pos#%d %v perc=%d dir=%d: memory slot %d field=%d sweep=%d",
							n, pos, perc, dir, s, fMem[s], a.MemoryLastPerceived[s])
					}
				}
			}
		}
	}
}

// compileAttrForSweep registers the constant attractiveness formula of one
// (substrate, perceiver) pair under the per-agent key used by the sweep.
func compileAttrForSweep(t *testing.T, db *storage.DB, e *Engine, substrateIdx, perceiverIdx int) {
	t.Helper()
	cfg := e.World.Config
	protoMap, err := buildProtoPerceiverMap(db, cfg)
	if err != nil {
		t.Fatal(err)
	}
	all := allPerceiverIndices(cfg)
	rs, err := db.Conn.Query(
		`SELECT perceiver_stage_id, perceiver_prototype_id, attractiveness_formula
		 FROM attractiveness_substrates WHERE substrate_id = ?
		 ORDER BY (perceiver_stage_id IS NULL AND perceiver_prototype_id IS NULL) DESC, id`,
		substrateIdx+1)
	if err != nil {
		t.Fatal(err)
	}
	defer rs.Close()
	for rs.Next() {
		var st, pr *int64
		var f string
		if err := rs.Scan(&st, &pr, &f); err != nil {
			t.Fatal(err)
		}
		for _, p := range resolveIdxOrAll(st, pr, protoMap, all) {
			if p == perceiverIdx {
				if err := e.Registry.Compile(systems.SubstrateAttractKey(substrateIdx, p), f); err != nil {
					t.Fatal(err)
				}
			}
		}
	}
	if err := rs.Err(); err != nil {
		t.Fatal(err)
	}
}

// Each map ID must produce the velocity and interaction of its OWN substrate
// (ID 1 is not treated as ID 2) and the last ID must be in range.
func TestSubstrateMapIDsMapToOwnSubstrate(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	for id, v := range map[int64]string{idGrass: "2", idSand: "3", idRock: "5"} {
		if _, err := db.Conn.Exec(
			"INSERT OR REPLACE INTO substrate_velocities (substrate_id, velocity_formula) VALUES (?, ?)", id, v); err != nil {
			t.Fatal(err)
		}
	}
	insertInter(t, db, idGrass, nil, nil, 0, "10")
	insertInter(t, db, idSand, nil, nil, 0, "20")
	insertInter(t, db, idRock, nil, nil, 0, "30")
	// Stored IDs 1..4 by column (x%4 + 1); ID 4 is the last substrate (Mud).
	rawMap := func(x, y int) int { return x % 4 }
	setSubstrateMap(t, db, rawMap)
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	cfg := e.World.Config
	for x := 0; x < 4; x++ {
		if got := int(e.World.Substrates.Get(x, 10)); got != x {
			t.Fatalf("cell x=%d: loaded index %d, want %d (stored ID %d)", x, got, x, x+1)
		}
	}
	// Grass 2, Sand 3, Rock 5, Mud = round(0.5*2 + 0.5*3) = 3.
	wantSpeed := []int32{2, 3, 5, 3}
	// Interaction beh0: Grass 10, Sand 20, Rock 30, Mud = round(0.5*10+0.5*20) = 15.
	wantInter := []int32{10, 20, 30, 15}
	for x := 0; x < 4; x++ {
		isolateAgents(e)
		a := e.World.Agents
		a.PosX[0], a.PosY[0] = float64(x), 10
		a.StageID[0] = 0
		a.Direction[0] = 2
		ref := systems.NewAgentRef(cfg.NumNutrients, cfg.NumBehaviors)
		systems.EvalRefValues(e.World, 0, e.Registry, e.Eval, e.EnvBuilder, ref)
		if ref.Speed != wantSpeed[x] {
			t.Errorf("ID %d: speed = %d, want %d", x+1, ref.Speed, wantSpeed[x])
		}
		for i := range a.VDecision {
			a.VDecision[i] = 0
		}
		systems.Perceive(e.testPerceptionContext(e.substrateField, e.dynamicSubstrates), 0)
		if got := a.VDecision[0]; got != wantInter[x] {
			t.Errorf("ID %d: interaction beh0 = %d, want %d", x+1, got, wantInter[x])
		}
	}
}

// A stored ID that is 0 or above the substrate count is rejected at load.
func TestSubstrateMapRejectsOutOfRangeID(t *testing.T) {
	for _, bad := range []int{0, 5} { // 4 substrates: valid IDs are 1..4
		db := substrateFixture(t)
		setSubstrateMap(t, db, func(x, y int) int { return 0 })
		if _, err := db.Conn.Exec(
			"UPDATE substrate_map_rows SET map_data = REPLACE(map_data, '1', ?) WHERE environment_id = 1 AND y_coord = 0",
			string(rune('0'+bad))); err != nil {
			t.Fatal(err)
		}
		if _, err := Build(db, DefaultEngineConfig(1)); err == nil {
			t.Errorf("stored ID %d: expected a validation error", bad)
		}
		db.Close()
	}
}

// Substrate IDs need not be contiguous: after deleting Rock (ID 3) the IDs are
// 1, 2, 4 and Mud (ID 4) is index 2. Map, velocity, interaction and the mixed
// composition must all resolve through the same ID -> index mapping.
func TestSubstrateNonContiguousIDs(t *testing.T) {
	db := substrateFixture(t)
	defer db.Close()
	if _, err := db.Conn.Exec("DELETE FROM substrates WHERE id = ?", idRock); err != nil {
		t.Fatal(err)
	}
	for id, v := range map[int64]string{idGrass: "2", idSand: "3", idMud: "9"} {
		if _, err := db.Conn.Exec(
			"INSERT OR REPLACE INTO substrate_velocities (substrate_id, velocity_formula) VALUES (?, ?)", id, v); err != nil {
			t.Fatal(err)
		}
	}
	insertInter(t, db, idGrass, nil, nil, 0, "10")
	insertInter(t, db, idSand, nil, nil, 0, "20")
	// Stored IDs by column: 1 (Grass), 2 (Sand), 4 (Mud).
	ids := []int{1, 2, 4}
	for y := 0; y < 30; y++ {
		row := ""
		for x := 0; x < 30; x++ {
			if x > 0 {
				row += ","
			}
			row += string(rune('0' + ids[x%3]))
		}
		if _, err := db.Conn.Exec(
			"UPDATE substrate_map_rows SET map_data = ? WHERE environment_id = 1 AND y_coord = ?", row, y); err != nil {
			t.Fatal(err)
		}
	}
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	cfg := e.World.Config
	if cfg.NumSubstrates != 3 {
		t.Fatalf("NumSubstrates = %d, want 3", cfg.NumSubstrates)
	}
	if !cfg.IsMixedSubstrate(2) {
		t.Fatal("Mud must be the mixed substrate at index 2")
	}
	// Mud velocity is the weighted combination of Grass and Sand (not its own row).
	wantSpeed := []int32{2, 3, 3}
	wantInter := []int32{10, 20, 15}
	for x := 0; x < 3; x++ {
		if got := int(e.World.Substrates.Get(x, 10)); got != x {
			t.Fatalf("cell x=%d: index %d, want %d", x, got, x)
		}
		isolateAgents(e)
		a := e.World.Agents
		a.PosX[0], a.PosY[0] = float64(x), 10
		a.StageID[0] = 0
		a.Direction[0] = 2
		ref := systems.NewAgentRef(cfg.NumNutrients, cfg.NumBehaviors)
		systems.EvalRefValues(e.World, 0, e.Registry, e.Eval, e.EnvBuilder, ref)
		if ref.Speed != wantSpeed[x] {
			t.Errorf("index %d: speed = %d, want %d", x, ref.Speed, wantSpeed[x])
		}
		for i := range a.VDecision {
			a.VDecision[i] = 0
		}
		systems.Perceive(e.testPerceptionContext(e.substrateField, e.dynamicSubstrates), 0)
		if got := a.VDecision[0]; got != wantInter[x] {
			t.Errorf("index %d: interaction beh0 = %d, want %d", x, got, wantInter[x])
		}
	}
}
