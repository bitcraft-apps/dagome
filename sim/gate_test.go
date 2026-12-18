package sim

import (
	"slices"
	"testing"
)

// closingWorld returns a world on the land map s with a stronghold at p. Its
// logs pay for the palisade ring, the firewood burnt meanwhile and one house, and
// leave the HouseCost logs that the palisade keeps. The next tick raises the last
// tile of the ring.
func closingWorld(t *testing.T, s string, p Point) *World {
	t.Helper()
	m, err := Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: p, Logs: 12*PalisadeCost + 12*PalisadeTicks/FirewoodTicks + 2*HouseCost, Grain: StartingGrain}}
	for range 12*PalisadeTicks - 1 {
		w.Tick()
	}
	return w
}

// onWall reports whether p is a ring tile of w other than the south gate.
func onWall(w *World, p Point) bool {
	s := w.Stronghold.Tile
	gate := p == Point{s.X, s.Y + 2} || p == Point{s.X + 1, s.Y + 2}
	return !gate && slices.Contains(w.Palisade, p)
}

func TestGate(t *testing.T) {
	t.Run("woodcutter hauls through the gate", func(t *testing.T) {
		// The house is north of the stronghold, the gate south of it.
		w := closingWorld(t, `
.....F...
.........
.........
.........
.........
.........
.........
.........
.........
`, Point{4, 4})
		if p, _ := w.path(Point{4, 0}, w.Stronghold.Tile); len(p) != 4 {
			t.Errorf("path %v before the ring is complete, want 4 tiles straight south", p)
		}
		if err := w.PlaceHouse(Point{3, 0}); err != nil {
			t.Fatal(err)
		}
		// He is about to carry a log across the wall when it closes.
		k := &w.Workers[0]
		*k = Worker{Tile: Point{4, 2}, Path: []Point{{4, 3}, {4, 4}}, Carrying: Log}
		// The ring surrounds the stronghold, so a log that gets there without
		// a step on the wall came through the gate.
		deliveries := 0
		for i := range 1000 {
			carrying := k.Carrying == Log
			w.Tick()
			if carrying && k.Carrying == Nothing {
				deliveries++
				if k.Tile != w.Stronghold.Tile {
					t.Fatalf("log put down at %v, want the stronghold", k.Tile)
				}
			}
			if onWall(w, k.Tile) {
				t.Fatalf("woodcutter on wall tile %v", k.Tile)
			}
			if i == 100 && deliveries != 1 {
				t.Errorf("%d logs delivered after closing, want the 1 he carried", deliveries)
			}
		}
		if deliveries < 3 {
			t.Errorf("%d logs delivered, want at least 3", deliveries)
		}
	})

	t.Run("woodcutter leaves a tree cleared for the wall", func(t *testing.T) {
		w := closingWorld(t, `
......F
.......
.......
.......
.......
.....F.
.......
`, Point{3, 3}) // the forest at 5,5 is the last ring tile
		if err := w.PlaceHouse(Point{6, 5}); err != nil {
			t.Fatal(err)
		}
		k := &w.Workers[0]
		if k.Target != (Point{5, 5}) {
			t.Fatalf("target %v before the ring is complete, want the nearest tree at 5,5", k.Target)
		}
		w.Tick()
		if !k.HasTarget || k.Target != (Point{6, 0}) {
			t.Errorf("target %v (%v), want the farther tree at 6,0", k.Target, k.HasTarget)
		}
	})

	t.Run("generated map", func(t *testing.T) {
		w := NewWorld(seed)
		w.AddStressWalkers()
		w.Stronghold.Logs = 12*PalisadeCost + 12*PalisadeTicks/FirewoodTicks + HouseCost
		for range 12 * PalisadeTicks {
			w.Tick()
		}
		if len(w.wall) != 10 {
			t.Fatalf("%d wall tiles, want 10", len(w.wall))
		}
		for range 1000 {
			before := slices.Clone(w.Walkers)
			w.Tick()
			for i, wk := range w.Walkers {
				if wk.Tile != before[i].Tile && onWall(w, wk.Tile) {
					t.Fatalf("walker %d stepped on wall tile %v", i, wk.Tile)
				}
			}
		}
		// The wall cuts no land off. All land was connected before, so a
		// cut-off part would touch the wall.
		for _, p := range w.wall {
			for n := range w.Map.Neighbours(p) {
				if _, ok := w.path(w.Stronghold.Tile, n); !ok && !w.walled(n) {
					t.Fatalf("no way from the stronghold to %v", n)
				}
			}
		}
	})
}
