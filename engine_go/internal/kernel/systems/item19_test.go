package systems

import (
	"testing"

	"galatea/engine/internal/kernel/formulas"
	"galatea/engine/internal/kernel/world"
)

// Item 19 decisions: fertilization on demand (19.1), accumulated age and
// stage re-initialization (19.2), and egg viability read at [carrier, stage 1]
// (19.3).

func item19Female(w *world.World, gametes int32, packs int) int {
	cfg := w.Config
	numNut := cfg.NumNutrients
	f := w.AddAgent()
	a := w.Agents
	a.Sex[f] = world.SexFemale
	a.StageID[f] = -1
	a.PrototypeID[f] = 0
	a.Situation[f] = world.SituationRegular
	a.GametesCount[f] = gametes
	for n := 0; n < numNut; n++ {
		a.GameteReserve[f*numNut+n] = 5
	}
	for p := 0; p < packs; p++ {
		a.AddSpermPack(f, world.SpermPack{
			GenotypeCont:  make([]float64, cfg.NumLoci*2),
			GenotypeDisc:  make([]int32, cfg.NumLoci*2),
			DominanceCont: make([]uint8, cfg.NumLoci*2),
			DominanceDisc: make([]uint8, cfg.NumLoci*2),
			Reserves:      make([]int32, numNut),
			Paternity:     100,
			Donor:         "M0",
		})
	}
	return f
}

func item19Site(w *world.World, f int, max int32) int {
	r := w.Resources
	s := r.Count
	r.PosX[s], r.PosY[s] = w.Agents.PosX[f], w.Agents.PosY[f]
	r.TypeID[s] = world.ResourceTypeOvipositionSite
	r.MaxLevel[s] = max
	r.Count++
	w.Agents.InteractantIdx[f] = int32(s)
	return s
}

func item19Cfgs(cfg world.Config, perCycle int32) (ReproductionConfig, GeneticsConfig) {
	return ReproductionConfig{EggsPerCycle: perCycle, EggFraction: 0.2, MaleRatio: 50, FemaleRatio: 50},
		GeneticsConfig{NumLoci: cfg.NumLoci, LociCont: make([]LocusConfig, cfg.NumLoci), LociDisc: make([]LocusConfig, cfg.NumLoci)}
}

// 19.1: fertilizing must not retire sperm packs; it only consumes gametes.
func TestFertilizeKeepsSpermPacks(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	f := item19Female(w, 5, 1)
	rc, gc := item19Cfgs(cfg, 1)
	if n := FertilizeGametes(w, f, 3, rc, gc); n != 3 {
		t.Fatalf("fertilized %d, want 3", n)
	}
	if got := w.Agents.SpermPackCount(f); got != 1 {
		t.Fatalf("packs = %d, want 1 (fertilization must not consume packs)", got)
	}
	if got := w.Agents.GametesCount[f]; got != 2 {
		t.Fatalf("gametes = %d, want 2", got)
	}
}

// 19.1: laying fertilizes on demand, bounded by gametes; packs are kept.
func TestOvipositFertilizesOnDemand(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	f := item19Female(w, 3, 1)
	item19Site(w, f, 20)
	rc, gc := item19Cfgs(cfg, 5)
	if got := w.Agents.FertilizedCount(f); got != 0 {
		t.Fatalf("precondition: %d retained eggs", got)
	}
	laid := Oviposit(w, f, rc, gc)
	if laid != 3 {
		t.Fatalf("laid %d, want 3 (limited by 3 gametes)", laid)
	}
	if w.Agents.GametesCount[f] != 0 || w.Agents.SpermPackCount(f) != 1 {
		t.Fatalf("gametes=%d packs=%d, want 0 and 1", w.Agents.GametesCount[f], w.Agents.SpermPackCount(f))
	}
}

