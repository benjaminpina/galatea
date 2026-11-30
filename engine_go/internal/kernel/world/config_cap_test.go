package world

import "testing"

func TestClampPerceptionRadius(t *testing.T) {
	c := Config{}
	if got := c.ClampPerceptionRadius(500); got != 500 {
		t.Errorf("no cap: %v, want 500", got)
	}
	c.MaxPerceptionRadius = 12
	cases := []struct{ in, want float64 }{{500, 12}, {12, 12}, {7, 7}, {0, 0}, {-1, -1}}
	for _, tc := range cases {
		if got := c.ClampPerceptionRadius(tc.in); got != tc.want {
			t.Errorf("clamp(%v) = %v, want %v", tc.in, got, tc.want)
		}
	}
}
