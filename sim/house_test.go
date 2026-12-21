package sim

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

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
			if tt.ok && w.Houses[1] != (House{Kind: NoJob, Tile: tt.p, Stall: "no job", unfed: true}) {
				t.Errorf("new house is %v, want a house with no job at %v", w.Houses[1], tt.p)
			}
		})
	}
}

func TestHouseCost(t *testing.T) {
	m, err := Parse(`
.F..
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
	} else if want := fmt.Sprintf("house costs %d logs", HouseCost); !strings.Contains(err.Error(), want) {
		t.Errorf("refusal error = %q, want it to contain %q", err, want)
	}
	if len(w.Houses) != 1 || w.Stronghold.Logs != HouseCost-1 {
		t.Errorf("%d houses and %d logs after refusal, want 1 house and %d logs", len(w.Houses), w.Stronghold.Logs, HouseCost-1)
	}
}

func TestPlaceHouseNeedsTrees(t *testing.T) {
	m, err := Parse(`
F.........
..........
..........
..........
`)
	if err != nil {
		t.Fatal(err)
	}
	const logs = 2*HouseCost - 1          // too few to pay for a house on open land and one more
	far, near := Point{9, 0}, Point{6, 0} // 9 and 6 tiles from the forest
	want := fmt.Sprintf("a house needs %d wood in range", HouseCost)

	t.Run("no wood in range", func(t *testing.T) {
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{3, 2}, Logs: logs}}
		err := w.PlaceHouse(far)
		if err == nil {
			t.Fatalf("placing a house with no trees in range succeeded, want refusal")
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal error = %q, want it to contain %q", err, want)
		}
		if len(w.Houses) != 0 || w.Stronghold.Logs != logs {
			t.Errorf("%d houses and %d logs after refusal, want 0 houses and %d logs", len(w.Houses), w.Stronghold.Logs, logs)
		}
	})

	t.Run("partly used trees", func(t *testing.T) {
		wm := m
		wm.Wood = slices.Clone(m.Wood)
		for wood := 1; wood < HouseCost; wood++ {
			wm.Wood[0] = wood
			w := &World{Map: wm, Stronghold: Stronghold{Tile: Point{3, 2}, Logs: logs}}
			err := w.PlaceHouse(near)
			if err == nil {
				t.Errorf("placing a house with %d wood in range succeeded, want refusal", wood)
				continue
			}
			if !strings.Contains(err.Error(), want) {
				t.Errorf("%d wood: refusal error = %q, want it to contain %q", wood, err, want)
			}
			if len(w.Houses) != 0 || w.Stronghold.Logs != logs {
				t.Errorf("%d wood: %d houses and %d logs after refusal, want 0 houses and %d logs", wood, len(w.Houses), w.Stronghold.Logs, logs)
			}
		}
	})

	t.Run("forest cut off by water", func(t *testing.T) {
		m, err := Parse(`
F~....
~.....
......
......
......
`)
		if err != nil {
			t.Fatal(err)
		}
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{3, 2}, Logs: logs}}
		err = w.PlaceHouse(Point{1, 1}) // 2 tiles from the forest, behind the water
		if err == nil {
			t.Fatalf("placing a house beside a cut-off forest succeeded, want refusal")
		}
		if !strings.Contains(err.Error(), want) {
			t.Errorf("refusal error = %q, want it to contain %q", err, want)
		}
		if len(w.Houses) != 0 || w.Stronghold.Logs != logs {
			t.Errorf("%d houses and %d logs after refusal, want 0 houses and %d logs", len(w.Houses), w.Stronghold.Logs, logs)
		}
	})

	t.Run("exactly enough wood", func(t *testing.T) {
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{3, 2}, Logs: logs}}
		if err := w.PlaceHouse(near); err != nil {
			t.Fatalf("placing a house with exactly %d wood in range: %v", HouseCost, err)
		}
		if len(w.Houses) != 1 || w.Stronghold.Logs != logs-HouseCost {
			t.Errorf("%d houses and %d logs after placement, want 1 house and %d logs", len(w.Houses), w.Stronghold.Logs, logs-HouseCost)
		}
	})
}

func TestRichPlayerBuildsOnOpenLand(t *testing.T) {
	m, err := Parse(`
..........
..........
..........
..........
`)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		logs int
		ok   bool
	}{
		{2 * HouseCost, true},
		{2*HouseCost - 1, false},
	} {
		t.Run(fmt.Sprintf("%d logs", tt.logs), func(t *testing.T) {
			// The one woodcutter household has no wood in range.
			w := &World{
				Map:        m,
				Stronghold: Stronghold{Tile: Point{3, 2}, Logs: tt.logs},
				Houses:     []House{{Kind: Woodcutter, Tile: Point{0, 0}}},
			}
			err := w.PlaceHouse(Point{9, 0})
			houses, logs := 2, tt.logs-HouseCost
			if !tt.ok {
				houses, logs = 1, tt.logs
				want := fmt.Sprintf("%d wood in range or %d logs in stock", HouseCost, 2*HouseCost)
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Errorf("refusal error = %v, want it to contain %q", err, want)
				}
			} else if err != nil {
				t.Errorf("placing a house on open land: %v", err)
			}
			if len(w.Houses) != houses || w.Stronghold.Logs != logs {
				t.Errorf("%d houses and %d logs, want %d houses and %d logs", len(w.Houses), w.Stronghold.Logs, houses, logs)
			}
		})
	}
}

func TestDutyRecovery(t *testing.T) {
	m, err := Parse(`
F..........
...........
...........
...........
...........
`)
	if err != nil {
		t.Fatal(err)
	}
	// Enough for the first house and one palisade tile above the price of the
	// second house.
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{4, 2}, Logs: 2*HouseCost + PalisadeCost, Grain: StartingGrain}}
	open, near := Point{10, 0}, Point{1, 0}
	if err := w.PlaceHouse(open); err != nil {
		t.Fatalf("placing the first house on open land: %v", err)
	}
	if !w.SetJob(open, Duty) {
		t.Fatal("switching the house to stronghold duty failed")
	}
	for range 10 * PalisadeTicks {
		w.Tick()
	}
	if len(w.Palisade) != 1 || w.Stronghold.Logs != HouseCost {
		t.Fatalf("%d palisade tiles and %d logs, want 1 tile and %d logs", len(w.Palisade), w.Stronghold.Logs, HouseCost)
	}
	if err := w.PlaceHouse(Point{10, 1}); err == nil {
		t.Error("placing a second house on open land succeeded, want refusal")
	}
	if err := w.PlaceHouse(near); err != nil {
		t.Fatalf("placing a house near trees: %v", err)
	}
	w.SetJob(near, Woodcutter)
	tickUntil(t, w, "all the wood from the forest tile", func() bool { return w.Stronghold.Logs == TreeWood })
}

func TestFarmhouseOnOpenLand(t *testing.T) {
	m, err := Parse(`
F.........
..........
..........
..........
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{3, 2}, Logs: StartingLogs}}
	woodcutter, open := Point{1, 0}, Point{9, 0}
	if err := w.PlaceHouse(woodcutter); err != nil {
		t.Fatal(err)
	}
	if wood := w.woodInRange(open); wood != 0 {
		t.Fatalf("%d wood in range of %v, want none", wood, open)
	}
	if err := w.PlaceHouse(open); err != nil {
		t.Fatalf("placing a house on open land while a woodcutter has wood in range: %v", err)
	}
	if len(w.Houses) != 2 || w.Stronghold.Logs != StartingLogs-2*HouseCost {
		t.Errorf("%d houses and %d logs, want 2 houses and %d logs", len(w.Houses), w.Stronghold.Logs, StartingLogs-2*HouseCost)
	}
	if !w.SetJob(open, Farmer) {
		t.Errorf("switching the open-land house to farming failed: houses %v", w.Houses)
	}

	t.Run("farmer household unlocks open land", func(t *testing.T) {
		farmer := Point{1, 0}
		w := &World{
			Map:        m,
			Stronghold: Stronghold{Tile: Point{3, 2}, Logs: 2*HouseCost - 1},
			Houses:     []House{{Kind: Farmer, Tile: farmer}},
			Workers:    []Worker{{Tile: farmer}},
		}
		if wood := w.woodInRange(farmer); wood < HouseCost {
			t.Fatalf("%d wood in range of the farmer, want at least %d", wood, HouseCost)
		}
		if err := w.PlaceHouse(open); err != nil {
			t.Fatalf("a household with wood in range did not unlock a house on open land: %v", err)
		}
		if len(w.Houses) != 2 || w.Stronghold.Logs != 2*HouseCost-1-HouseCost {
			t.Errorf("%d houses and %d logs after placement, want 2 houses and %d logs", len(w.Houses), w.Stronghold.Logs, 2*HouseCost-1-HouseCost)
		}
	})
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
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{6, 6}, Logs: HouseCost, Grain: StartingGrain}}
	if err := w.PlaceHouse(Point{2, 2}); err != nil {
		t.Fatal(err)
	}
	w.SetJob(Point{2, 2}, Woodcutter)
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
	tick(trip - 1)
	if w.Stronghold.Logs != 0 || k.Carrying != Log {
		t.Fatalf("after %d ticks: %d logs and carrying %v; want the first log still on the way", trip-1, w.Stronghold.Logs, k.Carrying)
	}
	tick(1)
	if got := m.Wood[near.Y*m.W+near.X]; got != TreeWood-1 {
		t.Errorf("wood on %v = %d, want %d", near, got, TreeWood-1)
	}
	if w.Stronghold.Logs != 1 || k.Carrying != Nothing || k.Tile != w.Stronghold.Tile {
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

	t.Run("generated world", func(t *testing.T) {
		w := NewWorld(7) // before STEP-33 this seed put forest under the stronghold
		checkOnGrass(t, w.Map, w.Stronghold)
		var house Point
		found := false
		for y := w.Stronghold.Tile.Y - WorkRange; y <= w.Stronghold.Tile.Y+StrongholdSize+WorkRange && !found; y++ {
			for x := w.Stronghold.Tile.X - WorkRange; x <= w.Stronghold.Tile.X+StrongholdSize+WorkRange && !found; x++ {
				p := Point{x, y}
				if w.checkFree(p) != nil {
					continue
				}
				if _, ok := w.nearestTree(&Worker{Tile: p}, &House{Tile: p}); ok {
					house, found = p, true
				}
			}
		}
		if !found {
			t.Fatal("no free grass beside a tree near the stronghold")
		}
		if err := w.PlaceHouse(house); err != nil {
			t.Fatal(err)
		}
		w.SetJob(house, Woodcutter)
		left := w.Stronghold.Logs
		tickUntil(t, w, "the woodcutter to bring a log", func() bool { return w.Stronghold.Logs > left })
	})
}

