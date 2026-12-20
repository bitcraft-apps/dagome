package sim

import (
	"fmt"
	"testing"
)

func TestPalisadeStatus(t *testing.T) {
	for _, tt := range []struct {
		name, land string
		needed     int
	}{
		{"land", "....\n....\n....\n....\n", 12},
		{"water", "~...\n....\n....\n..~.\n", 10},
	} {
		t.Run(tt.name, func(t *testing.T) {
			m, err := Parse(tt.land)
			if err != nil {
				t.Fatal(err)
			}
			w := &World{Map: m, Stronghold: Stronghold{Tile: Point{1, 1}}}
			check := func(built int) {
				t.Helper()
				want := fmt.Sprintf("palisade %d/%d tiles, %d logs each", built, tt.needed, PalisadeCost)
				if got := w.PalisadeStatus(); got != want {
					t.Errorf("status is %q, want %q", got, want)
				}
			}
			check(0)
			for i, p := range w.palisadeRing() {
				w.raise(p)
				check(i + 1)
			}
			if len(w.Palisade) != tt.needed {
				t.Errorf("%d tiles raised, want %d", len(w.Palisade), tt.needed)
			}
		})
	}
}

func TestPalisade(t *testing.T) {
	t.Run("skips water", func(t *testing.T) {
		m, err := Parse(`
......
......
.~....
......
......
......
`)
		if err != nil {
			t.Fatal(err)
		}
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{2, 2}}}
		ring := palisadeRing(m, w.Stronghold)
		if len(ring) != 11 {
			t.Fatalf("ring has %d land tiles, want 11", len(ring))
		}
		w.Stronghold.Logs = len(ring)*PalisadeCost + HouseCost
		w.Stronghold.Grain = StartingGrain
		addDuty(w, Point{5, 6})
		for range 2000 {
			w.Tick()
		}
		if len(w.Palisade) != len(ring) || w.Stronghold.Logs != HouseCost {
			t.Fatalf("water ring: %d tiles and %d logs, want %d tiles and %d logs",
				len(w.Palisade), w.Stronghold.Logs, len(ring), HouseCost)
		}
		for _, p := range w.Palisade {
			if p == (Point{1, 2}) {
				t.Error("water tile 1,2 was walled")
			}
		}
	})

	t.Run("clears forest", func(t *testing.T) {
		m, err := Parse(`
F....
.....
.....
.....
`)
		if err != nil {
			t.Fatal(err)
		}
		const logs = PalisadeCost + HouseCost
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{1, 1}, Logs: logs}}
		addDuty(w, w.Stronghold.Tile)
		// One tick to take the logs, then two tiles to walk.
		for range 1 + 2*TicksPerTile + PalisadeTicks - 1 {
			w.Tick()
		}
		if m.Tiles[0] != Forest || m.Wood[0] != TreeWood {
			t.Fatalf("before the segment: terrain %d with %d wood, want forest with %d", m.Tiles[0], m.Wood[0], TreeWood)
		}
		w.Tick()
		if len(w.Palisade) != 1 || w.Palisade[0] != (Point{0, 0}) {
			t.Fatalf("palisade %v, want the forest tile 0,0", w.Palisade)
		}
		if m.Tiles[0] != Grass || m.Wood[0] != 0 {
			t.Errorf("under the segment: terrain %d with %d wood, want grass with none", m.Tiles[0], m.Wood[0])
		}
		// The trees are lost: the stock only pays for the segment.
		if got := w.Stronghold.Logs; got != logs-PalisadeCost {
			t.Errorf("%d logs, want %d", got, logs-PalisadeCost)
		}
	})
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
	// Enough grain to keep both households fed through the 100000-tick run.
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{5, 5}, Logs: StartingLogs, Grain: 1000}}
	addDuty(w, Point{0, 5})
	if err := w.PlaceHouse(Point{5, 3}); err != nil {
		t.Fatal(err)
	}
	ring := len(w.palisadeRing())
	for tick := 0; tick < 100000 && len(w.Palisade) < ring; tick++ {
		w.Tick()
		if w.Stronghold.Logs < HouseCost {
			t.Fatalf("tick %d: %d logs, want at least %d", tick+1, w.Stronghold.Logs, HouseCost)
		}
	}
	if len(w.Palisade) != ring {
		t.Fatalf("after 100000 ticks: %d palisade tiles and %d logs, want the full ring of %d", len(w.Palisade), w.Stronghold.Logs, ring)
	}
}
