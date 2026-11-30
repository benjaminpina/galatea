package systems

import (
	"testing"

	"galatea/engine/internal/kernel/world"
)

func addContAdult(w *world.World, x, y float64, sex uint8) int {
	cfg := w.Config
	i := w.AddAgent()
	a := w.Agents
	a.PosX[i], a.PosY[i] = x, y
	a.Direction[i] = 2
	a.Speed[i] = 1
	a.Sex[i] = sex
	a.StageID[i] = -1
	a.PrototypeID[i] = 0
	a.Situation[i] = world.SituationRegular
	for n := 0; n < cfg.NumNutrients; n++ {
		a.Reserves[i*cfg.NumNutrients+n] = 50
	}
	return i
}

func addSource(w *world.World, x, y float64, typ int32) {
	r := w.Resources
	n := r.Count
	r.PosX[n], r.PosY[n] = x, y
	r.TypeID[n] = typ
	r.Level[n] = 50
	r.Quality[n] = 10
	r.Count++
}

func tendencySum(w *world.World, idx int) int32 {
	var s int32
	for d := 0; d < 8; d++ {
		s += w.Agents.Tendencies[idx*8+d]
	}
	return s
}

func TestDistanceRoundsLikeLegacy(t *testing.T) {
	cases := []struct {
		dx, dy, want float64
	}{
		{1, 1, 1}, // sqrt(2)=1.41 -> 1
		{2, 1, 2}, // 2.24 -> 2
		{3, 1, 3}, // 3.16 -> 3
		{2, 2, 3}, // 2.83 -> 3
		{3, 2, 4}, // 3.61 -> 4
		{0, 0, 0},
	}
	for _, c := range cases {
		if got := distance(0, 0, c.dx, c.dy); got != c.want {
			t.Errorf("distance(0,0,%v,%v) = %v, want %v", c.dx, c.dy, got, c.want)
		}
		if got := SubstrateEuclid(0, 0, int(c.dx), int(c.dy)); got != c.want {
			t.Errorf("SubstrateEuclid(%v,%v) = %v, want %v", c.dx, c.dy, got, c.want)
		}
	}
}

// With radius 1 all 8 neighbours are perceived (the diagonals included).
func TestRadiusOnePerceivesAllEightNeighbours(t *testing.T) {
	for dx := -1.0; dx <= 1; dx++ {
		for dy := -1.0; dy <= 1; dy++ {
			if dx == 0 && dy == 0 {
				continue
			}
			w := world.New(testCfg())
			idx := addContAdult(w, 25, 25, world.SexMale)
			addSource(w, 25+dx, 25+dy, 0)
			ctx := setupPerceptionContext(w)
			for i := range ctx.ResourceRadii {
				ctx.ResourceRadii[i] = 1
			}
			Perceive(ctx, idx)
			if tendencySum(w, idx) <= 0 {
				t.Errorf("neighbour (%v,%v) at radius 1 not perceived", dx, dy)
			}
		}
	}
}

// With radius 3 the rounded disc includes (3,1) (d=3.16) and excludes (3,2).
func TestRadiusThreeUsesRoundedDisc(t *testing.T) {
	for _, c := range []struct {
		dx, dy float64
		seen   bool
	}{{3, 1, true}, {2, 2, true}, {3, 2, false}, {4, 0, false}} {
		w := world.New(testCfg())
		idx := addContAdult(w, 25, 25, world.SexMale)
		addSource(w, 25+c.dx, 25+c.dy, 0)
		ctx := setupPerceptionContext(w)
		for i := range ctx.ResourceRadii {
			ctx.ResourceRadii[i] = 3
		}
		Perceive(ctx, idx)
		if got := tendencySum(w, idx) > 0; got != c.seen {
			t.Errorf("(%v,%v) radius 3: perceived=%v, want %v", c.dx, c.dy, got, c.seen)
		}
	}
}

// Feeding needs a contiguous source: a perceived but distant one is vetoed.
func TestFeedingRequiresContiguousSource(t *testing.T) {
	feed := behaviorOffsetFeed
	for _, c := range []struct {
		x    float64
		want int32
	}{{26, 7}, {29, 0}} {
		w := world.New(testCfg())
		idx := addContAdult(w, 25, 25, world.SexMale)
		addSource(w, c.x, 25, 0)
		ctx := setupPerceptionContext(w)
		if err := ctx.Formulas.Compile(InteractionKeySource(0, getPerceiverIndex(w.Agents, idx, w.Config), feed), "7"); err != nil {
			t.Fatal(err)
		}
		Perceive(ctx, idx)
		if got := w.Agents.VDecision[idx*w.Config.NumBehaviors+feed]; got != c.want {
			t.Errorf("source at x=%v: feed weight %d, want %d", c.x, got, c.want)
		}
	}
}

