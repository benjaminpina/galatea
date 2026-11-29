package systems

import (
	"testing"

	"galatea/engine/internal/kernel/formulas"
	"galatea/engine/internal/kernel/world"
)

// EvalRefValues skips building the agent environment when every reference
// formula is constant. This test pins that the skip never hides variables from
// a formula that needs them, including one compiled AFTER a first evaluation.
func TestEvalRefValuesSetsVarsOnlyWhenNeeded(t *testing.T) {
	cfg := testCfg()
	w := world.New(cfg)
	idx := w.AddAgent()
	w.Agents.Age[idx] = 7
	w.Agents.PrototypeID[idx] = 0

	reg := formulas.NewRegistry()
	eval := formulas.NewEvaluator(64)
	env := formulas.NewEnvBuilder(eval, cfg)
	ref := NewAgentRef(cfg.NumNutrients, cfg.NumBehaviors)

	// Constant formulas only: values come out right without the environment.
	if err := reg.Compile("metabolism.0.max", "250"); err != nil {
		t.Fatal(err)
	}
	EvalRefValues(w, idx, reg, eval, env, ref)
	if ref.MaxReserves[0] != 250 {
		t.Fatalf("constant: MaxReserves[0] = %d, want 250", ref.MaxReserves[0])
	}
	if ref.keys.needsVars {
		t.Fatal("all-constant registry should not need agent variables")
	}
	if _, set := eval.Env()["Age"]; set {
		t.Fatal("agent variables were built although no reference formula needs them")
	}

	// A dynamic formula compiled later must be noticed (registry version).
	if err := reg.Compile("metabolism.0.max", "Age + 100"); err != nil {
		t.Fatal(err)
	}
	EvalRefValues(w, idx, reg, eval, env, ref)
	if ref.MaxReserves[0] != 107 {
		t.Fatalf("dynamic: MaxReserves[0] = %d, want 107 (Age 7 + 100)", ref.MaxReserves[0])
	}

	// Per-agent: the value follows the agent's state.
	w.Agents.Age[idx] = 20
	EvalRefValues(w, idx, reg, eval, env, ref)
	if ref.MaxReserves[0] != 120 {
		t.Fatalf("dynamic, older agent: MaxReserves[0] = %d, want 120", ref.MaxReserves[0])
	}
}
