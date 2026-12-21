package sim

import (
	"errors"
	"fmt"
	"iter"
	"slices"
)

// HouseKind tells what job the household of a house has.
type HouseKind uint8

const (
	NoJob HouseKind = iota
	Woodcutter
	Farmer
	Duty // stronghold duty: raises the palisade
)

func (k HouseKind) String() string {
	return [...]string{"no job", "woodcutter", "farmer", "duty at the stronghold"}[k]
}

// rule tells the player what a household with job k does.
func (k HouseKind) rule() string {
	switch k {
	case Woodcutter:
		return fmt.Sprintf("after each delivery a woodcutter chops the wood nearest the stronghold within %d tiles of his house; a chop takes %d ticks", WorkRange, ChopTicks)
	case Farmer:
		return FieldRule + "; " + hungryFarmerRule
	case Duty:
		return fmt.Sprintf("%s: the household takes %d logs from the stronghold for each palisade tile and raises it; a raised tile clears any forest on it and that wood is lost", DutyRule, PalisadeCost)
	}
	return "a household with no job waits until you give it one"
}

// HouseCost is how many logs a new house costs from the stronghold stock.
const HouseCost = 5

// House is a building that covers one tile.
type House struct {
	Kind   HouseKind
	Tile   Point
	Stall  string // why the house does no work: for example "no trees within 6 tiles" or "no grain"; empty when it works
	eat    int    // ticks since the last meal
	hungry bool   // true when the last meal found the granary empty
	unfed  bool   // true until the household has eaten its first meal
}

// Stuck reports whether h gets the sign on the map: it does no work or has no job. It
// has no Stall if its worker still brings in a load after it lost its job.
func (h House) Stuck() bool { return h.Stall != "" || h.Kind == NoJob }

// PlaceHouse adds a house with no job at p for HouseCost logs. It returns an error
// and adds nothing if p is not free grass, if the stronghold has fewer than
// HouseCost logs, or if paying would leave less than the price of another house
// while neither p nor any household on the map has HouseCost reachable wood in
// range.
func (w *World) PlaceHouse(p Point) error {
	if err := w.checkFree(p); err != nil {
		return err
	}
	if w.Stronghold.Logs < HouseCost {
		return fmt.Errorf("not enough logs: a house costs %d logs", HouseCost)
	}
	if w.Stronghold.Logs < 2*HouseCost && w.woodInRange(p) < HouseCost && !slices.ContainsFunc(w.Houses, func(h House) bool {
		return w.woodInRange(h.Tile) >= HouseCost
	}) {
		return fmt.Errorf("not enough wood: a house needs %d wood in range or %d logs in stock", HouseCost, 2*HouseCost)
	}
	w.Stronghold.Logs -= HouseCost
	w.Houses = append(w.Houses, House{Kind: NoJob, Tile: p, unfed: true})
	w.Workers = append(w.Workers, Worker{Tile: p})
	w.findWork(&w.Workers[len(w.Workers)-1], &w.Houses[len(w.Houses)-1])
	return nil
}

// checkFree returns an error if p is not free grass: outside the map, water,
// forest, under the stronghold or the palisade ring, or under a house or field.
func (w *World) checkFree(p Point) error {
	m := w.Map
	switch {
	case p.X < 0 || p.Y < 0 || p.X >= m.W || p.Y >= m.H:
		return fmt.Errorf("tile %d,%d is outside the map", p.X, p.Y)
	case m.Tiles[p.Y*m.W+p.X] == Water:
		return errors.New("cannot build on water")
	case m.Tiles[p.Y*m.W+p.X] == Forest:
		return errors.New("cannot build on forest")
	case w.Stronghold.covers(p):
		return errors.New("the stronghold stands here")
	case slices.Contains(w.palisadeRing(), p):
		return errors.New("the palisade ring goes here")
	}
	for _, h := range w.Houses {
		if h.Tile == p {
			return errors.New("a house stands here")
		}
	}
	for _, f := range w.Fields {
		if f.Tile == p {
			return errors.New("a field lies here")
		}
	}
	return nil
}

// houseAt returns the index of the house at p, or -1 if none stands there.
func (w *World) houseAt(p Point) int {
	return slices.IndexFunc(w.Houses, func(h House) bool { return h.Tile == p })
}

// Select selects the house, field, stronghold or palisade ring tile at p, so that
// Status describes it. It reports whether one is at p; if not, the selection stays.
func (w *World) Select(p Point) bool {
	if w.houseAt(p) < 0 && w.fieldAt(p) < 0 && w.selectedPalisade(p) == "" {
		return false
	}
	if w.Stronghold.covers(p) {
		p = w.Stronghold.Tile
	}
	w.Selected = &p
	return true
}

