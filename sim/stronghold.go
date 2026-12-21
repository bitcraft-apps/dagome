package sim

import "slices"

// StrongholdSize is the side of the stronghold in tiles.
const StrongholdSize = 2

// StartingLogs is how many logs the stronghold holds when the world starts.
const StartingLogs = 10

// StartingGrain is how much grain the stronghold granary holds when the world starts.
const StartingGrain = 10

// Stronghold is the seat near the map centre and the store of logs and grain.
// Tile is its top-left tile; it covers StrongholdSize×StrongholdSize tiles.
type Stronghold struct {
	Tile  Point
	Logs  int // the one log stock of the world
	Grain int // the one grain stock of the world
}

// StockState is the stronghold stock as the panel and textplay show it.
type StockState struct {
	Logs    int
	Grain   int
	NoGrain bool // the granary is empty
}

// Stocks returns the stronghold logs and grain and whether the granary is empty.
func (w *World) Stocks() StockState {
	return StockState{Logs: w.Stronghold.Logs, Grain: w.Stronghold.Grain, NoGrain: w.Stronghold.Grain == 0}
}

// covers reports whether p is one of the tiles of the stronghold s.
func (s Stronghold) covers(p Point) bool {
	return p.X >= s.Tile.X && p.X < s.Tile.X+StrongholdSize &&
		p.Y >= s.Tile.Y && p.Y < s.Tile.Y+StrongholdSize
}

// strongholdSpot is where the stronghold should stand on a 64×64 map: near the centre.
var strongholdSpot = Point{31, 31}

// PlaceStronghold puts the stronghold at want if all its tiles are grass and
// the complete palisade would cut no land off from it. If not, it searches rings
// around want, nearest first, each ring row by row, and takes the first spot that
// fits. ok is false if no spot on the map fits.
func PlaceStronghold(m Map, want Point) (s Stronghold, ok bool) {
	for r := 0; r < max(m.W, m.H); r++ {
		for y := want.Y - r; y <= want.Y+r; y++ {
			for x := want.X - r; x <= want.X+r; x++ {
				onRing := abs(x-want.X) == r || abs(y-want.Y) == r
				if p := (Point{x, y}); onRing && strongholdFits(m, p) {
					return Stronghold{Tile: p}, true
				}
			}
		}
	}
	return Stronghold{}, false
}

func strongholdFits(m Map, p Point) bool {
	for dy := range StrongholdSize {
		for dx := range StrongholdSize {
			q := Point{p.X + dx, p.Y + dy}
			if !m.Walkable(q) || m.Tiles[q.Y*m.W+q.X] != Grass {
				return false
			}
		}
	}
	return gateReachesAll(m, Stronghold{Tile: p})
}

// gateReachesAll reports whether every land tile of m can be reached from s once
// the palisade around it is complete.
func gateReachesAll(m Map, s Stronghold) bool {
	reached := make([]int, len(m.Tiles))
	for _, p := range palisadeRing(m, s) {
		if !slices.Contains(s.Gate(), p) {
			reached[p.Y*m.W+p.X] = 1 // fill does not walk here, as if the wall stood
		}
	}
	m.fill(s.Tile, 1, reached)
	for i, t := range m.Tiles {
		if t != Water && reached[i] == 0 {
			return false
		}
	}
	return true
}
