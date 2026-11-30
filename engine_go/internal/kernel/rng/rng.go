// Package rng builds the random generators used by the engine.
//
// Each engine owns exactly one *rand.Rand, shared by its world, its formula
// registry and its tick loop. The generator is not safe for concurrent use, and
// needs no lock because a tick runs on a single goroutine. Two engines never
// share a generator.
package rng

import "math/rand/v2"

// New returns a generator. With a nil seed it is seeded from the runtime's
// entropy, so every run differs (the default behaviour). With a seed, the
// sequence is fully determined by it.
func New(seed *uint64) *rand.Rand {
	if seed == nil {
		return rand.New(rand.NewPCG(rand.Uint64(), rand.Uint64()))
	}
	// The second PCG word is derived from the first so one number selects the stream.
	return rand.New(rand.NewPCG(*seed, *seed^0x9e3779b97f4a7c15))
}
