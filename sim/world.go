package sim

import (
	"iter"
	"math/rand/v2"
)

// Point is a tile position on the map.
type Point struct{ X, Y int }

// Kind tells what a walker is. In this step it only changes its colour.
type Kind uint8

const (
	StressUnit Kind = iota
	StressCarrier
)

// TicksPerTile is how many ticks a walker needs to move one tile.
const TicksPerTile = 90

// TicksPerSecond is how many ticks run in one real second at 1x.
const TicksPerSecond = 60

// Speed is how many ticks one frame runs. Speed only changes how many ticks
// run per frame, so the world is the same at every speed.
type Speed uint8

// The values are the ticks per frame, so do not use iota here.
const (
	Paused  Speed = 0 // no ticks per frame
	Speed1x Speed = 1
	Speed2x Speed = 2
	Speed4x Speed = 4
)

// Walker walks to a random goal on its A* path, then picks a new goal.
type Walker struct {
	Kind     Kind
	Tile     Point   // the tile it stands on
	Path     []Point // tiles still to walk; Path[0] is the next tile
	Progress int     // ticks spent on the way from Tile to Path[0]
	Goals    int     // goals reached so far
}

// World is the map, the stronghold, the houses, the fields and everything that moves on it.
type World struct {
	Map              Map
	Stronghold       Stronghold
	Houses           []House
	Workers          []Worker // one per house, in the same order
	Fields           []Field
	FieldNotice      string // last field renewal notice shown on screen
	fieldNoticeUntil int    // tick when FieldNotice clears
	Walkers          []Walker
	Selected         *Point  // tile of the house, field, stronghold or palisade ring the player selected; nil when none
	Speed            Speed   // ticks per frame
	Ticks            int     // ticks the world has run
	Palisade         []Point // built palisade tiles around the stronghold
	hold             int     // ticks the goal conditions have held
	resetAt          int     // tick when too few fed households last cleared a started hold, 0 before that
	resetFed         int     // households fed at resetAt
	wonAt            int     // tick the goal was first met, 0 before that
	rng              *rand.Rand
	ring             []Point // all palisade tiles, built or not; nil until palisadeRing computes it
	wall             []Point // raised non-gate palisade tiles that block all units
}

// Generate makes a w×h map: grass with about 10% water and 20% forest in blobs.
func Generate(w, h int, rng *rand.Rand) Map {
	m := Map{W: w, H: h, Tiles: make([]Terrain, w*h)}
	paint := func(t Terrain, share float64, blobs int) {
		want, n := int(share*float64(w*h)), 0
		for b := 0; b < blobs; b++ {
			x, y := rng.IntN(w), rng.IntN(h)
			for n < want*(b+1)/blobs {
				if i := y*w + x; m.Tiles[i] == Grass {
					m.Tiles[i] = t
					n++
				}
				x = min(max(x+rng.IntN(3)-1, 0), w-1)
				y = min(max(y+rng.IntN(3)-1, 0), h-1)
			}
		}
	}
	paint(Water, 0.10, 4)
	paint(Forest, 0.20, 10)

	// Water can close off small pockets of land. Flood them, so that every
	// walkable tile can reach every other one.
	comp := make([]int, w*h) // component id of each tile, 0 = none yet
	best, bestN := 0, 0
	for i := range m.Tiles {
		if comp[i] != 0 || m.Tiles[i] == Water {
			continue
		}
		if n := m.fill(Point{i % w, i / w}, i+1, comp); n > bestN {
			best, bestN = i+1, n
		}
	}
	for i := range m.Tiles {
		if comp[i] != best {
			m.Tiles[i] = Water
		}
	}
	m.plant()
	return m
}

