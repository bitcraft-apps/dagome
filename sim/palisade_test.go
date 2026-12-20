package sim

import "testing"

func TestPalisade(t *testing.T) {
	t.Run("full land ring, tile by tile", func(t *testing.T) {
		m, err := Parse(`
........
........
........
........
........
........
........
........
`)
		if err != nil {
			t.Fatal(err)
		}
		// Each 60-tick step spends 2 logs on the palisade. The last tile is
		// raised with just enough logs.
		const ringTiles = 12
		const logs = ringTiles*PalisadeCost + HouseCost
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{3, 3}, Logs: logs}}
		ring := palisadeRing(m, w.Stronghold)
		if len(ring) != ringTiles {
			t.Fatalf("ring has %d tiles, want %d", len(ring), ringTiles)
		}
		for i, want := range ring {
			for range PalisadeTicks - 1 {
				w.Tick()
			}
			if len(w.Palisade) != i || w.Stronghold.Logs != logs-i*PalisadeCost {
				t.Fatalf("before tile %d: %d tiles and %d logs, want %d tiles and %d logs",
					i, len(w.Palisade), w.Stronghold.Logs, i, logs-i*PalisadeCost)
			}
			w.Tick()
			left := logs - (i+1)*PalisadeCost
			if len(w.Palisade) != i+1 || w.Palisade[i] != want || w.Stronghold.Logs != left {
				t.Fatalf("after tile %d: %v and %d logs, want tile %v and %d logs",
					i, w.Palisade, w.Stronghold.Logs, want, left)
			}
		}
		w.Stronghold.Logs = logs // enough to get past the stock check
		if n := testing.AllocsPerRun(10, w.buildPalisade); n != 0 {
			t.Errorf("buildPalisade allocates %v times per call, want 0: the ring is computed once", n)
		}
	})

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
		for range len(ring) * PalisadeTicks {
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
		for range PalisadeTicks - 1 {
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

	t.Run("waits without enough logs", func(t *testing.T) {
		m, err := Parse(`
....
....
....
....
`)
		if err != nil {
			t.Fatal(err)
		}
		const logs = PalisadeCost + HouseCost - 1
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{1, 1}, Logs: logs}}
		for range 5 * PalisadeTicks {
			w.Tick()
		}
		if len(w.Palisade) != 0 || w.Stronghold.Logs != logs {
			t.Errorf("%d tiles and %d logs, want no tiles and %d logs",
				len(w.Palisade), w.Stronghold.Logs, logs)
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
	// Enough grain to keep the woodcutter fed through the 100000-tick run.
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{5, 5}, Logs: StartingLogs, Grain: 1000}}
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
