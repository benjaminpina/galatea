package kernel

import (
	"testing"

	"galatea/engine/internal/adapters/storage"
	"galatea/engine/internal/kernel/world"
)

// Agents loaded from the database must map to a perceiver index inside their
// sex's range, and the explicit prototype mapping must be consistent with
// buildProtoPerceiverMap (the table the attractiveness/interaction rows use).
func TestLoadedAgentsPerceiverIndexInRange(t *testing.T) {
	db, err := storage.Open(t.TempDir() + "/galatea.db")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	populateReferenceProject(t, db)
	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	cfg := e.World.Config
	a := e.World.Agents
	if a.Count == 0 {
		t.Fatal("no agents loaded")
	}
	protoMap, err := buildProtoPerceiverMap(db, cfg) // DB id -> perceiver index
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < a.Count; i++ {
		female := a.Sex[i] == world.SexFemale
		got := cfg.PerceiverIndexOfProto(female, a.PrototypeID[i])
		lo, hi := cfg.NumStages, cfg.NumStages+cfg.NumPrototypesM
		if female {
			lo, hi = hi, cfg.NumPrototypes
		}
		if got < lo || got >= hi {
			t.Fatalf("agent %d (female=%v, PrototypeID=%d): perceiver %d outside [%d,%d)",
				i, female, a.PrototypeID[i], got, lo, hi)
		}
		if want := protoMap[int64(a.PrototypeID[i])+1]; got != want {
			t.Fatalf("agent %d: perceiver %d != buildProtoPerceiverMap %d", i, got, want)
		}
	}
}
