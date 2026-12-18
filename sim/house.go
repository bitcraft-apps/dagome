package sim

import (
	"errors"
	"fmt"
	"slices"
)

// HouseKind tells what a house does. Woodcutter is the only kind for now.
type HouseKind uint8

const Woodcutter HouseKind = iota

// HouseCost is how many logs a new house costs from the stronghold stock.
const HouseCost = 5

// House is a building that covers one tile.
type House struct {
	Kind  HouseKind
	Tile  Point
	Stall string // why the house does no work, such as "no trees"; empty when it works
}

// PlaceHouse adds a woodcutter house at p for HouseCost logs. It returns an error
// and adds nothing if p is outside the map, water, forest, under the stronghold
// or the palisade ring, under another house, or if the stronghold has fewer than
// HouseCost logs.
func (w *World) PlaceHouse(p Point) error {
	m := w.Map
	switch {
	case p.X < 0 || p.Y < 0 || p.X >= m.W || p.Y >= m.H:
		return fmt.Errorf("tile %d,%d is outside the map", p.X, p.Y)
	case m.Tiles[p.Y*m.W+p.X] == Water:
		return errors.New("cannot build on water")
	case m.Tiles[p.Y*m.W+p.X] == Forest:
		return errors.New("cannot build on forest")
	case p.X >= w.Stronghold.Tile.X && p.X < w.Stronghold.Tile.X+StrongholdSize &&
		p.Y >= w.Stronghold.Tile.Y && p.Y < w.Stronghold.Tile.Y+StrongholdSize:
		return errors.New("the stronghold stands here")
	case slices.Contains(palisadeRing(m, w.Stronghold), p):
		return errors.New("the palisade ring goes here")
	}
	for _, h := range w.Houses {
		if h.Tile == p {
			return errors.New("a house stands here")
		}
	}
	if w.Stronghold.Logs < HouseCost {
		return fmt.Errorf("not enough logs: a house costs %d logs", HouseCost)
	}
	w.Stronghold.Logs -= HouseCost
	w.Houses = append(w.Houses, House{Kind: Woodcutter, Tile: p})
	w.Workers = append(w.Workers, Worker{Tile: p})
	w.findTree(&w.Workers[len(w.Workers)-1], &w.Houses[len(w.Houses)-1])
	return nil
}

// ChopTicks is how many ticks a woodcutter needs to chop one wood.
const ChopTicks = 60

// WorkRange is how far (Manhattan) from his house a woodcutter goes to chop.
const WorkRange = 6

// Worker is the woodcutter of a house. He walks to the nearest forest tile in range,
// chops one wood and carries the log to the stronghold.
type Worker struct {
	Tile      Point
	Path      []Point // tiles still to walk; Path[0] is the next tile
	Progress  int     // ticks spent on the way from Tile to Path[0]
	Target    Point   // the forest tile he walks to or chops
	HasTarget bool    // false when no forest is left in range
	Chop      int     // ticks spent on the current wood
	Carrying  bool    // he carries a log to the stronghold
}

// Chopping reports whether k stands on his target tile and chops it.
func (k Worker) Chopping() bool {
	return !k.Carrying && k.HasTarget && len(k.Path) == 0 && k.Tile == k.Target
}

// work moves k, the woodcutter of house h, one tick forward: walk, put a log
// down at the stronghold, chop, or look for a forest tile.
func (w *World) work(k *Worker, h *House) {
	m := w.Map
	switch i := k.Target.Y*m.W + k.Target.X; {
	case len(k.Path) > 0:
		if k.Progress++; k.Progress == TicksPerTile {
			k.Tile, k.Path, k.Progress = k.Path[0], k.Path[1:], 0
			if k.Carrying && len(k.Path) == 0 { // the path ends at the stronghold
				w.Stronghold.Logs++
				k.Carrying = false
				w.findTree(k, h)
			}
		}
	case k.Chopping() && m.Wood[i] > 0: // another woodcutter may have cleared it
		if k.Chop++; k.Chop < ChopTicks {
			return
		}
		k.Chop = 0
		if m.Wood[i]--; m.Wood[i] == 0 {
			m.Tiles[i] = Grass
		}
		w.haul(k)
	default:
		w.findTree(k, h)
	}
}

// haul sends k to the stronghold with a log. If no way leads there he loses the
// log: water next to the ring can cut the gate or a wall tile off. The game map
// has no such spot.
func (w *World) haul(k *Worker) {
	k.Path, k.Carrying = w.path(k.Tile, w.Stronghold.Tile)
}

// findTree sets k's target to the nearest forest tile with wood within
// WorkRange of house h, not under the closed palisade, and his path to it. On a
// tie the lowest Y, then the lowest X wins. With no such tile he walks home and
// h stalls with "no trees".
func (w *World) findTree(k *Worker, h *House) {
	m := w.Map
	k.HasTarget, k.Path, k.Chop, h.Stall = false, nil, 0, ""
	best := 0.0
	for y := max(h.Tile.Y-WorkRange, 0); y <= min(h.Tile.Y+WorkRange, m.H-1); y++ {
		r := WorkRange - abs(y-h.Tile.Y)
		for x := max(h.Tile.X-r, 0); x <= min(h.Tile.X+r, m.W-1); x++ {
			p := Point{x, y}
			if d := manhattan(k.Tile, p); m.Wood[y*m.W+x] > 0 && !w.walled(p) && (!k.HasTarget || d < best) {
				k.Target, k.HasTarget, best = p, true, d
			}
		}
	}
	if k.HasTarget {
		if k.Path, k.HasTarget = w.path(k.Tile, k.Target); k.HasTarget {
			return
		}
		// Generate floods cut-off land, so only a hand-made map, or water
		// next to the closed palisade, gets here.
	}
	h.Stall = "no trees"
	if k.Tile != h.Tile {
		k.Path, _ = w.path(k.Tile, h.Tile)
	}
}