// fill writes id into comp for p and every tile that can be reached from it, and
// returns how many tiles that is. comp has one entry per map tile. fill enters
// only tiles with a 0 there.
func (m Map) fill(p Point, id int, comp []int) (n int) {
	comp[p.Y*m.W+p.X] = id
	for stack := []Point{p}; len(stack) > 0; n++ {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		for nb := range m.Neighbours(p) {
			if j := nb.Y*m.W + nb.X; comp[j] == 0 {
				comp[j] = id
				stack = append(stack, nb)
			}
		}
	}
	return n
}

// NewWorld makes a 64×64 world with a stronghold near the centre and no walkers.
func NewWorld(seed uint64) *World {
	rng := rand.New(rand.NewPCG(seed, 0))
	w := &World{Map: Generate(64, 64, rng), rng: rng, Speed: Speed1x}
	s, ok := PlaceStronghold(w.Map, strongholdSpot)
	if !ok {
		panic("sim: the map has no 2×2 grass for the stronghold")
	}
	s.Logs = StartingLogs
	s.Grain = StartingGrain
	w.Stronghold = s
	return w
}

// AddStressWalkers adds 300 stress units and 100 stress carriers on random walkable tiles.
func (w *World) AddStressWalkers() {
	for i := range 400 {
		k := StressUnit
		if i >= 300 {
			k = StressCarrier
		}
		w.Walkers = append(w.Walkers, Walker{Kind: k, Tile: w.randomWalkable()})
		// The first goals are set here, not in the first tick, so that
		// 400 path searches do not all fall into one frame.
		w.newGoal(&w.Walkers[len(w.Walkers)-1])
	}
}

// Walkable reports whether p is on the map and not water.
func (m Map) Walkable(p Point) bool {
	return p.X >= 0 && p.Y >= 0 && p.X < m.W && p.Y < m.H && m.Tiles[p.Y*m.W+p.X] != Water
}

// Neighbours returns the walkable tiles next to p (no diagonals).
func (m Map) Neighbours(p Point) iter.Seq[Point] {
	return func(yield func(Point) bool) {
		for _, d := range [4]Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			if n := (Point{p.X + d.X, p.Y + d.Y}); m.Walkable(n) && !yield(n) {
				return
			}
		}
	}
}

func (w *World) randomWalkable() Point {
	for {
		if p := (Point{w.rng.IntN(w.Map.W), w.rng.IntN(w.Map.H)}); w.Map.Walkable(p) && !w.walled(p) {
			return p
		}
	}
}

func step(a, b Point) float64 { return 1 }

func manhattan(a, b Point) float64 {
	return float64(abs(a.X-b.X) + abs(a.Y-b.Y))
}

func abs(x int) int { return max(x, -x) }

// maxSearches caps the A* searches in one tick. Walkers that reach their
// goals in the same tick would otherwise stall a frame; the rest wait a tick.
const maxSearches = 4

// Frame moves the world forward by one frame: Speed ticks.
func (w *World) Frame() {
	for range int(w.Speed) {
		w.Tick()
	}
}

// Tick moves the world forward by one step.
func (w *World) Tick() {
	searches := 0
	for i := range w.Walkers {
		wk := &w.Walkers[i]
		if len(wk.Path) > 0 {
			if wk.Progress++; wk.Progress < TicksPerTile {
				continue
			}
			wk.Tile, wk.Path, wk.Progress = wk.Path[0], wk.Path[1:], 0
			if len(wk.Path) > 0 {
				continue
			}
			wk.Goals++
		}
		if searches < maxSearches { // the goal was reached, or it was its own tile
			searches++
			w.newGoal(wk)
		}
	}
	w.feed()
	for i := range w.Workers {
		w.work(&w.Workers[i], &w.Houses[i])
	}
	w.Ticks++
	if w.FieldNotice != "" && w.Ticks >= w.fieldNoticeUntil {
		w.FieldNotice = ""
	}
	w.updateGoal()
}

// newGoal picks a random walkable goal and asks A* for a path to it.
func (w *World) newGoal(wk *Walker) {
	wk.Path, _ = w.path(wk.Tile, w.randomWalkable())
}