func agentInteractionSetup(t *testing.T, w *world.World, ctx *PerceptionContext, perceiver int, behavior int) {
	t.Helper()
	// Observed adult male (proto 0) and female both map through their own
	// perceiver index; configure every observed index for this behavior.
	for obs := 0; obs < w.Config.NumPrototypes; obs++ {
		if err := ctx.Formulas.Compile(InteractionKeyAgent(obs, perceiver, behavior), "5"); err != nil {
			t.Fatal(err)
		}
	}
}

func TestFightAndCourtshipRequireContiguousTarget(t *testing.T) {
	cfg := testCfg()
	fightIdx := cfg.BehaviorIdx(world.BehOffFightAttack)
	courtIdx := cfg.BehaviorIdx(world.BehOffCourtDisplay)
	cases := []struct {
		name         string
		otherX       float64
		otherSex     uint8
		fight, court bool // expected weight > 0
	}{
		{"same sex contiguous", 26, world.SexMale, true, false},
		{"opposite sex contiguous", 26, world.SexFemale, true, true},
		{"opposite sex perceived but far", 30, world.SexFemale, false, false},
	}
	for _, c := range cases {
		w := world.New(cfg)
		idx := addContAdult(w, 25, 25, world.SexMale)
		addContAdult(w, c.otherX, 25, c.otherSex)
		ctx := setupPerceptionContext(w)
		p := getPerceiverIndex(w.Agents, idx, cfg)
		agentInteractionSetup(t, w, ctx, p, fightIdx)
		agentInteractionSetup(t, w, ctx, p, courtIdx)
		Perceive(ctx, idx)
		vd := w.Agents.VDecision[idx*cfg.NumBehaviors:]
		if (vd[fightIdx] > 0) != c.fight {
			t.Errorf("%s: fight weight %d, want >0 = %v", c.name, vd[fightIdx], c.fight)
		}
		if (vd[courtIdx] > 0) != c.court {
			t.Errorf("%s: court weight %d, want >0 = %v", c.name, vd[courtIdx], c.court)
		}
	}
}

// The critical level uses "<": a reserve exactly at the level is not critical.
func TestCriticalLevelIsStrict(t *testing.T) {
	cfg := testCfg()
	fightIdx := cfg.BehaviorIdx(world.BehOffFightAttack)
	for _, c := range []struct {
		reserve int32
		fights  bool
	}{{5, true}, {4, false}} {
		w := world.New(cfg)
		idx := addContAdult(w, 25, 25, world.SexMale)
		addContAdult(w, 26, 25, world.SexMale)
		w.Agents.Reserves[idx*cfg.NumNutrients] = c.reserve
		ctx := setupPerceptionContext(w)
		ctx.Ref = &AgentRef{
			MaxReserves:      []int32{100, 100},
			CriticalReserves: []int32{5, 5},
		}
		agentInteractionSetup(t, w, ctx, getPerceiverIndex(w.Agents, idx, cfg), fightIdx)
		Perceive(ctx, idx)
		if got := w.Agents.VDecision[idx*cfg.NumBehaviors+fightIdx] > 0; got != c.fights {
			t.Errorf("reserve %d: fight allowed=%v, want %v", c.reserve, got, c.fights)
		}
	}
}

// Without a contiguous target the decision becomes rest (legacy ForzarReposo).
func TestMissingTargetForcesRest(t *testing.T) {
	cfg := testCfg()
	for _, beh := range []int{
		cfg.BehaviorIdx(world.BehOffFightAttack),
		cfg.BehaviorIdx(world.BehOffCourtDisplay),
		ovipositBehaviorIdx(cfg),
	} {
		w := world.New(cfg)
		idx := addContAdult(w, 25, 25, world.SexFemale)
		addContAdult(w, 35, 25, world.SexMale) // too far
		ctx := setupPerceptionContext(w)
		w.Agents.Decision[idx] = uint8(beh)
		w.Agents.State[idx] = world.StateUndecided
		EstablishInteraction(w, idx, ctx.AgentGrid, ctx.ResourceGrid)
		if w.Agents.Decision[idx] != behaviorRest || w.Agents.State[idx] != world.StateDecided ||
			w.Agents.Situation[idx] != world.SituationRegular || w.Agents.InteractantIdx[idx] != -1 {
			t.Errorf("behavior %d: decision=%d state=%d interactant=%d, want forced rest",
				beh, w.Agents.Decision[idx], w.Agents.State[idx], w.Agents.InteractantIdx[idx])
		}
	}
}

func TestContiguousTargetChosenByLegacyPriority(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	self := addContAdult(w, 25, 25, world.SexMale) // facing north (2)
	addContAdult(w, 24, 26, world.SexFemale)       // behind-left, priority 7
	front := addContAdult(w, 25, 24, world.SexFemale)
	addContAdult(w, 26, 25, world.SexFemale) // east, priority 6
	ctx := setupPerceptionContext(w)
	for i := 0; i < 50; i++ {
		if got := findContiguousAgent(w, self, 25, 25, ctx.AgentGrid, true); got != int32(front) {
			t.Fatalf("picked %d, want the agent in front (%d)", got, front)
		}
	}
	// The same cell outranks everything.
	same := addContAdult(w, 25, 25, world.SexFemale)
	ctx = setupPerceptionContext(w)
	if got := findContiguousAgent(w, self, 25, 25, ctx.AgentGrid, true); got != int32(same) {
		t.Fatalf("picked %d, want the same-cell agent (%d)", got, same)
	}
}