func TestSelectedWoodcutterShowsActivity(t *testing.T) {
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
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{6, 6}, Logs: HouseCost, Grain: StartingGrain}}
	house := Point{2, 2}
	if err := w.PlaceHouse(house); err != nil {
		t.Fatal(err)
	}
	w.SetJob(house, Woodcutter)
	if !w.Select(house) {
		t.Fatal("selecting the woodcutter house failed")
	}
	k := &w.Workers[0]
	check := func(want string) {
		t.Helper()
		if got := w.Status(); !strings.Contains(got, "now: "+want) {
			t.Errorf("selected woodcutter status:\n%s\nwant it to show %q", got, "now: "+want)
		}
	}
	check("walking to wood")
	tickUntil(t, w, "the woodcutter to reach the tree", func() bool { return k.Tile == k.Target })
	check("chopping")
	tickUntil(t, w, "the woodcutter to chop a log", func() bool { return k.Carrying == Log })
	check("carrying a log")
	if got := w.Status(); !strings.Contains(got, fmt.Sprintf("a chop takes %d ticks", ChopTicks)) {
		t.Errorf("selected woodcutter status does not name the chop time:\n%s", got)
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
	if err := w.PlaceHouse(Point{0, 4}); err != nil {
		t.Fatal(err)
	}
	w.SetJob(Point{0, 4}, Woodcutter)
	k := &w.Workers[0]
	const trip = 2*TicksPerTile + ChopTicks + 2*TicksPerTile // walk there, chop once, walk to the stronghold
	for range trip {
		w.Tick()
	}
	if want := StartingLogs - HouseCost + 1; w.Stronghold.Logs != want {
		t.Errorf("stronghold has %d logs, want %d", w.Stronghold.Logs, want)
	}
	if k.Carrying != Nothing || k.Tile != w.Stronghold.Tile {
		t.Errorf("woodcutter on %v carrying = %v; want him at the stronghold empty-handed", k.Tile, k.Carrying)
	}
}

