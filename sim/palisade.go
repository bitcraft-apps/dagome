package sim

import (
	"fmt"
	"iter"
	"slices"

	"github.com/fzipp/astar"
)

// PalisadeCost is how many logs one palisade tile costs.
const PalisadeCost = 2

// PalisadeTicks is how many ticks one palisade tile takes to raise.
const PalisadeTicks = 600

// palisadeRing returns the land tiles one step around the stronghold s, row by row.
func palisadeRing(m Map, s Stronghold) []Point {
	var ring []Point
	for y := s.Tile.Y - 1; y <= s.Tile.Y+StrongholdSize; y++ {
		for x := s.Tile.X - 1; x <= s.Tile.X+StrongholdSize; x++ {
			if p := (Point{x, y}); !s.covers(p) && m.Walkable(p) {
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

// PalisadeStatus says how many palisade tiles stand, how many the ring needs and
// what each one costs.
func (w *World) PalisadeStatus() string {
	return fmt.Sprintf("palisade %d/%d tiles, %d logs each", len(w.Palisade), len(w.palisadeRing()), PalisadeCost)
}

// DutyRule tells the player what stronghold duty is for and who can do it.
const DutyRule = "duty builds the palisade and any house can take it"

// selectedPalisade describes the stronghold or the ring tile at p: how much of the
// palisade stands, whether the tile is gate or wall, and how the palisade is built.
// It is empty if p is neither.
func (w *World) selectedPalisade(p Point) string {
	var s string
	switch {
	case w.Stronghold.covers(p):
		s = "selected stronghold"
	case slices.Contains(w.palisadeRing(), p):
		role, state := "wall", "not raised yet"
		if slices.Contains(w.Stronghold.Gate(), p) {
			role = "gate"
		}
		if slices.Contains(w.Palisade, p) {
			state = "raised"
		}
		s = fmt.Sprintf("selected palisade tile %d,%d: %s, %s", p.X, p.Y, role, state)
	default:
		return ""
	}
	return fmt.Sprintf("%s\n%d of %d palisade tiles raised\n%s", s, len(w.Palisade), len(w.palisadeRing()), Duty.rule())
}

// PalisadeLeft returns how many tiles of the palisade ring do not stand yet.
func (w *World) PalisadeLeft() int { return len(w.palisadeRing()) - len(w.Palisade) }

// building reports whether k carries logs from the stronghold to the palisade
// tile k.Target, or raises it.
func (k Worker) building() bool { return k.Carrying == PalisadeLogs && k.HasTarget }

// nextWall returns the next palisade tile to raise: the first one of the ring
// that neither stands nor has a worker with logs for it. If no work can start,
// stall says why. The stronghold keeps HouseCost logs to pay for a house.
func (w *World) nextWall() (p Point, stall string) {
	ring := w.palisadeRing()
	i := slices.IndexFunc(ring, func(p Point) bool {
		return !slices.Contains(w.Palisade, p) &&
			!slices.ContainsFunc(w.Workers, func(k Worker) bool { return k.building() && k.Target == p })
	})
	switch {
	case i < 0:
		return Point{}, "no wall to build"
	case w.Stronghold.Logs < PalisadeCost+HouseCost:
		return Point{}, fmt.Sprintf("needs %d logs in stock: %d for the next tile and %d kept for a house", PalisadeCost+HouseCost, PalisadeCost, HouseCost)
	}
	return ring[i], ""
}

// build moves k, the worker of house h on stronghold duty, one tick forward at
// the end of his path: raise the palisade tile he has logs for, take logs at the
// stronghold, or look for work.
func (w *World) build(k *Worker, h *House) {
	if k.building() {
		if k.Work++; k.Work == PalisadeTicks {
			k.Carrying = Nothing
			w.raise(k.Target)
			w.findWork(k, h)
		}
		return
	}
	p, stall := w.nextWall()
	if stall != "" || k.Tile != w.Stronghold.Tile {
		w.findWork(k, h)
		return
	}
	w.Stronghold.Logs -= PalisadeCost
	k.Carrying, k.Target, k.HasTarget, k.Work, h.Stall = PalisadeLogs, p, true, 0, ""
	// Water can cut a corner tile off on a hand-made map. He then raises it from
	// the stronghold.
	k.Path, _ = w.path(k.Tile, p)
}

// raise puts a palisade segment on the ring tile p. Trees on the tile are cleared
// and their wood is lost. Every tile except the gate blocks all units at once.
func (w *World) raise(p Point) {
	w.Palisade = append(w.Palisade, p)
	i := p.Y*w.Map.W + p.X
	w.Map.Tiles[i], w.Map.Wood[i] = Grass, 0
	if slices.Contains(w.Stronghold.Gate(), p) {
		return
	}
	w.wall = append(w.wall, p)
	w.reroute()
}

// Gate returns the two ring tiles south of the stronghold s. Walkers pass the
// palisade only there, whether they stand or not.
func (s Stronghold) Gate() []Point {
	y := s.Tile.Y + StrongholdSize
	return []Point{{s.Tile.X, y}, {s.Tile.X + 1, y}}
}

// reroute sends everyone who stands on a walled tile or is about to cross one
// another way. A unit on a walled tile may walk off it, never back on.
func (w *World) reroute() {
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
		if k.building() {
			k.HasTarget, k.Work = false, 0 // he brings the palisade logs back first
		}
		if k.Carrying != Nothing {
			w.haul(k, k.Carrying)
		} else {
			w.findWork(k, &w.Houses[i])
		}
	}
}

// walled reports whether a raised palisade tile blocks p.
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
