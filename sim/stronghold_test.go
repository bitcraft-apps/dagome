package sim

import (
	"fmt"
	"strings"
	"testing"
)

type errorReporter interface {
	Helper()
	Errorf(format string, args ...any)
}

type recordedErrors struct{ msgs []string }

func (*recordedErrors) Helper() {}

func (r *recordedErrors) Errorf(format string, args ...any) {
	r.msgs = append(r.msgs, fmt.Sprintf(format, args...))
}

// checkOnGrass fails the test if any stronghold tile is outside the map or not grass.
func checkOnGrass(t errorReporter, m Map, s Stronghold) {
	t.Helper()
	for dy := range StrongholdSize {
		for dx := range StrongholdSize {
			p := Point{s.Tile.X + dx, s.Tile.Y + dy}
			if p.X < 0 || p.Y < 0 || p.X >= m.W || p.Y >= m.H {
				t.Errorf("stronghold tile %v is outside the map", p)
				continue
			}
			if m.Tiles[p.Y*m.W+p.X] != Grass {
				t.Errorf("stronghold tile %v is not grass", p)
			}
		}
	}
}

func TestStrongholdGrassCheckReportsOutside(t *testing.T) {
	m, err := Parse(`
..
..
`)
	if err != nil {
		t.Fatal(err)
	}
	var errs recordedErrors
	checkOnGrass(&errs, m, Stronghold{Tile: Point{1, 1}})
	if want := StrongholdSize*StrongholdSize - 1; len(errs.msgs) != want {
		t.Fatalf("%d errors for 3 tiles outside the map, want %d: %v", len(errs.msgs), want, errs.msgs)
	}
	for _, msg := range errs.msgs {
		if !strings.Contains(msg, "outside the map") {
			t.Errorf("error %q does not report a tile outside the map", msg)
		}
	}
}

func TestNewWorldPanicNamesMissingGrass(t *testing.T) {
	old := strongholdSpot
	defer func() { strongholdSpot = old }()
	strongholdSpot = Point{-1000, -1000}
	defer func() {
		r := recover()
		if r == nil {
			t.Fatal("NewWorld did not panic without a 2×2 grass spot")
		}
		if msg, ok := r.(string); !ok || !strings.Contains(msg, "map has no 2×2 grass for the stronghold") {
			t.Errorf("NewWorld panic = %v, want the missing 2×2 grass named", r)
		}
	}()
	NewWorld(1)
}

func TestStrongholdPosition(t *testing.T) {
	if s, want := NewWorld(seed).Stronghold, (Point{31, 31}); s.Tile != want {
		t.Errorf("stronghold at %v, want %v", s.Tile, want)
	}
}

func TestStrongholdOnGrass(t *testing.T) {
	w := NewWorld(seed)
	checkOnGrass(t, w.Map, w.Stronghold)
}

func TestStrongholdAvoidsWater(t *testing.T) {
	m, err := Parse(`
.....
.~~..
.~~..
.....
`)
	if err != nil {
		t.Fatal(err)
	}
	s, ok := PlaceStronghold(m, Point{1, 1}) // the wanted spot is water
	if !ok {
		t.Fatal("PlaceStronghold found no spot")
	}
	checkOnGrass(t, m, s)
}

func TestStrongholdAvoidsForest(t *testing.T) {
	m, err := Parse(`
FF..
FF..
..FF
..FF
`)
	if err != nil {
		t.Fatal(err)
	}
	s, ok := PlaceStronghold(m, Point{0, 0}) // the wanted spot is forest
	if !ok {
		t.Fatal("PlaceStronghold found no spot")
	}
	checkOnGrass(t, m, s)
	if want := (Point{2, 0}); s.Tile != want {
		t.Errorf("stronghold at %v, want %v", s.Tile, want)
	}
}

func TestStrongholdRefusesWithoutGrass(t *testing.T) {
	m, err := Parse(`
FFFF
FFFF
FFFF
FFFF
`)
	if err != nil {
		t.Fatal(err)
	}
	if s, ok := PlaceStronghold(m, Point{0, 0}); ok {
		t.Errorf("PlaceStronghold placed at %v on a forest map, want refusal", s.Tile)
	}
}

func TestUntouchedWorld(t *testing.T) {
	w := NewWorld(seed)
	for range 10000 {
		w.Tick()
	}
	if s := w.Stronghold; s.Logs != StartingLogs || s.Grain != StartingGrain || len(w.Palisade) != 0 {
		t.Errorf("%d logs, %d grain and %d palisade tiles after 10000 ticks with no player action, want %d, %d and none",
			s.Logs, s.Grain, len(w.Palisade), StartingLogs, StartingGrain)
	}
}

func TestStockState(t *testing.T) {
	w := NewWorld(seed)
	if s := w.Stocks(); s.Logs != StartingLogs || s.Grain != StartingGrain || s.NoGrain {
		t.Errorf("start stocks = %+v, want %d logs, %d grain and no warning", s, StartingLogs, StartingGrain)
	}
	w.Stronghold.Logs, w.Stronghold.Grain = 7, 0
	if s := w.Stocks(); s.Logs != 7 || s.Grain != 0 || !s.NoGrain {
		t.Errorf("empty granary stocks = %+v, want 7 logs, 0 grain and the zero-grain flag", s)
	}
}
