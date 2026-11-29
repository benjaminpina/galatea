package systems

import (
	"fmt"
	"testing"

	"galatea/engine/internal/kernel/formulas"
	"galatea/engine/internal/kernel/world"
)

// Two male and two female prototypes with NON-contiguous database IDs
// (M: 1,2  F: 5,6). Each agent that matures into a given prototype must end up
// with that prototype's PrototypeID (DB id - 1), the matching perceiver index,
// and its OWN per-prototype morphology formula (morph.<DB id>.<char>.gen).
// Before the explicit mapping, a matured agent stored its index within the sex,
// so females got 0/1 (the males' IDs) and perceiver indices fell out of range.
func TestMaturedAgentGetsOwnPrototypeIdentity(t *testing.T) {
	cases := []struct {
		female       bool
		withinSex    int
		wantProtoID  int32
		wantDBID     int
		wantPerceive int
	}{
		{false, 0, 0, 1, 2},
		{false, 1, 1, 2, 3},
		{true, 0, 4, 5, 4},
		{true, 1, 5, 6, 5},
	}
	for _, tc := range cases {
		name := fmt.Sprintf("female=%v/within=%d", tc.female, tc.withinSex)
		t.Run(name, func(t *testing.T) {
			cfg := testCfg()
			cfg.NumStages = 2
			cfg.NumPrototypesM = 2
			cfg.NumPrototypesF = 2
			cfg.NumPrototypes = 6
			cfg.ProtoIDsM = []int32{0, 1}
			cfg.ProtoIDsF = []int32{4, 5}
			cfg.PerceiverOfProto = map[int32]int{0: 2, 1: 3, 4: 4, 5: 5}
			w := world.New(cfg)

			ontCfg := testOntogenyCfg()
			ontCfg.NumPrototypesM = 2
			ontCfg.NumPrototypesF = 2
			ontCfg.AssignmentPriorityM = []int{tc.withinSex}
			ontCfg.AssignmentPriorityF = []int{tc.withinSex}
			// Distinct morphology formula per DB prototype id (character 0).
			for _, dbID := range []int{1, 2, 5, 6} {
				if err := ontCfg.Registry.Compile(fmt.Sprintf("morph.%d.0.gen", dbID), fmt.Sprintf("%d", dbID*100)); err != nil {
					t.Fatal(err)
				}
			}
			ontCfg.EnvBuilder = formulas.NewEnvBuilder(ontCfg.Eval, cfg)

			idx := w.AddAgent()
			a := w.Agents
			a.StageID[idx] = 1
			a.TimeInStage[idx] = 25
			a.Reserves[idx*cfg.NumNutrients+0] = 50
			a.Reserves[idx*cfg.NumNutrients+1] = 50
			if tc.female {
				a.Sex[idx] = world.SexFemale
			} else {
				a.Sex[idx] = world.SexMale
			}
			if !EvaluateStageTransition(w, idx, ontCfg) || a.StageID[idx] != -1 {
				t.Fatal("agent did not mature")
			}
			if a.PrototypeID[idx] != tc.wantProtoID {
				t.Errorf("PrototypeID = %d, want %d", a.PrototypeID[idx], tc.wantProtoID)
			}
			if got := getPerceiverIndex(a, idx, cfg); got != tc.wantPerceive {
				t.Errorf("perceiver index = %d, want %d", got, tc.wantPerceive)
			}
			if got := a.MorphologyCont[idx*cfg.NumCharacters]; got != float64(tc.wantDBID*100) {
				t.Errorf("morphology = %v, want %d (formula of prototype %d)", got, tc.wantDBID*100, tc.wantDBID)
			}
		})
	}
}