// 19.1: without sperm nothing can be fertilized, so nothing is laid.
func TestOvipositWithoutSpermLaysNothing(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	f := item19Female(w, 3, 0)
	item19Site(w, f, 20)
	rc, gc := item19Cfgs(cfg, 5)
	if laid := Oviposit(w, f, rc, gc); laid != 0 {
		t.Fatalf("laid %d, want 0", laid)
	}
	if w.Agents.GametesCount[f] != 3 {
		t.Fatalf("gametes changed to %d", w.Agents.GametesCount[f])
	}
}

// 19.1: the filter allows oviposition with gametes and packs but no retained eggs.
func TestFilterAllowsOvipositWhenFertilizable(t *testing.T) {
	ovip := func(gametes int32, packs int) int32 {
		w := world.New(testCfg())
		f := item19Female(w, gametes, packs)
		w.Agents.PosX[f], w.Agents.PosY[f], w.Agents.Direction[f], w.Agents.Speed[f] = 25, 25, 2, 1
		for n := 0; n < w.Config.NumNutrients; n++ {
			w.Agents.Reserves[f*w.Config.NumNutrients+n] = 50
		}
		item19Site(w, f, 20)
		ctx := setupPerceptionContext(w)
		i := w.Config.BehaviorIdx(world.BehOffOviposit)
		w.Agents.VDecision[f*w.Config.NumBehaviors+i] = 100
		applyFilters(ctx, f)
		return w.Agents.VDecision[f*w.Config.NumBehaviors+i]
	}
	if got := ovip(3, 1); got != 100 {
		t.Errorf("gametes+packs: weight %d, want 100", got)
	}
	if got := ovip(3, 0); got != 0 {
		t.Errorf("no packs: weight %d, want 0", got)
	}
	if got := ovip(0, 1); got != 0 {
		t.Errorf("no gametes: weight %d, want 0", got)
	}
}

func item19Ont(cfg world.Config) OntogenyConfig {
	oc := testOntogenyCfg()
	oc.NumStages = 3
	oc.Stages = append(oc.Stages, oc.Stages[1])
	oc.Stages[1].CyclesRequired = 20
	oc.Stages[2].CyclesRequired = 40
	oc.EnvBuilder = formulas.NewEnvBuilder(oc.Eval, cfg)
	return oc
}

func item19Immature(w *world.World, stage int32) int {
	cfg := w.Config
	idx := w.AddAgent()
	a := w.Agents
	a.StageID[idx] = stage
	a.Sex[idx] = world.SexFemale
	a.Situation[idx] = world.SituationImmature
	for n := 0; n < cfg.NumNutrients; n++ {
		a.Reserves[idx*cfg.NumNutrients+n] = 50
	}
	return idx
}

// 19.2: CyclesRequired is compared with accumulated age, not time in stage.
func TestStageTransitionUsesAccumulatedAge(t *testing.T) {
	cfg := testCfg()
	cfg.NumStages = 3
	cfg.NumPrototypes = 4
	w := world.New(cfg)
	oc := item19Ont(cfg)
	idx := item19Immature(w, 1)
	w.Agents.TimeInStage[idx] = 100 // Long time in stage, but young.
	w.Agents.Age[idx] = 5
	if EvaluateStageTransition(w, idx, oc) {
		t.Fatal("transitioned with age 5 < 20 (time in stage must not count)")
	}
	w.Agents.TimeInStage[idx] = 0
	w.Agents.Age[idx] = 20
	if !EvaluateStageTransition(w, idx, oc) {
		t.Fatal("expected transition with accumulated age 20 >= 20")
	}
	if w.Agents.StageID[idx] != 2 || w.Agents.Age[idx] != 20 {
		t.Fatalf("stage=%d age=%d, want 2 and 20 (age is kept)", w.Agents.StageID[idx], w.Agents.Age[idx])
	}
}

