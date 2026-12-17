package sim

// GrodSize is the side of the gród in tiles.
const GrodSize = 2

// Grod is the stronghold. Tile is its top-left tile; it covers GrodSize×GrodSize tiles.
type Grod struct{ Tile Point }

// grodSpot is where the gród should stand on a 64×64 map: near the centre.
var grodSpot = Point{31, 31}

// PlaceGrod puts the gród at want if all its tiles are walkable. If not, it
// searches rings around want, nearest first, each ring row by row, and takes
// the first spot that fits. ok is false if no spot on the map fits.
func PlaceGrod(m Map, want Point) (g Grod, ok bool) {
	for r := 0; r < max(m.W, m.H); r++ {
		for y := want.Y - r; y <= want.Y+r; y++ {
			for x := want.X - r; x <= want.X+r; x++ {
				onRing := abs(x-want.X) == r || abs(y-want.Y) == r
				if p := (Point{x, y}); onRing && grodFits(m, p) {
					return Grod{p}, true
				}
			}
		}
	}
	return Grod{}, false
}

func grodFits(m Map, p Point) bool {
	for dy := range GrodSize {
		for dx := range GrodSize {
			if !m.Walkable(Point{p.X + dx, p.Y + dy}) {
				return false
			}
		}
	}
	return true
}
