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