// 19.2: each stage change clears memory and fixes the morphology again.
func TestStageChangeResetsMemoryAndFixesMorphology(t *testing.T) {
	cfg := testCfg()
	cfg.NumStages = 3
	cfg.NumPrototypes = 4
	w := world.New(cfg)
	oc := item19Ont(cfg)
	if err := oc.Registry.Compile("morph.default.0", "42"); err != nil {
		t.Fatal(err)
	}
	idx := item19Immature(w, 1)
	a := w.Agents
	a.Age[idx] = 25
	slots := cfg.NumSubstrates + cfg.NumResourceTypes + cfg.NumPrototypes
	a.MemoryNumPerceived[idx*slots] = 7
	a.MemoryLastPerceived[idx*slots] = 3
	a.MemoryNumBehavior[idx*cfg.NumBehaviors] = 4
	a.LastOpponentAction[idx] = 2
	if a.MorphologyFixed[idx] {
		t.Fatal("precondition: morphology already fixed")
	}
	if !EvaluateStageTransition(w, idx, oc) {
		t.Fatal("expected transition")
	}
	if a.StageID[idx] != 2 {
		t.Fatalf("stage %d, want 2 (still immature)", a.StageID[idx])
	}
	if a.MemoryNumPerceived[idx*slots] != 0 || a.MemoryLastPerceived[idx*slots] != -1 ||
		a.MemoryNumBehavior[idx*cfg.NumBehaviors] != 0 || a.LastOpponentAction[idx] != 0 {
		t.Fatalf("memory not reset: %d %d %d %d", a.MemoryNumPerceived[idx*slots], a.MemoryLastPerceived[idx*slots], a.MemoryNumBehavior[idx*cfg.NumBehaviors], a.LastOpponentAction[idx])
	}
	if !a.MorphologyFixed[idx] || a.MorphologyCont[idx*cfg.NumCharacters] != 42 {
		t.Fatalf("morphology not fixed on stage change: fixed=%v value=%v",
			a.MorphologyFixed[idx], a.MorphologyCont[idx*cfg.NumCharacters])
	}
}

// 19.3: viability is read at [observed = stage 1, perceiver = carrier], not
// at [carrier, carrier].
func TestEggViabilityReadsCarrierRowOfStageOne(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	carrier := w.AddAgent()
	a := w.Agents
	a.StageID[carrier] = -1
	a.PrototypeID[carrier] = 0
	a.Sex[carrier] = world.SexMale
	a.Situation[carrier] = world.SituationRegular
	proto := getPerceiverIndex(a, carrier, cfg)
	if proto == 0 {
		t.Fatal("test needs a carrier perceiver index different from stage 1 (0)")
	}
	w.Eggs.Count = 1
	w.Eggs.CarrierAgentIdx[0] = int32(carrier)
	w.Eggs.CarrierResourceIdx[0] = -1
	reg, eval, env := eggViabilityCtx(w)
	// Legacy cell [carrier, stage 1]: certain death.
	_ = reg.Compile(InteractionKeyAgent(0, proto, EggSurviveBehaviorIdx(cfg)), "0")
	_ = reg.Compile(InteractionKeyAgent(0, proto, EggDieBehaviorIdx(cfg)), "1")
	// Old cell [carrier, carrier]: certain survival; it must be ignored.
	_ = reg.Compile(InteractionKeyAgent(proto, proto, EggSurviveBehaviorIdx(cfg)), "1")
	_ = reg.Compile(InteractionKeyAgent(proto, proto, EggDieBehaviorIdx(cfg)), "0")
	if died := EvaluateEggViability(w, reg, eval, env); died != 1 {
		t.Fatalf("died=%d, want 1 (legacy cell [carrier, stage 1])", died)
	}
}

// 19.3: eggs in oviposition sites always survive (decision: no per-site viability).
func TestEggViabilitySiteAlwaysSurvives(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	s := w.Resources.Count
	w.Resources.TypeID[s] = world.ResourceTypeOvipositionSite
	w.Resources.Count++
	w.Eggs.Count = 1
	w.Eggs.CarrierAgentIdx[0] = -1
	w.Eggs.CarrierResourceIdx[0] = int32(s)
	reg, eval, env := eggViabilityCtx(w)
	for i := 0; i < 50; i++ {
		if EvaluateEggViability(w, reg, eval, env) != 0 || w.Eggs.Count != 1 {
			t.Fatal("site egg died")
		}
	}
}
