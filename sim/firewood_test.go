package sim

import "testing"

func TestFirewood(t *testing.T) {
	w := &World{Stronghold: Stronghold{Logs: HouseCost + 2}}
	for tick := 1; tick <= 2*FirewoodTicks; tick++ {
		w.Tick()
		if want := HouseCost + 2 - tick/FirewoodTicks; w.Stronghold.Logs != want {
			t.Fatalf("after %d ticks: %d logs, want %d", tick, w.Stronghold.Logs, want)
		}
	}
	for range 2 * FirewoodTicks {
		w.Tick()
	}
	if w.Stronghold.Logs != HouseCost {
		t.Errorf("after the hearth went out: %d logs, want %d", w.Stronghold.Logs, HouseCost)
	}
}

func TestOneWoodcutterPalisade(t *testing.T) {
	m, err := Parse(`
FFFFFFFFFFFF
FFFFFFFFFFFF
FFFFFFFFFFFF
FFFFF.FFFFFF
............
............
............
............
............
............
............
............
`)
	if err != nil {
		t.Fatal(err)
	}
	// Enough grain to keep the woodcutter fed through the 100000-tick run.
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{5, 5}, Logs: StartingLogs, Grain: 1000}}
	if err := w.PlaceHouse(Point{5, 3}); err != nil {
		t.Fatal(err)
	}
	ring := len(w.palisadeRing())
	burnt := false
	for tick := 0; tick < 100000 && len(w.Palisade) < ring; tick++ {
		logs, tiles := w.Stronghold.Logs, len(w.Palisade)
		w.Tick()
		built := len(w.Palisade) - tiles
		if logs-w.Stronghold.Logs-built*PalisadeCost == 1 {
			burnt = true
		}
		if w.Stronghold.Logs < HouseCost {
			t.Fatalf("tick %d: %d logs, want at least %d", tick+1, w.Stronghold.Logs, HouseCost)
		}
	}
	if len(w.Palisade) != ring {
		t.Fatalf("after 100000 ticks: %d palisade tiles and %d logs, want the full ring of %d", len(w.Palisade), w.Stronghold.Logs, ring)
	}
	if !burnt {
		t.Error("the hearth never burnt a log while the palisade was raised")
	}
}

func TestFirstHouseAffordable(t *testing.T) {
	w := NewWorld(1) // the game map
	for range 2000 {
		w.Tick()
	}
	for y := range w.Map.H {
		for x := range w.Map.W {
			if w.PlaceHouse(Point{x, y}) == nil {
				return
			}
		}
	}
	t.Errorf("no house can be placed with %d logs", w.Stronghold.Logs)
}
