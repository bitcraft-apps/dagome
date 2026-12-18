package sim

import (
	"iter"
	"slices"

	"github.com/fzipp/astar"
)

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

// palisadeRing returns the palisade ring of w. It is computed only once: the
// stronghold never moves, and water never changes.
func (w *World) palisadeRing() []Point {
	if w.ring == nil {
		w.ring = palisadeRing(w.Map, w.Stronghold)
	}
	return w.ring
}

// buildPalisade raises the next segment of the ring around the stronghold,
// one tile at a time, while the stronghold has logs for it and keeps HouseCost
// logs to pay for a house. Water ring tiles are skipped. Trees on the tile are
// cleared and their wood is lost.
func (w *World) buildPalisade() {
	if w.Stronghold.Logs < PalisadeCost+HouseCost {
		return
	}
	ring := w.palisadeRing()
	if len(w.Palisade) >= len(ring) {
		return
	}
	if w.palisadeProgress++; w.palisadeProgress < PalisadeTicks {
		return
	}
	w.palisadeProgress = 0
	w.Stronghold.Logs -= PalisadeCost
	p := ring[len(w.Palisade)]
	w.Palisade = append(w.Palisade, p)
	i := p.Y*w.Map.W + p.X
	w.Map.Tiles[i], w.Map.Wood[i] = Grass, 0
	if len(w.Palisade) == len(ring) {
		w.closePalisade()
	}
}

// Gate returns the two ring tiles south of the stronghold s. Walkers pass the
// closed palisade only there.
func (s Stronghold) Gate() []Point {
	y := s.Tile.Y + StrongholdSize
	return []Point{{s.Tile.X, y}, {s.Tile.X + 1, y}}
}

// closePalisade makes the complete ring block walkers, except at the gate, and
// sends everyone who stands on the wall or is about to cross it another way.
func (w *World) closePalisade() {
	gate := w.Stronghold.Gate()
	for _, p := range w.Palisade {
		if !slices.Contains(gate, p) {
			w.wall = append(w.wall, p)
		}
	}
	for i := range w.Walkers {
		if wk := &w.Walkers[i]; w.walled(wk.Tile) || slices.ContainsFunc(wk.Path, w.walled) {
			wk.Path, wk.Progress = nil, 0 // Tick gives him a new goal
		}
	}
	for i := range w.Workers {
		k := &w.Workers[i]
		if !w.walled(k.Tile) && !slices.ContainsFunc(k.Path, w.walled) {
			continue
		}
		k.Progress = 0
		if k.Carrying != Nothing {
			w.haul(k, k.Carrying)
		} else {
			w.findWork(k, &w.Houses[i])
		}
	}
}

// walled reports whether the closed palisade blocks p.
func (w *World) walled(p Point) bool { return slices.Contains(w.wall, p) }

// Neighbours returns the tiles a walker can step to from p: the walkable tiles
// next to it that the palisade does not block.
func (w *World) Neighbours(p Point) iter.Seq[Point] {
	return func(yield func(Point) bool) {
		for n := range w.Map.Neighbours(p) {
			if !w.walled(n) && !yield(n) {
				return
			}
		}
	}
}

// path returns the tiles to walk from one tile to another, without the first.
// ok is false if no way leads there.
func (w *World) path(from, to Point) (path []Point, ok bool) {
	p := astar.FindPath(w, from, to, step, manhattan)
	if p == nil {
		return nil, false
	}
	return p[1:], true
}
