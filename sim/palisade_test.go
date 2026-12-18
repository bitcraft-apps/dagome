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
		// Each 60-tick step spends 2 logs on the palisade, and every 120 ticks
		// 1 more is burnt as firewood. The last tile is raised with just enough
		// logs, and then none is left to burn.
		const ringTiles = 12
		const burns = ringTiles * PalisadeTicks / FirewoodTicks
		const logs = ringTiles*PalisadeCost + burns + HouseCost
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{3, 3}, Logs: logs}}
		ring := palisadeRing(m, w.Stronghold)
		if len(ring) != ringTiles {
			t.Fatalf("ring has %d tiles, want %d", len(ring), ringTiles)
		}
		for i, want := range ring {
			for range PalisadeTicks - 1 {
				w.Tick()
			}
			done := i * PalisadeTicks
			if len(w.Palisade) != i || w.Stronghold.Logs != logs-i*PalisadeCost-done/FirewoodTicks {
				t.Fatalf("before tile %d: %d tiles and %d logs, want %d tiles and %d logs",
					i, len(w.Palisade), w.Stronghold.Logs, i, logs-i*PalisadeCost-done/FirewoodTicks)
			}
			w.Tick()
			done += PalisadeTicks
			left := logs - (i+1)*PalisadeCost - done/FirewoodTicks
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
		w.Stronghold.Logs = len(ring)*PalisadeCost + len(ring)*PalisadeTicks/FirewoodTicks + HouseCost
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
		// Only firewood is burnt, down to the price of a house.
		if len(w.Palisade) != 0 || w.Stronghold.Logs != HouseCost {
			t.Errorf("%d tiles and %d logs, want no tiles and %d logs",
				len(w.Palisade), w.Stronghold.Logs, HouseCost)
		}
	})
}
