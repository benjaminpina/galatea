// Command validate runs one repetition of a project and writes one CSV row per
// tick with the population counts and the mean reserves. It is the engine side
// of the statistical validation against the legacy (docs/validacion/): the
// legacy side prints the same columns from docs/validacion/legacy/galateac_val.lpr.
//
// Usage:
//
//	validate --file project.db --cycles 2000 --out run.csv
//
// The project file is modified by the run (the engine writes its results
// into it), so pass a copy.
package main

import (
	"flag"
	"fmt"
	"os"

	"galatea/engine/internal/adapters/storage"
	"galatea/engine/internal/kernel"
	"galatea/engine/internal/kernel/world"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func run() error {
	file := flag.String("file", "", "project database (a copy: the run writes into it)")
	cycles := flag.Int("cycles", 2000, "number of ticks")
	out := flag.String("out", "", "CSV output path")
	flag.Parse()
	if *file == "" || *out == "" {
		return fmt.Errorf("--file and --out are required")
	}
	db, err := storage.Open(*file)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()
	envID, _, err := storage.ResolveEnvironment(db, "", 0)
	if err != nil {
		return err
	}
	cfg := kernel.DefaultEngineConfig(envID)
	cfg.WriteBufferCfg = storage.WriteBufferConfig{MaxRecords: 50000, TickInterval: 500}
	engine, err := kernel.Build(db, cfg)
	if err != nil {
		return fmt.Errorf("build engine: %w", err)
	}
	f, err := os.Create(*out)
	if err != nil {
		return err
	}
	defer f.Close()
	fmt.Fprintln(f, "tick,eggs,immature,males,females,mean_r1,mean_r2")
	w := engine.World
	nn := w.Config.NumNutrients
	for tick := 1; tick <= *cycles; tick++ {
		engine.Tick()
		a := w.Agents
		var immature, males, females int
		sum := make([]float64, nn)
		for i := 0; i < a.Count; i++ {
			if a.StageID[i] >= 0 {
				immature++
			} else if a.Sex[i] == world.SexMale {
				males++
			} else if a.Sex[i] == world.SexFemale {
				females++
			}
			for n := 0; n < nn; n++ {
				sum[n] += float64(a.Reserves[i*nn+n])
			}
		}
		mean := func(n int) float64 {
			if a.Count == 0 || n >= nn {
				return 0
			}
			return sum[n] / float64(a.Count)
		}
		fmt.Fprintf(f, "%d,%d,%d,%d,%d,%.4f,%.4f\n",
			tick, w.Eggs.Count, immature, males, females, mean(0), mean(1))
	}
	return engine.Finish("finished")
}
