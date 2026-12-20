package sim

import "testing"

// checkOnGrass fails the test if any stronghold tile is not grass.
func checkOnGrass(t *testing.T, m Map, s Stronghold) {
	t.Helper()
	for dy := range StrongholdSize {
		for dx := range StrongholdSize {
			if p := (Point{s.Tile.X + dx, s.Tile.Y + dy}); m.Tiles[p.Y*m.W+p.X] != Grass {
				t.Errorf("stronghold tile %v is not grass", p)
			}
		}
	}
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
