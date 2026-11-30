package kernel

import (
	"fmt"
	"testing"

	"galatea/engine/internal/kernel/world"
)

// Courtship must be able to start inside Engine.Tick (item 31). Decide and
// EstablishInteraction have to run fused per agent: findContiguousAgent only
// accepts a target that is still undecided, so with a separate decision pass
// before the interaction pass no target is ever available and no courtship or
// copulation can happen. With one adult male and one adult female next to each
// other and a positive courtship display weight, Tick must produce courtships
// and copulations.
func TestTickStartsCourtshipAndCopulation(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	fb := 2 + 2 // Feed behaviors: 2 nutrients in the fixture, so Court_Display is fb+3.
	courtDisplay := fb + world.BehOffCourtDisplay
	for _, pair := range [][2]int64{{protoFemaleID, protoMaleID}, {protoMaleID, protoFemaleID}} {
		obs, per := pair[0], pair[1]
		insertAgentAttr(t, db, obs, per, "10", "6")
		if _, err := db.Conn.Exec(
			`INSERT INTO interaction_agents
			 (observed_prototype_id, perceiver_prototype_id, behavior_index, formula)
			 VALUES (?, ?, ?, '10')`, obs, per, courtDisplay); err != nil {
			t.Fatal(err)
		}
	}
	// Strategy: always accept, never display/escalate/reject, so a courtship
	// that starts resolves into a copulation in a few ticks.
	for _, proto := range []int64{protoMaleID, protoFemaleID} {
		for opp := 1; opp <= 3; opp++ {
			for action, f := range map[int]string{1: "0", 2: "0", 3: "10", 4: "0"} {
				if _, err := db.Conn.Exec(
					`INSERT OR REPLACE INTO prototype_courtship
					 (prototype_id, action, opponent_action, formula) VALUES (?, ?, ?, ?)`,
					proto, action, opp, f); err != nil {
					t.Fatal(err)
				}
			}
		}
	}

	e, err := Build(db, DefaultEngineConfig(1))
	if err != nil {
		t.Fatal(err)
	}
	w := e.World
	for w.Agents.Count > 2 {
		w.RemoveAgent(w.Agents.Count - 1)
	}
	w.Resources.Count = 0
	a := w.Agents
	if a.Sex[0] == a.Sex[1] || a.StageID[0] != -1 || a.StageID[1] != -1 {
		t.Fatalf("fixture must have one adult of each sex, got sex %d/%d stage %d/%d",
			a.Sex[0], a.Sex[1], a.StageID[0], a.StageID[1])
	}

	courtships, copulations := 0, 0
	for tick := 0; tick < 300 && copulations < 3; tick++ {
		if a.Count != 2 {
			t.Fatalf("tick %d: %d agents left, want 2", tick, a.Count)
		}
		// Keep the pair adjacent, well fed and facing each other.
		if a.Situation[0] != world.SituationCourtship {
			a.PosX[0], a.PosY[0] = 10, 10
			a.PosX[1], a.PosY[1] = 11, 10
			a.Direction[0], a.Direction[1] = 2, 6
			e.AgentGrid.Rebuild(a.Count, a.PosX, a.PosY)
		}
		for i := 0; i < 2; i++ {
			for n := 0; n < w.Config.NumNutrients; n++ {
				a.Reserves[i*w.Config.NumNutrients+n] = 1000
			}
		}
		before := [2]int32{a.LastCopulation[0], a.LastCopulation[1]}
		e.Tick()
		if a.Count != 2 {
			t.Fatalf("tick %d: an agent died", tick)
		}
		if a.Situation[0] == world.SituationCourtship && a.Situation[1] == world.SituationCourtship {
			courtships++
		}
		if a.LastCopulation[0] == 0 && before[0] != 0 {
			copulations++
		}
	}
	if courtships == 0 {
		t.Error(fmt.Sprintf("no courtship started through Tick (copulations=%d)", copulations))
	}
	if copulations == 0 {
		t.Error("no copulation happened through Tick")
	}
}
