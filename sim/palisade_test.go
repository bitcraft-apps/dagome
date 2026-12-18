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
		// Each 60-tick step spends 2 logs on the palisade and 1 on firewood. The
		// last tile is raised with just enough logs, before that log is burnt.
		const logs = 11*(PalisadeCost+1) + PalisadeCost + HouseCost
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{3, 3}, Logs: logs}}
		ring := palisadeRing(m, w.Stronghold)
		if len(ring) != 12 {
			t.Fatalf("ring has %d tiles, want 12", len(ring))
		}
		for i, want := range ring {
			for range PalisadeTicks - 1 {
				w.Tick()
			}
			if len(w.Palisade) != i || w.Stronghold.Logs != logs-i*(PalisadeCost+1) {
				t.Fatalf("before tile %d: %d tiles and %d logs, want %d tiles and %d logs",
					i, len(w.Palisade), w.Stronghold.Logs, i, logs-i*(PalisadeCost+1))
			}
			w.Tick()
			if len(w.Palisade) != i+1 || w.Palisade[i] != want || w.Stronghold.Logs != logs-(i+1)*(PalisadeCost+1) {
				t.Fatalf("after tile %d: %v and %d logs, want tile %v and %d logs",
					i, w.Palisade, w.Stronghold.Logs, want, logs-(i+1)*(PalisadeCost+1))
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
		w.Stronghold.Logs = len(ring)*(PalisadeCost+1) + HouseCost // palisade plus firewood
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
		// Only firewood is burnt, 1 log in each 60-tick step.
		if len(w.Palisade) != 0 || w.Stronghold.Logs != logs-5 {
			t.Errorf("%d tiles and %d logs, want no tiles and %d logs",
				len(w.Palisade), w.Stronghold.Logs, logs-5)
		}
	})
}
