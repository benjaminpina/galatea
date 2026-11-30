package systems

import (
	"math/rand/v2"

	"galatea/engine/internal/kernel/rng"
)

// testRng returns an entropy-seeded generator for tests that call stochastic
// helpers directly (the same default a world gets from world.New).
func testRng() *rand.Rand { return rng.New(nil) }
