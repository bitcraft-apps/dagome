package sim

// PalisadeCost is how many logs one palisade tile costs.
const PalisadeCost = 2

// PalisadeTicks is how many ticks one palisade tile takes to raise.
const PalisadeTicks = 60

// palisadeRing returns the land tiles one step around the stronghold s, row by row.
func palisadeRing(m Map, s Stronghold) []Point {
	var ring []Point
	for y := s.Tile.Y - 1; y <= s.Tile.Y+StrongholdSize; y++ {
		for x := s.Tile.X - 1; x <= s.Tile.X+StrongholdSize; x++ {
			inside := x >= s.Tile.X && x < s.Tile.X+StrongholdSize &&
				y >= s.Tile.Y && y < s.Tile.Y+StrongholdSize
			if p := (Point{x, y}); !inside && m.Walkable(p) {
				ring = append(ring, p)
			}
		}
	}
	return ring
}

// buildPalisade raises the next segment of the ring around the stronghold,
// one tile at a time, while the stronghold has logs for it. Water ring tiles
// are skipped.
func (w *World) buildPalisade() {
	if w.Stronghold.Logs < PalisadeCost {
		return
	}
	ring := palisadeRing(w.Map, w.Stronghold)
	if len(w.Palisade) >= len(ring) {
		return
	}
	if w.palisadeProgress++; w.palisadeProgress < PalisadeTicks {
		return
	}
	w.palisadeProgress = 0
	w.Stronghold.Logs -= PalisadeCost
	w.Palisade = append(w.Palisade, ring[len(w.Palisade)])
}
