package formulas

import "testing"

// RunInt rounds like the legacy Calculate.GetInt (halves away from zero)
// instead of truncating.
func TestRunIntRoundsLikeLegacyGetInt(t *testing.T) {
	cases := []struct {
		formula string
		want    int
	}{
		{"2.4", 2}, {"2.5", 3}, {"2.6", 3},
		{"-2.4", -2}, {"-2.5", -3}, {"-2.6", -3},
		{"7", 7}, {"10 / 4", 3}, {"0.49", 0},
	}
	reg := NewRegistry()
	eval := NewEvaluator(16)
	for _, c := range cases {
		if err := reg.Compile("t.x", c.formula); err != nil {
			t.Fatalf("%q: %v", c.formula, err)
		}
		got, err := eval.RunProgramInt(reg.MustGet("t.x"))
		if err != nil {
			t.Fatalf("%q: %v", c.formula, err)
		}
		if got != c.want {
			t.Errorf("%q: RunProgramInt = %d, want %d", c.formula, got, c.want)
		}
	}
}

func TestRoundToIntNonFinite(t *testing.T) {
	var zero float64
	if got := roundToInt(zero / zero); got != 0 {
		t.Errorf("NaN -> %d, want 0", got)
	}
}
