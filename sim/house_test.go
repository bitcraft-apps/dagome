package sim

import "testing"

func TestPlaceHouse(t *testing.T) {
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
		{"palisade ring", Point{1, 1}, false},
		{"house", Point{0, 1}, false},
		{"outside left", Point{-1, 0}, false},
		{"outside bottom", Point{0, 3}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &World{Map: m, Stronghold: Stronghold{Tile: Point{2, 1}, Logs: StartingLogs}, Houses: []House{{Kind: Woodcutter, Tile: Point{0, 1}}}}
			err := w.PlaceHouse(tt.p)
			want := 1
			if tt.ok {
				want = 2
			}
			if (err == nil) != tt.ok {
				t.Errorf("PlaceHouse(%v) error = %v, want ok = %v", tt.p, err, tt.ok)
			}
			if len(w.Houses) != want {
				t.Fatalf("%d houses, want %d", len(w.Houses), want)
			}
			if tt.ok && w.Houses[1] != (House{Kind: Woodcutter, Tile: tt.p}) {
				t.Errorf("new house is %v, want a woodcutter at %v", w.Houses[1], tt.p)
			}
		})
	}
}

func TestHouseCost(t *testing.T) {
	m, err := Parse(`
....
....
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{2, 0}, Logs: StartingLogs}}
	if err := w.PlaceHouse(Point{0, 0}); err != nil {
		t.Fatal(err)
	}
	if w.Stronghold.Logs != StartingLogs-HouseCost {
		t.Errorf("stronghold has %d logs, want %d", w.Stronghold.Logs, StartingLogs-HouseCost)
	}
	w.Stronghold.Logs = HouseCost - 1
	if err := w.PlaceHouse(Point{0, 1}); err == nil {
		t.Error("placing a house with too few logs succeeded, want refusal")
	}
	if len(w.Houses) != 1 || w.Stronghold.Logs != HouseCost-1 {
		t.Errorf("%d houses and %d logs after refusal, want 1 house and %d logs", len(w.Houses), w.Stronghold.Logs, HouseCost-1)
	}
}

// Without a house no logs come in, so the palisade must leave enough for one.
func TestPalisadeLeavesLogsForAHouse(t *testing.T) {
	w := NewWorld(seed)
	for range 12 * PalisadeTicks {
		w.Tick()
	}
	if len(w.Palisade) == 0 {
		t.Error("no palisade tile was raised from the starting logs")
	}
	if err := w.PlaceHouse(Point{33, 28}); err != nil {
		t.Errorf("the first house was refused: %v", err)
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
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{6, 6}, Logs: HouseCost}}
	w.Palisade = palisadeRing(m, w.Stronghold) // keep the palisade from spending the logs
	if err := w.PlaceHouse(Point{2, 2}); err != nil {
		t.Fatal(err)
	}
	near, far := Point{5, 3}, Point{0, 6} // 4 and 6 tiles from the house
	k := &w.Workers[0]
	if !k.HasTarget || k.Target != near {
		t.Fatalf("target = %v (%v), want %v", k.Target, k.HasTarget, near)
	}
	tick := func(n int) {
		for range n {
			w.Tick()
		}
	}

	const trip = 4*TicksPerTile + ChopTicks + 4*TicksPerTile // walk there, chop once, walk to the stronghold
	tick(trip)
	if got := m.Wood[near.Y*m.W+near.X]; got != TreeWood-1 {
		t.Errorf("wood on %v = %d, want %d", near, got, TreeWood-1)
	}
	if w.Stronghold.Logs != 1 || k.Carrying || k.Tile != w.Stronghold.Tile {
		t.Errorf("stronghold has %d logs, woodcutter on %v carrying = %v; want 1 log, him at the stronghold empty-handed", w.Stronghold.Logs, k.Tile, k.Carrying)
	}

	tick((TreeWood - 1) * trip) // bring in the rest of the tile
	if w.Stronghold.Logs != TreeWood {
		t.Errorf("stronghold has %d logs, want %d", w.Stronghold.Logs, TreeWood)
	}
	if got := m.Tiles[near.Y*m.W+near.X]; got != Grass {
		t.Errorf("tile %v is %d, want grass", near, got)
	}
	if !k.HasTarget || k.Target != far || len(k.Path) == 0 {
		t.Fatalf("target = %v (%v), path %v; want a path to %v", k.Target, k.HasTarget, k.Path, far)
	}
}

func TestHaulLogs(t *testing.T) {
	m, err := Parse(`
.....
.....
F....
.....
.....
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 0}, Logs: StartingLogs}}
	w.Palisade = palisadeRing(m, w.Stronghold) // keep the palisade from spending the logs
	if err := w.PlaceHouse(Point{0, 4}); err != nil {
		t.Fatal(err)
	}
	k := &w.Workers[0]
	const trip = 2*TicksPerTile + ChopTicks + 2*TicksPerTile // walk there, chop once, walk to the stronghold
	for range trip {
		w.Tick()
	}
	if w.Stronghold.Logs != StartingLogs-HouseCost+1 {
		t.Errorf("stronghold has %d logs, want %d", w.Stronghold.Logs, StartingLogs-HouseCost+1)
	}
	if k.Carrying || k.Tile != w.Stronghold.Tile {
		t.Errorf("woodcutter on %v carrying = %v; want him at the stronghold empty-handed", k.Tile, k.Carrying)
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
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 4}, Logs: HouseCost}}
	house, far, near := Point{1, 1}, Point{5, 5}, Point{3, 3} // the forest is 8 tiles away
	if err := w.PlaceHouse(house); err != nil {
		t.Fatal(err)
	}
	k, h := &w.Workers[0], &w.Houses[0]
	for range 100 {
		w.Tick()
	}
	if k.HasTarget || k.Tile != house || h.Stall != "no trees" {
		t.Errorf("target %v (%v), woodcutter on %v, stall %q; want no target, him at the house, stall %q",
			k.Target, k.HasTarget, k.Tile, h.Stall, "no trees")
	}
	if got := m.Wood[far.Y*m.W+far.X]; got != TreeWood {
		t.Errorf("wood on %v = %d, want %d", far, got, TreeWood)
	}

	// Forest in range has wood again: 4 tiles from the house.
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
