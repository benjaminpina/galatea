package systems

import (
	"fmt"
	"sync/atomic"
)

// Registry-key cache.
//
// The interaction and substrate-formula keys are plain strings built from
// indices ("interaction.substrate.2.0.5"). Building them with fmt.Sprintf on
// every lookup allocated several strings per agent per tick in the Hot Path.
// The key text depends ONLY on its indices (never on the project), so one
// universal table, filled in the Cold Path by PrecomputeKeys, serves every
// engine in the process. Hot-path lookups are then a bounds check plus a slice
// read. Indices outside the table fall back to Sprintf, so correctness never
// depends on PrecomputeKeys having been called (tests, tools).
//
// The table is replaced atomically and only ever grows, so concurrent readers
// always see a complete, immutable snapshot.

type keyTable struct {
	observed, perceivers, behaviors int
	agent, source, substrate        []string // [(o*perceivers+p)*behaviors+b]
	attract, radius                 []string // [s*perceivers+p]
	tendency                        []string // [p*8+d], "tendency.<p>.<d>"
}

var keys atomic.Pointer[keyTable]

// PrecomputeKeys makes sure the key table covers observed indices
// [0,observed), perceivers [0,perceivers) and behaviors [0,behaviors). Call it
// from the Cold Path before running ticks. It is safe to call repeatedly.
func PrecomputeKeys(observed, perceivers, behaviors int) {
	old := keys.Load()
	if old != nil {
		observed = maxInt(observed, old.observed)
		perceivers = maxInt(perceivers, old.perceivers)
		behaviors = maxInt(behaviors, old.behaviors)
		if observed == old.observed && perceivers == old.perceivers && behaviors == old.behaviors {
			return
		}
	}
	n3 := observed * perceivers * behaviors
	n2 := observed * perceivers
	t := &keyTable{
		observed: observed, perceivers: perceivers, behaviors: behaviors,
		agent: make([]string, n3), source: make([]string, n3), substrate: make([]string, n3),
		attract: make([]string, n2), radius: make([]string, n2),
		tendency: make([]string, perceivers*8),
	}
	for p := 0; p < perceivers; p++ {
		for d := 0; d < 8; d++ {
			t.tendency[p*8+d] = fmt.Sprintf("tendency.%d.%d", p, d)
		}
	}
	for o := 0; o < observed; o++ {
		for p := 0; p < perceivers; p++ {
			t.attract[o*perceivers+p] = fmt.Sprintf("substrate_attract.%d.%d", o, p)
			t.radius[o*perceivers+p] = fmt.Sprintf("substrate_radius.%d.%d", o, p)
			for b := 0; b < behaviors; b++ {
				i := (o*perceivers+p)*behaviors + b
				t.agent[i] = fmt.Sprintf("interaction.agent.%d.%d.%d", o, p, b)
				t.source[i] = fmt.Sprintf("interaction.source.%d.%d.%d", o, p, b)
				t.substrate[i] = fmt.Sprintf("interaction.substrate.%d.%d.%d", o, p, b)
			}
		}
	}
	keys.Store(t)
}

// idx3 returns the flat index for (o,p,b), or -1 when outside the table.
func (t *keyTable) idx3(o, p, b int) int {
	if t == nil || o < 0 || p < 0 || b < 0 || o >= t.observed || p >= t.perceivers || b >= t.behaviors {
		return -1
	}
	return (o*t.perceivers+p)*t.behaviors + b
}

func (t *keyTable) idx2(s, p int) int {
	if t == nil || s < 0 || p < 0 || s >= t.observed || p >= t.perceivers {
		return -1
	}
	return s*t.perceivers + p
}

// TendencyKey returns the registry key of the base tendency formula of a
// perceiver for the 0-based direction slot d ("tendency.<p>.<d>").
func TendencyKey(perceiverIdx, d int) string {
	if t := keys.Load(); t != nil && perceiverIdx >= 0 && d >= 0 && d < 8 && perceiverIdx < t.perceivers {
		return t.tendency[perceiverIdx*8+d]
	}
	return fmt.Sprintf("tendency.%d.%d", perceiverIdx, d)
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