// SelectedHouse returns the selected house, or nil if none is selected.
func (w *World) SelectedHouse() *House {
	if w.Selected != nil {
		if i := w.houseAt(*w.Selected); i >= 0 {
			return &w.Houses[i]
		}
	}
	return nil
}

// SetJob gives the household of the house at p the job. A load on the way to the
// stronghold still gets there, and logs for the palisade go back to it. The job it
// already has changes nothing. It reports whether a house stands at p.
func (w *World) SetJob(p Point, job HouseKind) bool {
	i := w.houseAt(p)
	if i < 0 {
		return false
	}
	h, k := &w.Houses[i], &w.Workers[i]
	if h.Kind == job {
		return true
	}
	h.Kind = job
	if k.building() {
		k.Progress, k.HasTarget = 0, false
		w.haul(k, PalisadeLogs)
	}
	if k.Carrying == Nothing {
		k.Progress = 0
		w.findWork(k, h)
	} else if h.Kind == Farmer {
		h.Stall = ""
	}
	return true
}

// ChopTicks is how many ticks a woodcutter needs to chop one wood.
const ChopTicks = 480

// WorkRange is how far (Manhattan) from his house a woodcutter goes to chop.
const WorkRange = 6

// Ware is what a worker carries.
type Ware uint8

const (
	Nothing Ware = iota
	Log
	Grain
	PalisadeLogs // the PalisadeCost logs for one palisade tile
)

// Worker is the one who works for a house. A woodcutter or farmer walks to the
// nearest forest tile in range or to the nearest free field, chops one wood or
// brings in one harvest, and carries it to the stronghold. One on stronghold
// duty takes logs from the stronghold and raises the palisade with them.
type Worker struct {
	Tile      Point
	Path      []Point // tiles still to walk; Path[0] is the next tile
	Progress  int     // ticks spent on the way from Tile to Path[0]
	Target    Point   // the tile he walks to or works on: forest, field, palisade or the stronghold
	HasTarget bool    // false when he has no work
	Work      int     // ticks spent on the current wood, harvest or palisade tile
	Carrying  Ware    // what he carries to the stronghold, or from it to the palisade
}

// Working reports whether k stands on his target tile and works on it.
func (k Worker) Working() bool {
	return k.Carrying == Nothing && k.HasTarget && len(k.Path) == 0 && k.Tile == k.Target
}

// activity returns what this woodcutter does now: walking to wood, chopping or
// carrying a log. It returns "" when he has no work or finishes another job's load.
func (k Worker) activity() string {
	switch {
	case k.Carrying == Log:
		return "carrying a log"
	case k.Carrying != Nothing:
		return ""
	case !k.HasTarget:
		return ""
	case len(k.Path) > 0:
		return "walking to wood"
	case k.Working():
		return "chopping"
	}
	return ""
}

// work moves k, the worker of house h, one tick forward: walk, put a load
// down at the stronghold, chop, farm or build, or look for work.
func (w *World) work(k *Worker, h *House) {
	if h.Kind != Farmer && h.hungry {
		h.Stall = "no grain"
		if k.Carrying == Nothing || len(k.Path) == 0 {
			return
		}
		// A load already on the way still gets there.
	}
	m := w.Map
	switch i := k.Target.Y*m.W + k.Target.X; {
	case len(k.Path) > 0:
		if k.Progress++; k.Progress == TicksPerTile {
			k.Tile, k.Path, k.Progress = k.Path[0], k.Path[1:], 0
			if k.Carrying != Nothing && len(k.Path) == 0 && !k.building() { // the path ends at the stronghold
				w.unload(k)
				if h.Kind == Farmer || !h.hungry {
					w.findWork(k, h)
				}
			}
		}
	case h.Kind == Farmer:
		w.farm(k, h)
	case h.Kind == Duty:
		w.build(k, h)
	case h.Kind == NoJob:
		w.findWork(k, h)
	case k.Working() && m.Wood[i] > 0: // another woodcutter may have cleared it
		if k.Work++; k.Work < ChopTicks {
			return
		}
		k.Work = 0
		if m.Wood[i]--; m.Wood[i] == 0 {
			m.Tiles[i] = Grass
		}
		w.haul(k, Log)
	default:
		w.findWork(k, h)
	}
}

