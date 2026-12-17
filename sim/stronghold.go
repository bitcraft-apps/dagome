package sim

// StrongholdSize is the side of the stronghold in tiles.
const StrongholdSize = 2

// Stronghold is the 2x2 landmark near the map centre. Tile is its top-left tile; it covers StrongholdSize×StrongholdSize tiles.
type Stronghold struct{ Tile Point }

// strongholdSpot is where the stronghold should stand on a 64×64 map: near the centre.
var strongholdSpot = Point{31, 31}

// PlaceStronghold puts the stronghold at want if all its tiles are walkable. If not, it
// searches rings around want, nearest first, each ring row by row, and takes
// the first spot that fits. ok is false if no spot on the map fits.
func PlaceStronghold(m Map, want Point) (g Stronghold, ok bool) {
	for r := 0; r < max(m.W, m.H); r++ {
		for y := want.Y - r; y <= want.Y+r; y++ {
			for x := want.X - r; x <= want.X+r; x++ {
				onRing := abs(x-want.X) == r || abs(y-want.Y) == r
				if p := (Point{x, y}); onRing && strongholdFits(m, p) {
					return Stronghold{p}, true
				}
			}
		}
	}
	return Stronghold{}, false
}

func strongholdFits(m Map, p Point) bool {
	for dy := range StrongholdSize {
		for dx := range StrongholdSize {
			if !m.Walkable(Point{p.X + dx, p.Y + dy}) {
				return false
			}
		}
	}
	return true
}
