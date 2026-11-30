// Command validate runs one repetition of a project and writes one CSV row per
// tick with the population counts and the mean reserves. It is the engine side
// of the statistical validation against the legacy (docs/validacion/): the
// legacy side prints the same columns from docs/validacion/legacy/galateac_val.lpr.
//
// Usage:
//
//	validate --file project.db --cycles 2000 --out run.csv [--seed N] [--sites-only]
//
// --seed makes the run reproducible (item 37). --sites-only restricts
// oviposition to oviposition sites, as in the legacy (item 48; see
// world.Config.OvipositSitesOnly). --legacy-sperm reproduces the legacy
// decay of sperm packs (systems.ReproductionConfig.LegacySpermRounding); it is
// only used to explain differences, never in the main comparison.
//
// The project file is modified by the run (the engine writes its results
// into it), so pass a copy.
package main

import (
	"flag"
	"fmt"
	"math"
	"os"
	"reflect"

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
	seed := flag.Uint64("seed", 0, "random seed (omit for an entropy seed)")
	sitesOnly := flag.Bool("sites-only", false, "oviposit only on oviposition sites (legacy behavior)")
	legacySperm := flag.Bool("legacy-sperm", false, "legacy sperm-pack decay: no floor of 1 (packs may never deplete)")
	flag.Parse()
	seedSet := false
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "seed" {
			seedSet = true
		}
	})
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
	if seedSet {
		cfg.Seed = seed
	}
	engine, err := kernel.Build(db, cfg)
	if err != nil {
		return fmt.Errorf("build engine: %w", err)
	}
	engine.World.Config.OvipositSitesOnly = *sitesOnly
	engine.ReproCfg.LegacySpermRounding = *legacySperm
	f, err := os.Create(*out)
	if err != nil {
		return err
	}
	defer f.Close()
	fmt.Fprintln(f, "tick,eggs,immature,males,females,mean_r1,mean_r2,"+
		"dec_move,dec_rest,dec_feed,dec_fight_display,dec_fight_escalate,"+
		"dec_fight_retreat,dec_court_display,dec_court_escalate,dec_court_accept,"+
		"dec_court_reject,dec_oviposit,dec_die,combats_started,courtships_started,"+
		"combat_wins,copulations,packets,fertilized,laid,hatched,"+
		"deaths_starvation,deaths_age,deaths_decision,deaths_egg,"+
		"occ_cells,dist_src,allele_mean,allele_dom")
	// Event counters, in the column order above (world.EventStats field order).
	st := reflect.ValueOf(w0(engine)).Elem()
	prev := make([]int64, st.NumField())
	w := engine.World
	nn := w.Config.NumNutrients
	numLoci := w.Config.NumLoci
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
		var events string
		for k := 0; k < st.NumField(); k++ {
			v := st.Field(k).Int()
			events += fmt.Sprintf(",%d", v-prev[k])
			prev[k] = v
		}
		// Spatial occupancy, mean distance to the nearest food source and
		// first continuous locus (mean allele value, dominant-allele share).
		occ := map[[2]int]struct{}{}
		var distSum, alleleSum, domCount float64
		for i := 0; i < a.Count; i++ {
			occ[[2]int{int(math.Round(a.PosX[i])), int(math.Round(a.PosY[i]))}] = struct{}{}
			best := math.MaxFloat64
			for r := 0; r < w.Resources.Count; r++ {
				if w.Resources.TypeID[r] == world.ResourceTypeOvipositionSite {
					continue
				}
				d := math.Hypot(a.PosX[i]-w.Resources.PosX[r], a.PosY[i]-w.Resources.PosY[r])
				if d < best {
					best = d
				}
			}
			if best < math.MaxFloat64 {
				distSum += best
			}
			if numLoci > 0 {
				base := i * numLoci * 2
				alleleSum += a.GenotypeCont[base] + a.GenotypeCont[base+1]
				domCount += float64(a.DominanceCont[base]) + float64(a.DominanceCont[base+1])
			}
		}
		var dist, allele, dom float64
		if a.Count > 0 {
			dist = distSum / float64(a.Count)
			if numLoci > 0 {
				allele = alleleSum / float64(2*a.Count)
				dom = domCount / float64(2*a.Count)
			}
		}
		fmt.Fprintf(f, "%d,%d,%d,%d,%d,%.4f,%.4f%s,%d,%.4f,%.4f,%.4f\n",
			tick, w.Eggs.Count, immature, males, females, mean(0), mean(1),
			events, len(occ), dist, allele, dom)
	}
	return engine.Finish("finished")
}

// w0 returns the engine's event counters (validation only).
func w0(e *kernel.Engine) *world.EventStats { return e.World.Agents.Stats }
