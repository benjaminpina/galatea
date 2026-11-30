package world

// EventStats holds cumulative event counters for statistical validation
// against the legacy (docs/validacion/). The Hot Path only increments plain
// integers: no allocation and no branches. The validation harness
// (cmd/validate) reads the counters after each tick and writes the deltas.
// Decision counters are filled once per tick, right after the action phase.
type EventStats struct {
	// Decisions by category, counted after Act (legacy: after TAgente.Actua).
	DecMove, DecRest, DecFeed                 int64
	DecFightDisplay, DecFightEscalate         int64
	DecFightRetreat                           int64
	DecCourtDisplay, DecCourtEscalate         int64
	DecCourtAccept, DecCourtReject            int64
	DecOviposit, DecDie                       int64
	CombatsStarted, CourtshipsStarted         int64
	CombatWins                                int64
	Copulations, PacketsTransferred           int64
	EggsFertilized, EggsLaid, Hatched         int64 // EggsFertilized: only at copulation
	DeathsStarvation, DeathsAge, DeathsDecide int64
	DeathsEgg                                 int64
}