// haul sends k to the stronghold with a load. If no way leads there he loses it:
// water next to the ring can cut the gate or a wall tile off. The game map
// has no such spot.
func (w *World) haul(k *Worker, load Ware) {
	var ok bool
	if k.Path, ok = w.path(k.Tile, w.Stronghold.Tile); !ok {
		load = Nothing
	}
	k.Carrying = load
	if len(k.Path) == 0 { // he stands there already
		w.unload(k)
	}
}

// unload puts the load of k into the stronghold.
func (w *World) unload(k *Worker) {
	switch k.Carrying {
	case Log:
		w.Stronghold.Logs++
	case PalisadeLogs:
		w.Stronghold.Logs += PalisadeCost
	case Grain:
		w.Stronghold.Grain += HarvestGrain
	}
	k.Carrying = Nothing
}

// findWork sends k to the next forest tile or field for the job of house h, or to
// the stronghold for palisade logs. With no work he walks home and h stalls with the reason.
func (w *World) findWork(k *Worker, h *House) {
	k.Path, k.Work, h.Stall = nil, 0, ""
	var stall string
	switch h.Kind {
	case NoJob:
		stall = "no job"
		k.Target, k.HasTarget = Point{}, false
	case Farmer:
		stall = noFreeField
		k.Target, k.HasTarget = w.nearestField(h, k)
	case Duty:
		_, stall = w.nextWall()
		k.Target, k.HasTarget = w.Stronghold.Tile, stall == ""
	default:
		unit := "tiles"
		if WorkRange == 1 {
			unit = "tile"
		}
		stall = fmt.Sprintf("no trees within %d %s", WorkRange, unit)
		k.Target, k.HasTarget = w.nearestTree(k, h)
	}
	if k.HasTarget {
		if k.Path, k.HasTarget = w.path(k.Tile, k.Target); k.HasTarget {
			return
		}
		// Generate floods cut-off land, so only a hand-made map, or water
		// next to the closed palisade, gets here.
	}
	h.Stall = stall
	if k.Tile != h.Tile {
		k.Path, _ = w.path(k.Tile, h.Tile)
	}
}

// tilesInRange returns the map tiles within WorkRange of p, row by row.
func (m Map) tilesInRange(p Point) iter.Seq[Point] {
	return func(yield func(Point) bool) {
		for y := max(p.Y-WorkRange, 0); y <= min(p.Y+WorkRange, m.H-1); y++ {
			r := WorkRange - abs(y-p.Y)
			for x := max(p.X-r, 0); x <= min(p.X+r, m.W-1); x++ {
				if !yield(Point{x, y}) {
					return
				}
			}
		}
	}
}

// woodInRange returns how much wood stands on tiles within WorkRange of p that
// a walker can reach from p.
func (w *World) woodInRange(p Point) int {
	m := w.Map
	total := 0
	for q := range m.tilesInRange(p) {
		if wood := m.Wood[q.Y*m.W+q.X]; wood > 0 {
			if _, ok := w.path(p, q); ok {
				total += wood
			}
		}
	}
	return total
}

// DeadEnd reports whether the stronghold can never get a log again: no household
// carries one or has wood in range, whatever its job is now, and no house that the
// stock can pay for would have wood in range. Palisade logs on the way count as
// stock, because a job switch returns them. A field counts as no place for a house,
// even though it turns back to grass one day.
func (w *World) DeadEnd() bool {
	logs := w.Stronghold.Logs
	for i, h := range w.Houses {
		if w.Workers[i].Carrying == Log || w.woodInRange(h.Tile) > 0 {
			return false
		}
		if w.Workers[i].Carrying == PalisadeLogs {
			logs += PalisadeCost
		}
	}
	if logs < HouseCost {
		return true
	}
	need := HouseCost // as in PlaceHouse
	if logs >= 2*HouseCost {
		need = 1
	}
	for y := range w.Map.H {
		for x := range w.Map.W {
			if p := (Point{x, y}); w.checkFree(p) == nil && w.woodInRange(p) >= need {
				return false
			}
		}
	}
	return true
}

// nearestTree returns the forest tile with wood nearest to k within WorkRange of
// house h. On a tie the lowest Y, then the lowest X wins.
func (w *World) nearestTree(k *Worker, h *House) (tree Point, ok bool) {
	m := w.Map
	for p := range m.tilesInRange(h.Tile) {
		if m.Wood[p.Y*m.W+p.X] > 0 && (!ok || manhattan(k.Tile, p) < manhattan(k.Tile, tree)) {
			tree, ok = p, true
		}
	}
	return tree, ok
}
