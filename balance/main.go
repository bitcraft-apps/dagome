// Command balance lets scripted players play the same maps without graphics and
// prints how each of them did, so that a change can be compared before and after.
package main

import (
	"fmt"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/bitcraft-apps/dagome/sim"
)

const (
	maps  = 20                           // the seeds are 1 to maps
	ticks = 25 * 60 * sim.TicksPerSecond // how long each game lasts: 25 minutes at 1x
	turn  = sim.TicksPerSecond           // a player acts once in so many ticks, a second at normal speed
)

// player is a scripted player. He builds his houses in the order of jobs, each as
// soon as the stock can pay for it.
type player struct {
	name      string
	start     int // the tick of his first house
	wood      int // how much wood he wants in range of a woodcutter house
	jobs      []sim.HouseKind
	ringFirst bool // gives out the other jobs only when he can pay for the whole ring
}

const (
	cutter = sim.Woodcutter
	farmer = sim.Farmer
	duty   = sim.Duty
)

var players = []player{
	{name: "sensible", wood: 50, jobs: []sim.HouseKind{cutter, cutter, farmer, duty, farmer}},
	{name: "late", start: 5000, wood: 50, jobs: []sim.HouseKind{cutter, cutter, farmer, duty, farmer}},
	{name: "woodcutters", wood: 50, jobs: []sim.HouseKind{cutter, cutter, farmer, farmer}, ringFirst: true},
	{name: "fast", jobs: []sim.HouseKind{cutter, cutter, farmer, cutter, farmer, cutter, farmer, duty}},
}

func main() {
	fmt.Print(report(sim.NewWorld, maps, ticks))
}

// act lets p take one turn in w.
func (p player) act(w *sim.World) {
	if n := len(w.Houses); n < len(p.jobs) {
		if w.Stronghold.Logs >= sim.HouseCost {
			p.build(w, p.jobs[n])
		}
		return
	}
	if p.ringFirst && w.Houses[0].Kind == cutter && w.Stronghold.Logs >= w.PalisadeLeft()*sim.PalisadeCost+sim.HouseCost {
		give(w, 0, duty)
		give(w, 1, farmer)
	}
}

// build places a house on the tile nearest to the stronghold that the game accepts
// and, for a woodcutter, that has the wood p wants. It gives the house its job.
func (p player) build(w *sim.World, job sim.HouseKind) {
	for _, t := range nearest(w) {
		if job == cutter && woodNear(w.Map, t) < p.wood {
			continue
		}
		if w.PlaceHouse(t) == nil {
			give(w, len(w.Houses)-1, job)
			return
		}
	}
}

// give switches house i to job. A farmer also gets a field.
func give(w *sim.World, i int, job sim.HouseKind) {
	for w.Houses[i].Kind != job {
		w.SwitchJob(w.Houses[i].Tile)
	}
	if job != farmer {
		return
	}
	for _, t := range nearest(w) {
		if w.PlaceField(t) == nil {
			return
		}
	}
}

// nearest returns all tiles of the map, the ones nearest to the stronghold first.
func nearest(w *sim.World) []sim.Point {
	var tiles []sim.Point
	for i := range w.Map.Tiles {
		tiles = append(tiles, sim.Point{X: i % w.Map.W, Y: i / w.Map.W})
	}
	slices.SortStableFunc(tiles, func(a, b sim.Point) int {
		return distance(a, w.Stronghold.Tile) - distance(b, w.Stronghold.Tile)
	})
	return tiles
}

// woodNear returns the wood in range of a house at p.
func woodNear(m sim.Map, p sim.Point) (n int) {
	for i, wood := range m.Wood {
		if wood > 0 && distance(p, sim.Point{X: i % m.W, Y: i / m.W}) <= sim.WorkRange {
			n += wood
		}
	}
	return n
}

func distance(a, b sim.Point) int {
	return max(a.X-b.X, b.X-a.X) + max(a.Y-b.Y, b.Y-a.Y)
}

