# Galatea Simulation Suite — Architecture Document

## Overview

Galatea is a high-performance 2D biological simulation engine for modeling autonomous agent reproductive strategies. The system is split into three isolated components communicating through a shared SQLite database per project workspace.

## Component Architecture

```
┌─────────────────────────────────────────────────────────────────────┐
│                    GALATEA SIMULATION SUITE                          │
├─────────────────┬──────────────────────┬────────────────────────────┤
│  Galatea Studio │   galateac (CLI)     │    galatea (Visualizer)    │
│  (Flutter)      │   (Go, headless)     │    (Go + Ebitengine)       │
│                 │                      │                            │
│  Design UI      │   Simulation Engine  │    2D Real-time Renderer   │
│  CRUD Editors   │   Tick Pipeline      │    Start/Pause/Stop        │
│  Export/Import  │   Result Recording   │    Zoom/Pan                │
└────────┬────────┴──────────┬───────────┴─────────────┬──────────────┘
         │                   │                         │
         └───────────────────┼─────────────────────────┘
                             │
                    ┌────────▼────────┐
                    │   galatea.db    │
                    │   (SQLite)      │
                    │   per project   │
                    └─────────────────┘
```

## Directory Structure

```
/Galatea/
├── docs/                    # Documentation and thesis PDFs
├── legacy_pascal/           # Reference legacy code (read-only)
├── workspaces/              # Project databases (one folder per project)
│   └── <project>/galatea.db
├── engine_go/               # Go simulation engine + visualizer
│   ├── cmd/cli/             # galateac - headless simulation runner
│   ├── cmd/gui/             # galatea - Ebitengine 2D visualizer
│   ├── internal/
│   │   ├── adapters/
│   │   │   ├── storage/     # SQLite persistence layer (CRUD + write buffer)
│   │   │   └── jsonexchange/# JSON import/export for components
│   │   └── kernel/
│   │       ├── engine.go    # Main engine: Build (Cold Path) + Tick (Hot Path)
│   │       ├── formulas/    # expr-lang/expr bytecode compiler + evaluator
│   │       ├── spatial/     # Spatial hash grid for O(N) proximity queries
│   │       ├── systems/     # Simulation systems (perception, decision, action, etc.)
│   │       ├── util/        # Shared utilities
│   │       └── world/       # SoA data structures + DB loader
│   └── bin/                 # Compiled binaries (gitignored)
└── editor_flutter/          # Flutter desktop scenario editor
    └── lib/src/
        ├── database/        # drift SQLite schema + DAOs
        ├── exchange/        # JSON export/import models
        ├── providers/       # Riverpod state management
        └── ui/              # Screen widgets (home, workspace, editors)
```

## Technology Stack

| Component        | Technology          | Purpose                                    |
|------------------|---------------------|--------------------------------------------|
| Kernel           | Go 1.26             | Simulation engine, DOD/SoA, zero-alloc hot path |
| Visualizer       | Go + Ebitengine 2.9 | GPU-accelerated 2D rendering               |
| Editor           | Flutter 3.44 + Dart | Desktop UI for scenario design             |
| Database         | SQLite (WAL mode)   | Shared persistence (Go: modernc.org/sqlite, Dart: drift) |
| Formulas         | expr-lang/expr      | Bytecode-compiled expression evaluation    |
| Spatial          | Custom hash grid    | O(N) proximity queries replacing legacy O(N²) |
| State mgmt       | Riverpod            | Reactive UI state in Flutter               |
| Exchange         | JSON                | Portable component sharing between projects |

## Data-Oriented Design (DOD) — Kernel Architecture

The simulation kernel strictly avoids Object-Oriented patterns. Agents are NOT objects; an agent is an integer index `i` into parallel contiguous slices:

```go
type AgentArrays struct {
    Count int
    PosX      []float64   // Agent i position: PosX[i]
    PosY      []float64
    Reserves  []int32     // Agent i nutrient n: Reserves[i*NumNutrients + n]
    Genotype  []float64   // Agent i locus l allele a: Genotype[i*NumLoci*2 + l*2 + a]
    // ... 30+ parallel slices
}
```

This guarantees CPU cache locality for hot-loop iterations and enables swap-and-pop O(1) deletion.

## Tick Pipeline (17 steps; 4 and 5 run fused)

Each simulation tick executes these systems in sequence:

1. Build perception context
2. Shuffle agent processing order (Fisher-Yates)
   - 2b. Evaluate reference values once per agent (`refreshRefs`)
3. Perceive (spatial hash → tendencies + VDecision). Agents in combat or courtship skip perception and only age their memory
4-5. Decide and establish interactions, fused in one pass per agent (roulette selection per situation; combat and courtship read the strategy matrices; the interaction step finds the contiguous target, which must still be undecided)
6. Act (execute behaviors: move, feed, signal)
   - 6b. Oviposition (females that decided to oviposit deposit their retained fertilized eggs)
7. Charge nutrient costs
8. Physiological update (age, starvation, old-age death)
9. Gametogenesis (adults at optimal reserves)
10. Sperm consumption (females)
11. Resolve combat dynamics (timeout → retreat), then courtship dynamics (mutual accept → copulation)
12. Ontogeny: egg viability, egg ageing, eclosion, then stage transitions
13. Remove dead agents (swap-and-pop + grid rebuild, or grid position update if none died)
14. Regenerate resources
15. Reset agent states for next tick
16. Record results to write buffer
17. `OnTick` callback

