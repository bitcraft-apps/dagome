package sim

import "testing"

// checkOnLand fails the test if any stronghold tile is not walkable land.
func checkOnLand(t *testing.T, m Map, s Stronghold) {
	t.Helper()
	for dy := range StrongholdSize {
		for dx := range StrongholdSize {
			if p := (Point{s.Tile.X + dx, s.Tile.Y + dy}); !m.Walkable(p) {
				t.Errorf("stronghold tile %v is not walkable land", p)
			}
		}
	}
}

func TestStrongholdPosition(t *testing.T) {
	if s, want := NewWorld(seed).Stronghold, (Point{31, 31}); s.Tile != want {
		t.Errorf("stronghold at %v, want %v", s.Tile, want)
	}
}

func TestStrongholdOnLand(t *testing.T) {
	w := NewWorld(seed)
	checkOnLand(t, w.Map, w.Stronghold)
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
	checkOnLand(t, m, s)
}