func TestWoodcutterRange(t *testing.T) {
	m, err := Parse(`
......
......
......
...F..
......
.....F
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 4}, Logs: HouseCost, Grain: StartingGrain}}
	house, far, near := Point{1, 1}, Point{5, 5}, Point{3, 3} // far is 8 tiles away, near is 4
	if err := w.PlaceHouse(house); err != nil {
		t.Fatal(err)
	}
	w.SetJob(house, Woodcutter)
	k, h := &w.Workers[0], &w.Houses[0]
	for range TreeWood * (ChopTicks + 10*TicksPerTile) {
		w.Tick()
	}
	noTrees := fmt.Sprintf("no trees within %d tiles", WorkRange)
	if k.HasTarget || k.Tile != house || h.Stall != noTrees {
		t.Errorf("target %v (%v), woodcutter on %v, stall %q; want no target, him at the house, stall %q",
			k.Target, k.HasTarget, k.Tile, h.Stall, noTrees)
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

func TestWoodcutterShowsWoodLeftInRange(t *testing.T) {
	w := NewWorld(2)
	house := Point{31, 34}
	if err := w.PlaceHouse(house); err != nil {
		t.Fatal(err)
	}
	if !w.SetJob(house, Woodcutter) {
		t.Fatal("switching the house to woodcutting failed")
	}
	if !w.Select(house) {
		t.Fatal("the woodcutter house cannot be selected")
	}
	want := fmt.Sprintf("40 wood left within %d tiles", WorkRange)
	if got := w.Status(); !strings.Contains(got, want) {
		t.Fatalf("selected woodcutter does not show %q:\n%s", want, got)
	}
	tickUntil(t, w, "the woodcutter to chop wood", func() bool {
		return w.woodInRange(house) < 40
	})
	if got := w.woodInRange(house); got != 39 {
		t.Fatalf("%d wood left in range after the first chop, want 39", got)
	}
	want = fmt.Sprintf("39 wood left within %d tiles", WorkRange)
	if got := w.Status(); !strings.Contains(got, want) {
		t.Errorf("after a chop the selected woodcutter does not show %q:\n%s", want, got)
	}
}

func TestSeed2WoodDepletionRecovery(t *testing.T) {
	w := NewWorld(2)
	w.Stronghold.Grain = 1000 // food is not what this test checks
	home := Point{31, 34}
	if err := w.PlaceHouse(home); err != nil {
		t.Fatal(err)
	}
	if !w.SetJob(home, Woodcutter) {
		t.Fatal("switching the house to woodcutting failed")
	}
	tickUntil(t, w, "the woodcutter on seed 2 to exhaust the wood in his range", func() bool {
		return w.woodInRange(home) == 0 && w.Houses[0].Stall != ""
	})
	if w.DeadEnd() {
		t.Fatalf("seed 2 reports a dead end after local exhaustion with %d logs and %d wood left", w.Stronghold.Logs, totalWood(w.Map))
	}
	if !w.SetJob(home, Farmer) {
		t.Fatal("changing the exhausted woodcutter's job failed")
	}
	next, ok := Point{}, false
	for y := range w.Map.H {
		for x := range w.Map.W {
			p := Point{x, y}
			if !ok && w.checkFree(p) == nil && w.woodInRange(p) >= HouseCost {
				next, ok = p, true
			}
		}
	}
	if !ok {
		t.Fatal("no free tile near remaining forest on seed 2")
	}
	if err := w.PlaceHouse(next); err != nil {
		t.Fatalf("building a house at %v near remaining forest: %v", next, err)
	}
	if !w.SetJob(next, Woodcutter) {
		t.Fatal("switching the new house to woodcutting failed")
	}
	if w.DeadEnd() {
		t.Fatal("seed 2 reports a dead end after building near remaining forest")
	}
	before := w.Stronghold.Logs
	tickUntil(t, w, "the new woodcutter near remaining forest to bring a log", func() bool {
		return w.Stronghold.Logs > before
	})
	if w.DeadEnd() {
		t.Fatal("seed 2 reports a dead end after a new log arrived")
	}
}

func TestNoTreesMessage(t *testing.T) {
	m, err := Parse(`
........
........
........
........
........
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{3, 1}, Logs: 2 * HouseCost}}
	house := Point{0, 4}
	if err := w.PlaceHouse(house); err != nil {
		t.Fatal(err)
	}
	w.SetJob(house, Woodcutter)
	want := fmt.Sprintf("no trees within %d tiles", WorkRange)
	if got := w.Houses[0].Stall; got != want {
		t.Errorf("woodcutter with no reachable wood shows %q, want %q", got, want)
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
