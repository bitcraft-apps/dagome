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

func TestNoFirewood(t *testing.T) {
	w := NewWorld(seed)
	w.Palisade = w.palisadeRing()
	const logs = HouseCost + 5
	w.Stronghold.Logs = logs
	for range 1200 {
		w.Tick()
	}
	if w.Stronghold.Logs != logs {
		t.Errorf("%d logs after 1200 ticks with nothing to pay for, want %d", w.Stronghold.Logs, logs)
	}
}
