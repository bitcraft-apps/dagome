package sim

import (
	"fmt"
	"slices"
	"strings"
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
		want := []Point{
			{1, 1}, {2, 1}, {3, 1}, {4, 1},
			{4, 2},
			{1, 3}, {4, 3},
			{1, 4}, {2, 4}, {3, 4}, {4, 4},
		}
		w.Stronghold.Logs = len(want)*PalisadeCost + HouseCost
		w.Stronghold.Grain = StartingGrain
		addDuty(w, Point{5, 6})
		tickUntil(t, w, "the water ring of palisade", func() bool { return len(w.Palisade) == len(want) })
		if !slices.Equal(w.Palisade, want) || w.Stronghold.Logs != HouseCost {
			t.Fatalf("water ring: palisade %v and %d logs, want %v and %d logs",
				w.Palisade, w.Stronghold.Logs, want, HouseCost)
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
	w.SetJob(Point{5, 3}, Woodcutter)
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

func TestSelectShowsPalisadeRule(t *testing.T) {
	m, err := Parse(`
......
.F....
......
......
......
.....~
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{2, 2}}}
	forest := Point{1, 1}
	w.raise(forest)
	w.raise(Point{2, 4})
	if m.Tiles[1*m.W+1] != Grass || m.Wood[1*m.W+1] != 0 {
		t.Error("a raised tile keeps its forest, but the rule says that it is cleared")
	}
	for _, tt := range []struct {
		p    Point
		want string
	}{
		{Point{2, 2}, "selected stronghold\n"},
		{Point{3, 3}, "selected stronghold\n"},
		{forest, "selected palisade tile 1,1: wall, raised\n"},
		{Point{4, 1}, "selected palisade tile 4,1: wall, not raised yet\n"},
		{Point{2, 4}, "selected palisade tile 2,4: gate, raised\n"},
		{Point{3, 4}, "selected palisade tile 3,4: gate, not raised yet\n"},
	} {
		w.Selected = nil
		if !w.Select(tt.p) {
			t.Fatalf("%v cannot be selected", tt.p)
		}
		if w.Stronghold.covers(tt.p) && *w.Selected != w.Stronghold.Tile {
			t.Errorf("selecting %v selects %v, want the top-left tile of the stronghold", tt.p, *w.Selected)
		}
		_, got, _ := strings.Cut(w.Status(), "\n\n") // the lines above always show the progress
		for _, want := range []string{
			tt.want,
			"2 of 12 palisade tiles raised",
			"any house can take it",
			fmt.Sprintf("takes %d logs from the stronghold for each palisade tile", PalisadeCost),
			"clears any forest on it and that wood is lost",
		} {
			if !strings.Contains(got, want) {
				t.Errorf("selecting %v does not show %q:\n%s", tt.p, want, got)
			}
		}
	}
	before := *w.Selected
	for _, p := range []Point{{0, 0}, {5, 5}, {-1, 2}} {
		if w.Select(p) || *w.Selected != before {
			t.Errorf("%v has nothing on it, but the selection is %v", p, *w.Selected)
		}
	}
}