The numbering follows the step comments of `Engine.Tick`. Steps 4 and 5 are one pass (see below). Steps 2b and 6b are
sub-steps with their own comment in the code.

### Phase order versus the legacy `TProyecto.Itera`

The engine does not reproduce the legacy order of operations step by step. The
differences are deliberate and are also documented in the comment of
`Engine.Tick` (`engine_go/internal/kernel/engine.go`).

| Aspect | Legacy (`Itera`, `Proyectos.pas`) | Engine (`Tick`) |
|---|---|---|
| Perception order | Carousel: random starting agent, random direction | Random permutation of all agents (Fisher-Yates), new each tick |
| Decide and interact | One pass in list order, `Decide` then `EstableceInteracciones` per agent | One pass over the permutation, `Decide` then `EstablishInteraction` per agent (fused as in the legacy) |
| Act, costs, physiology | Per agent in list order inside one pass: `Actua`, `CobraNutrimentos`, `Actualiza`, stage evaluation, `Oviposita` | Act and oviposition over the permutation. Then costs, physiology, gametogenesis and sperm consumption as separate passes in index order |
| Ageing | `IncrementaEdad` at the start of the tick, before perception | Inside the physiological update, after acting |
| Copulation | Collected during the pass and run after it | Resolved in the courtship resolution phase after physiology |
| Dead agents | Collected and removed after the pass | Removed after ontogeny, followed by the spatial grid update |
| Eggs | Perceive, decide, update and evaluate each tick | Viability, ageing and eclosion as separate passes |

Why the differences are acceptable. The fidelity criterion asks for statistically
similar results, not identical runs, and randomness is part of the model.

- A uniform random permutation includes every start and direction the carousel
  can produce and removes the bias of a fixed list order.
- Perception reads the world and writes only the agent's own tendencies, so
  doing it as a full pass gives every agent the same snapshot of the world.
- The remaining order effect (an agent that acts earlier in a tick can change
  what a later one sees) is random in direction and averages out across agents
  and ticks.
- Moving ageing after acting shifts every agent by the same phase and does not
  change rates such as longevity or stage duration in ticks.

- Decide and interaction must stay fused. `findContiguousAgent` only accepts a
  target that is still undecided and regular (legacy `esIndeciso`/`stRegular`).
  In separate passes every agent is already decided and no combat or courtship
  can start. In the fused pass, a target later in the permutation is still
  undecided and is drawn into the interaction; one already processed is
  discarded and the initiator rests, as in the legacy. The random permutation
  removes the list-order bias of who can initiate.
Changing the phase order requires updating this section and the comment in
`Engine.Tick`.

## Database Schema (per project)

One SQLite file per project containing:
- **project_info** (singleton metadata)
- **nutrients** (0..N user-defined resource types)
- **substrates** + **substrate_compositions** (terrain types)
- **loci** (genetic loci with mutation parameters)
- **stages** (immature life stages with transition conditions)
- **prototypes** (adult archetypes with behavioral formulas)
- **resource_types** (dynamic element definitions)
- **environments** (scenario dimensions + placed elements)
- **substrate_map_rows** (terrain grid data)
- **sim_runs** + **sim_tick_counts** + **sim_events** (results)

All entity counts are dynamic (0..N). No hardcoded limits.

## Performance Characteristics

| Metric                        | Measured Value         |
|-------------------------------|------------------------|
| Formula evaluation            | 2.5M evals/sec         |
| Spatial hash query (10K)      | 2.0M queries/sec       |
| Full engine TPS (100 agents)  | ~1,000 TPS             |
| Full engine TPS (50 agents)   | ~3,000 TPS             |
| Write buffer throughput       | 170K records/sec       |
| World load time               | < 1ms                  |
| Visualizer FPS                | 60 FPS (stable)        |

## JSON Exchange Format

Components are shared between projects via versioned JSON files:

```json
{
  "schema_version": 1,
  "type": "loci_set",
  "loci": [
    {
      "name": "BodySize",
      "is_continuous": true,
      "dominant_value": 1.0,
      "mutation_rate_dom": 0.01,
      ...
    }
  ]
}
```

Supported types: `substrate_set`, `loci_set`, `prototype_set`.
Import resolves name conflicts by skipping duplicates.

## Build Commands

```bash
# Engine (headless CLI)
make cli          # → engine_go/bin/galateac

# Visualizer (2D GUI)
make gui          # → engine_go/bin/galatea

# Editor (Flutter desktop)
make editor       # → editor_flutter/build/linux/x64/release/bundle/

# All
make all

# Tests
cd engine_go && go test ./... -count=1
cd editor_flutter && flutter analyze
```

## Design Decisions

1. **One DB per project** — Complete isolation, portable, no shared-state conflicts.
2. **SQLite WAL mode** — Concurrent read (visualizer) while single writer (engine).
3. **expr-lang/expr** — Bytecode VM compiles formulas once (Cold Path), evaluates in nanoseconds (Hot Path).
4. **Spatial hash** — Cell size = max perception radius. Queries O(1) per cell, O(neighbors) total.
5. **Swap-and-pop removal** — Maintains slice contiguity without gaps or compaction.
6. **Write buffer** — Batches DB inserts (flush every 100 ticks or 10K records).
7. **Fisher-Yates shuffle** — Random agent order per tick prevents positional bias.
8. **Riverpod + drift** — Reactive streams for automatic UI refresh on data changes.
