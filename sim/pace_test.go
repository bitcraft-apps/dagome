package sim

import (
	"math/rand/v2"
	"testing"
)

func paceWorld(t *testing.T) Map {
	t.Helper()
	m, err := Parse(`
....
....
....
....
`)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestReadablePace(t *testing.T) {
	t.Run("walking one tile", func(t *testing.T) {
		w := &World{
			Map:     paceWorld(t),
			rng:     rand.New(rand.NewPCG(1, 0)),
			Walkers: []Walker{{Tile: Point{0, 0}, Path: []Point{{1, 0}}}},
		}
		for range TicksPerTile - 1 {
			w.Tick()
		}
		if got := w.Walkers[0].Tile; got != (Point{0, 0}) {
			t.Fatalf("after %d ticks: walker on %v, want the starting tile", TicksPerTile-1, got)
		}
		w.Tick()
		if got := w.Walkers[0].Tile; got != (Point{1, 0}) {
			t.Fatalf("after %d ticks: walker on %v, want the next tile", TicksPerTile, got)
		}
	})

	t.Run("chopping one log", func(t *testing.T) {
		m := paceWorld(t)
		forest := Point{1, 1}
		m.Tiles[forest.Y*m.W+forest.X], m.Wood[forest.Y*m.W+forest.X] = Forest, TreeWood
		w := &World{
			Map:        m,
			Stronghold: Stronghold{Tile: Point{0, 0}},
			Houses:     []House{{Kind: Woodcutter, Tile: Point{2, 2}}},
			Workers:    []Worker{{Tile: forest, Target: forest, HasTarget: true}},
		}
		for range ChopTicks - 1 {
			w.Tick()
		}
		if got := m.Wood[forest.Y*m.W+forest.X]; got != TreeWood {
			t.Fatalf("after %d ticks: %d wood, want %d", ChopTicks-1, got, TreeWood)
		}
		w.Tick()
		if got := m.Wood[forest.Y*m.W+forest.X]; got != TreeWood-1 {
			t.Fatalf("after %d ticks: %d wood, want %d", ChopTicks, got, TreeWood-1)
		}
	})

	t.Run("raising one palisade tile", func(t *testing.T) {
		m := paceWorld(t)
		stronghold := Stronghold{Tile: Point{1, 1}}
		p := palisadeRing(m, stronghold)[0]
		w := &World{
			Map:        m,
			Stronghold: stronghold,
			Houses:     []House{{Kind: Duty, Tile: p}},
			Workers:    []Worker{{Tile: p, Target: p, HasTarget: true, Carrying: PalisadeLogs}},
		}
		for range PalisadeTicks - 1 {
			w.Tick()
		}
		if len(w.Palisade) != 0 {
			t.Fatalf("after %d ticks: palisade %v, want none", PalisadeTicks-1, w.Palisade)
		}
		w.Tick()
		if len(w.Palisade) != 1 {
			t.Fatalf("after %d ticks: palisade %v, want one tile", PalisadeTicks, w.Palisade)
		}
	})

	t.Run("harvesting one field", func(t *testing.T) {
		m := paceWorld(t)
		field := Point{2, 2}
		w := &World{
			Map:        m,
			Stronghold: Stronghold{Tile: Point{0, 0}},
			Houses:     []House{{Kind: Farmer, Tile: field}},
			Fields:     []Field{{Tile: field, Harvests: FieldHarvests}},
			Workers:    []Worker{{Tile: field, Target: field, HasTarget: true}},
		}
		for range HarvestTicks - 1 {
			w.Tick()
		}
		if got := w.Fields[0].Harvests; got != FieldHarvests {
			t.Fatalf("after %d ticks: %d harvests left, want %d", HarvestTicks-1, got, FieldHarvests)
		}
		w.Tick()
		if got := w.Fields[0].Harvests; got != FieldHarvests-1 {
			t.Fatalf("after %d ticks: %d harvests left, want %d", HarvestTicks, got, FieldHarvests-1)
		}
	})

	t.Run("eating one grain", func(t *testing.T) {
		w := &World{
			Map:        paceWorld(t),
			Stronghold: Stronghold{Tile: Point{0, 0}, Grain: 2},
			Houses:     []House{{Kind: NoJob, Tile: Point{1, 1}}},
		}
		for range EatTicks - 1 {
			w.Tick()
		}
		if got := w.Stronghold.Grain; got != 2 {
			t.Fatalf("after %d ticks: %d grain, want 2", EatTicks-1, got)
		}
		w.Tick()
		if got := w.Stronghold.Grain; got != 1 {
			t.Fatalf("after %d ticks: %d grain, want 1", EatTicks, got)
		}
	})
}
