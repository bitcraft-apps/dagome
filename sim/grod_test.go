package sim

import "testing"

// checkOnLand fails the test if any gród tile is not walkable land.
func checkOnLand(t *testing.T, m Map, g Grod) {
	t.Helper()
	for dy := range GrodSize {
		for dx := range GrodSize {
			if p := (Point{g.Tile.X + dx, g.Tile.Y + dy}); !m.Walkable(p) {
				t.Errorf("gród tile %v is not walkable land", p)
			}
		}
	}
}

func TestGrodPosition(t *testing.T) {
	if g, want := NewWorld(seed).Grod, (Point{31, 31}); g.Tile != want {
		t.Errorf("gród at %v, want %v", g.Tile, want)
	}
}

func TestGrodOnLand(t *testing.T) {
	w := NewWorld(seed)
	checkOnLand(t, w.Map, w.Grod)
}

func TestGrodAvoidsWater(t *testing.T) {
	m, err := Parse(`
.....
.~~..
.~~..
.....
`)
	if err != nil {
		t.Fatal(err)
	}
	g, ok := PlaceGrod(m, Point{1, 1}) // the wanted spot is water
	if !ok {
		t.Fatal("PlaceGrod found no spot")
	}
	checkOnLand(t, m, g)
}