// result is how one game went.
type result struct {
	ring    int // the tick the ring was finished, 0 if it was not
	won     int // the tick the scenario goal was first met, 0 if it was not
	poor    int // the longest time in ticks without the logs for a house
	lastLog int // the tick a log last reached the stronghold, 0 when none did
	deadEnd bool
}

// play lets p play w for the given number of ticks.
func (p player) play(w *sim.World, ticks int) (r result) {
	poor := 0
	logs := totalLogs(w)
	for tick := range ticks {
		if tick >= p.start && tick%turn == 0 {
			p.act(w)
		}
		w.Tick()
		if n := totalLogs(w); n > logs {
			logs = n
			r.lastLog = tick + 1
		}
		if poor++; w.Stronghold.Logs >= sim.HouseCost {
			poor = 0
		}
		r.poor = max(r.poor, poor)
		if r.ring == 0 && w.PalisadeLeft() == 0 {
			r.ring = tick + 1
		}
		if r.won == 0 && w.Won() {
			r.won = tick + 1
		}
	}
	// No scripted player gets out of a dead end, so one look at the end is enough.
	r.deadEnd = w.DeadEnd()
	return r
}

// totalLogs returns the logs in stock, paid for houses, in the palisade and in
// the hands of a household on duty. A log delivered to the stronghold raises it
// by one, while paying for a house or a palisade tile leaves it unchanged.
func totalLogs(w *sim.World) int {
	n := w.Stronghold.Logs + len(w.Houses)*sim.HouseCost + len(w.Palisade)*sim.PalisadeCost
	for _, k := range w.Workers {
		if k.Carrying == sim.PalisadeLogs {
			n += sim.PalisadeCost
		}
	}
	return n
}

// clock formats ticks as minutes and seconds at 1x, rounded to the nearest second.
func clock(ticks int) string {
	s := (ticks + sim.TicksPerSecond/2) / sim.TicksPerSecond
	return fmt.Sprintf("%dm%02ds", s/60, s%60)
}

// report lets every player play the worlds of the seeds 1 to maps and returns a
// table with one line for each player.
func report(world func(seed uint64) *sim.World, maps, ticks int) string {
	var b strings.Builder
	fmt.Fprintf(&b, "seeds 1 to %d, %d ticks each (%s at 1x)\n\n", maps, ticks, clock(ticks))
	t := tabwriter.NewWriter(&b, 0, 0, 2, ' ', 0)
	fmt.Fprintf(t, "player\tring finished\tmedian ring time\tgoal won\tmedian win time\tlongest without %d logs\tdead ends (seeds)\n", sim.HouseCost)
	for _, p := range players {
		var rings, wins []int
		poor, dead := 0, "none"
		for seed := 1; seed <= maps; seed++ {
			r := p.play(world(uint64(seed)), ticks)
			if r.ring > 0 {
				rings = append(rings, r.ring)
			}
			if r.won > 0 {
				wins = append(wins, r.won)
			}
			poor = max(poor, r.poor)
			if r.deadEnd {
				dead = strings.TrimPrefix(fmt.Sprintf("%s %d", dead, seed), "none ")
			}
		}
		fmt.Fprintf(t, "%s\t%d%%\t%s\t%d%%\t%s\t%d ticks (%s)\t%s\n", p.name, 100*len(rings)/maps, median(rings),
			100*len(wins)/maps, median(wins), poor, clock(poor), dead)
	}
	t.Flush()
	return b.String()
}

// median returns the median of ticks in ticks and at 1x, or "-" when there are none.
func median(ticks []int) string {
	n := len(ticks)
	if n == 0 {
		return "-"
	}
	slices.Sort(ticks)
	m := (ticks[(n-1)/2] + ticks[n/2]) / 2
	return fmt.Sprintf("%d ticks (%s)", m, clock(m))
}
