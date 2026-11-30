package kernel

import (
	"testing"
)

// Initial agents get the dominant value of every locus in both alleles (legacy
// InsertaAgente), so CL*/DL* are not 0 and an initial-reserve formula that
// reads a locus sees it.
func TestFounderGenotypeIsDominantValue(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	// setupTestDB defines loci Size (sort 1) and Speed (sort 2).
	if _, err := db.Conn.Exec("UPDATE loci SET dominant_value = 7.6 WHERE name = 'Size'"); err != nil {
		t.Fatal(err)
	}
	if _, err := db.Conn.Exec("UPDATE loci SET dominant_value = 3 WHERE name = 'Speed'"); err != nil {
		t.Fatal(err)
	}
	setInitialFormulas(t, db, "CL_Size * 10", "DL_Speed + 1")
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatalf("Build: %v", err)
	}
	a := e.World.Agents
	n := e.World.Config.NumLoci
	if a.Count == 0 || n != 2 {
		t.Fatalf("agents=%d loci=%d", a.Count, n)
	}
	wantCont := []float64{7.6, 3}
	wantDisc := []int32{8, 3}
	for i := 0; i < a.Count; i++ {
		for l := 0; l < n; l++ {
			for al := 0; al < 2; al++ {
				k := i*n*2 + l*2 + al
				if a.GenotypeCont[k] != wantCont[l] || a.GenotypeDisc[k] != wantDisc[l] {
					t.Errorf("agent %d locus %d allele %d = %v/%v, want %v/%v",
						i, l, al, a.GenotypeCont[k], a.GenotypeDisc[k], wantCont[l], wantDisc[l])
				}
				if a.DominanceCont[k] != 1 || a.DominanceDisc[k] != 1 {
					t.Errorf("agent %d locus %d allele %d not marked dominant", i, l, al)
				}
			}
		}
		// Expressed value seen by formulas: reserve formulas read it.
		if got := reservesOf(t, e, i, 0); got != 76 {
			t.Errorf("agent %d water = %d, want CL_Size*10 = 76", i, got)
		}
		if got := reservesOf(t, e, i, 1); got != 4 {
			t.Errorf("agent %d sugar = %d, want DL_Speed+1 = 4", i, got)
		}
	}
}
