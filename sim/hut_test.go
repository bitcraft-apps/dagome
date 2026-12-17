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
		{"gród", Point{3, 2}, false},
		{"hut", Point{0, 1}, false},
		{"outside left", Point{-1, 0}, false},
		{"outside bottom", Point{0, 3}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &World{Map: m, Grod: Grod{Point{2, 1}}, Huts: []Hut{{Woodcutter, Point{0, 1}}}}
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
			if tt.ok && w.Huts[1] != (Hut{Woodcutter, tt.p}) {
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
........
F.......
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Grod: Grod{Point{6, 6}}}
	if err := w.PlaceHut(Point{2, 2}); err != nil {
		t.Fatal(err)
	}
	near, far := Point{5, 3}, Point{0, 7} // 4 and 7 tiles from the hut
	k := &w.Workers[0]
	if !k.HasTarget || k.Target != near {
		t.Fatalf("target = %v (%v), want %v", k.Target, k.HasTarget, near)
	}
	tick := func(n int) {
		for range n {
			w.Tick()
		}
	}

	tick(4*TicksPerTile + 2*ChopTicks) // walk there, chop twice
	if got := m.Wood[near.Y*m.W+near.X]; got != TreeWood-2 {
		t.Errorf("wood on %v = %d, want %d", near, got, TreeWood-2)
	}

	tick((TreeWood - 2) * ChopTicks) // chop the rest
	if got := m.Tiles[near.Y*m.W+near.X]; got != Grass {
		t.Errorf("tile %v is %d, want grass", near, got)
	}
	if k.Target != far || len(k.Path) == 0 {
		t.Fatalf("target = %v, path %v; want a path to %v", k.Target, k.Path, far)
	}
	tick(9 * TicksPerTile) // 9 tiles from near to far
	if k.Tile != far || !k.Chopping() {
		t.Errorf("woodcutter on %v, chopping = %v; want chopping on %v", k.Tile, k.Chopping(), far)
	}
}
