package sim

import "testing"

func TestPlaceHut(t *testing.T) {
	m, err := Parse(`
.F~.
....
....
`)
	if err != nil {
		t.Fatal(err)
	}
	tests := []struct {
		name string
		p    Point
		ok   bool
	}{
		{"grass", Point{0, 0}, true},
		{"forest", Point{1, 0}, false},
		{"water", Point{2, 0}, false},
		{"stronghold", Point{3, 2}, false},
		{"hut", Point{0, 1}, false},
		{"outside left", Point{-1, 0}, false},
		{"outside bottom", Point{0, 3}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &World{Map: m, Stronghold: Stronghold{Point{2, 1}}, Huts: []Hut{{Kind: Woodcutter, Tile: Point{0, 1}}}}
			err := w.PlaceHut(tt.p)
			want := 1
			if tt.ok {
				want = 2
			}
			if (err == nil) != tt.ok {
				t.Errorf("PlaceHut(%v) error = %v, want ok = %v", tt.p, err, tt.ok)
			}
			if len(w.Huts) != want {
				t.Fatalf("%d huts, want %d", len(w.Huts), want)
			}
			if tt.ok && w.Huts[1] != (Hut{Kind: Woodcutter, Tile: tt.p}) {
				t.Errorf("new hut is %v, want a woodcutter at %v", w.Huts[1], tt.p)
			}
		})
	}
}

func TestWoodcutter(t *testing.T) {
	m, err := Parse(`
........
........
........
.....F..
........
........
F.......
........
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Point{6, 6}}}
	if err := w.PlaceHut(Point{2, 2}); err != nil {
		t.Fatal(err)
	}
	near, far := Point{5, 3}, Point{0, 6} // 4 and 6 tiles from the hut
	k := &w.Workers[0]
	if !k.HasTarget || k.Target != near {
		t.Fatalf("target = %v (%v), want %v", k.Target, k.HasTarget, near)
	}
	tick := func(n int) {
		for range n {
			w.Tick()
		}
	}

	const trip = 4*TicksPerTile + ChopTicks + 4*TicksPerTile // walk there, chop once, walk back
	h := &w.Huts[0]
	tick(trip)
	if got := m.Wood[near.Y*m.W+near.X]; got != TreeWood-1 {
		t.Errorf("wood on %v = %d, want %d", near, got, TreeWood-1)
	}
	if h.Logs != 1 || k.Carrying || k.Tile != h.Tile {
		t.Errorf("hut has %d logs, woodcutter on %v carrying = %v; want 1 log, him home empty-handed", h.Logs, k.Tile, k.Carrying)
	}

	tick((TreeWood - 1) * trip) // bring home the rest of the tile
	if h.Logs != TreeWood {
		t.Errorf("hut has %d logs, want %d", h.Logs, TreeWood)
	}
	if got := m.Tiles[near.Y*m.W+near.X]; got != Grass {
		t.Errorf("tile %v is %d, want grass", near, got)
	}
	if !k.HasTarget || k.Target != far || len(k.Path) == 0 {
		t.Fatalf("target = %v (%v), path %v; want a path to %v", k.Target, k.HasTarget, k.Path, far)
	}
}

func TestWoodcutterRange(t *testing.T) {
	m, err := Parse(`
......
......
......
......
......
.....F
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Point{0, 4}}}
	hut, far, near := Point{1, 1}, Point{5, 5}, Point{3, 3} // the forest is 8 tiles away
	if err := w.PlaceHut(hut); err != nil {
		t.Fatal(err)
	}
	k, h := &w.Workers[0], &w.Huts[0]
	for range 100 {
		w.Tick()
	}
	if k.HasTarget || k.Tile != hut || h.Stall != "no trees" {
		t.Errorf("target %v (%v), woodcutter on %v, stall %q; want no target, him at the hut, stall %q",
			k.Target, k.HasTarget, k.Tile, h.Stall, "no trees")
	}
	if got := m.Wood[far.Y*m.W+far.X]; got != TreeWood {
		t.Errorf("wood on %v = %d, want %d", far, got, TreeWood)
	}

	// Forest in range has wood again: 4 tiles from the hut.
	i := near.Y*m.W + near.X
	m.Tiles[i], m.Wood[i] = Forest, TreeWood
	w.Tick()
	if h.Stall != "" || !k.HasTarget || k.Target != near {
		t.Fatalf("stall %q, target %v (%v); want no stall, target %v", h.Stall, k.Target, k.HasTarget, near)
	}
	for range 4*TicksPerTile + ChopTicks {
		w.Tick()
	}
	if got := m.Wood[i]; got != TreeWood-1 {
		t.Errorf("wood on %v = %d, want %d", near, got, TreeWood-1)
	}
}
