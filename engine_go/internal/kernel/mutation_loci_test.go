package kernel

import "testing"

// Item 40: the mutation rates and ranges of the loci table reach GeneticsCfg,
// each locus in the table (continuous or discrete) that matches its kind.
func TestGeneticsCfgLoadsLociMutation(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	// setupTestDB defines loci Size (sort 1) and Speed (sort 2).
	if _, err := db.Conn.Exec(`UPDATE loci SET is_continuous = 1, mutation_rate_dom = 0.1,
		mutation_rate_rec = 0.2, mutation_range_dom = 0.3, mutation_range_rec = 0.4 WHERE name = 'Size'`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Conn.Exec(`UPDATE loci SET is_continuous = 0, mutation_rate_dom = 0.5,
		mutation_rate_rec = 0.6, mutation_range_dom = 2, mutation_range_rec = 3 WHERE name = 'Speed'`); err != nil {
		t.Fatal(err)
	}
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	g := e.GeneticsCfg
	if g.NumLoci != 2 || len(g.LociCont) != 2 || len(g.LociDisc) != 2 {
		t.Fatalf("cfg sizes: %+v", g)
	}
	c := g.LociCont[0]
	if c.MutationRateDom != 0.1 || c.MutationRateRec != 0.2 || c.MutationRangeDom != 0.3 || c.MutationRangeRec != 0.4 {
		t.Errorf("continuous locus cfg = %+v", c)
	}
	d := g.LociDisc[1]
	if d.MutationRateDom != 0.5 || d.MutationRateRec != 0.6 || d.MutationRangeDom != 2 || d.MutationRangeRec != 3 {
		t.Errorf("discrete locus cfg = %+v", d)
	}
	if g.LociDisc[0].MutationRateDom != 0 || g.LociDisc[0].MutationRateRec != 0 ||
		g.LociCont[1].MutationRateDom != 0 || g.LociCont[1].MutationRateRec != 0 {
		t.Errorf("the other table must stay without mutation: %+v %+v", g.LociDisc[0], g.LociCont[1])
	}
}