func TestContiguousTieBreakIsRandom(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	self := addContAdult(w, 25, 25, world.SexMale)
	b := addContAdult(w, 26, 25, world.SexFemale)
	c := addContAdult(w, 26, 25, world.SexFemale)
	ctx := setupPerceptionContext(w)
	seen := map[int32]int{}
	for i := 0; i < 400; i++ {
		seen[findContiguousAgent(w, self, 25, 25, ctx.AgentGrid, true)]++
	}
	if seen[int32(b)] < 100 || seen[int32(c)] < 100 {
		t.Fatalf("tie not broken uniformly: %v", seen)
	}
}

// Legacy: the best-priority pick is discarded (not replaced) when it is no
// longer undecided, so the caller ends up with no target.
func TestContiguousPickNotUndecidedGivesNoTarget(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	self := addContAdult(w, 25, 25, world.SexMale)
	front := addContAdult(w, 25, 24, world.SexFemale)
	addContAdult(w, 26, 25, world.SexFemale) // undecided, lower priority
	w.Agents.State[front] = world.StateDecided
	ctx := setupPerceptionContext(w)
	if got := findContiguousAgent(w, self, 25, 25, ctx.AgentGrid, true); got != -1 {
		t.Fatalf("picked %d, want -1", got)
	}
}

func TestContiguousSourceChosenByPriority(t *testing.T) {
	w := world.New(testCfg())
	addSource(w, 24, 26, 0) // SW
	addSource(w, 25, 24, 0) // front
	ctx := setupPerceptionContext(w)
	if got := findContiguousResource(w, 25, 25, 2, 0, ctx.ResourceGrid); got != 1 {
		t.Fatalf("picked source %d, want 1 (front)", got)
	}
}

// Radius 0 perceives what shares the agent's cell (legacy Dist <= Rad).
func TestRadiusZeroPerceivesSameCellOnly(t *testing.T) {
	cfg := testCfg()
	feed := behaviorOffsetFeed
	fight := cfg.BehaviorIdx(world.BehOffFightAttack)
	for _, c := range []struct {
		dx   float64
		want bool
	}{{0, true}, {1, false}} {
		w := world.New(cfg)
		idx := addContAdult(w, 25, 25, world.SexMale)
		addSource(w, 25+c.dx, 25, 0)
		addContAdult(w, 25+c.dx, 25, world.SexMale)
		ctx := setupPerceptionContext(w)
		for i := range ctx.ResourceRadii {
			ctx.ResourceRadii[i] = 0
		}
		for i := range ctx.AgentRadii {
			ctx.AgentRadii[i] = 0
		}
		p := getPerceiverIndex(w.Agents, idx, cfg)
		if err := ctx.Formulas.Compile(InteractionKeySource(0, p, feed), "7"); err != nil {
			t.Fatal(err)
		}
		agentInteractionSetup(t, w, ctx, p, fight)
		Perceive(ctx, idx)
		vd := w.Agents.VDecision[idx*cfg.NumBehaviors:]
		if (vd[feed] > 0) != c.want || (vd[fight] > 0) != c.want {
			t.Errorf("dx=%v: feed=%d fight=%d, want perceived=%v", c.dx, vd[feed], vd[fight], c.want)
		}
	}
}

// TestFiltersApplyToAllAgents is the item 33 regression: zeroIfValid used to
// compare the ABSOLUTE index (vdBase+behavior) with NumBehaviors, so only agent
// 0 was filtered. Here the perceiver is agent 2 and has no contiguous mate or
// contender: its fight and courtship weights must be zeroed.
func TestFiltersApplyToAllAgents(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	addContAdult(w, 5, 5, world.SexMale)
	addContAdult(w, 40, 40, world.SexFemale)
	idx := addContAdult(w, 25, 25, world.SexMale) // alone: agent index 2
	ctx := setupPerceptionContext(w)
	vdBase := idx * cfg.NumBehaviors
	behs := []int{
		cfg.BehaviorIdx(world.BehOffFightAttack),
		cfg.BehaviorIdx(world.BehOffFightDefend),
		cfg.BehaviorIdx(world.BehOffCourtDisplay),
		cfg.BehaviorIdx(world.BehOffCourtEscalate),
	}
	for _, b := range behs {
		w.Agents.VDecision[vdBase+b] = 100
	}
	applyFilters(ctx, idx)
	for _, b := range behs {
		if got := w.Agents.VDecision[vdBase+b]; got != 0 {
			t.Fatalf("behavior %d should be zeroed for agent %d without contiguous adult, got %d", b, idx, got)
		}
	}
}
