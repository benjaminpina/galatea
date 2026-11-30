package world

import (
	"math/rand/v2"

	"galatea/engine/internal/kernel/rng"
)

// World is the top-level container for all simulation state.
// It is constructed once during the Cold Path and mutated in-place during ticks.
type World struct {
	Config     Config
	Agents     *AgentArrays
	Eggs       *EggArrays
	Resources  *ResourceArrays
	Substrates *SubstrateMap
	Tick       int64
	// Rng is the engine's single random generator (not safe for concurrent
	// use; a tick runs on one goroutine). New seeds it from entropy; the engine
	// replaces it when a seed is configured.
	Rng *rand.Rand
	// SiteEggViability maps the resource index of each oviposition site to the
	// formulas of its egg survive/die weights (set by the loader; the engine
	// compiles them in the Cold Path).
	SiteEggViability map[int]SiteEggFormulas
}

// SiteEggFormulas holds the egg viability weight formulas of one oviposition
// site (legacy dynamic-matrix cells [5,1,2] and [5,1,12]).
type SiteEggFormulas struct {
	Survive string
	Die     string
}

// New creates a fully allocated World based on the given configuration.
func New(cfg Config) *World {
	agentCap := cfg.InitialCapacity
	eggCap := cfg.InitialCapacity / 2
	if eggCap < 64 {
		eggCap = 64
	}
	resCap := 256 // Reasonable default for resource instances.

	return &World{
		Config:     cfg,
		Agents:     NewAgentArrays(agentCap, cfg),
		Eggs:       NewEggArrays(eggCap, cfg),
		Resources:  NewResourceArrays(resCap),
		Substrates: NewSubstrateMap(cfg.GridWidth, cfg.GridHeight),
		Tick:       0,
		Rng:        rng.New(nil),
	}
}
