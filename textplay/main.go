// Command textplay plays the game through text commands, without a window. It
// shows no more than the game window does; the rules live in package sim.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/bitcraft-apps/dagome/command"
	"github.com/bitcraft-apps/dagome/sim"
)

var help = fmt.Sprintf(`commands:
  house X Y  build a house for %d logs
  field X Y  place a field
  job X Y    cycle the job of the house: no job, woodcutter, farmer, stronghold duty, no job
  wait N     let N ticks pass
map: . grass, F forest, ~ water, S stronghold, # palisade, G gate,
     w woodcutter house, f farmer house, d house on duty at the stronghold,
     n house with no job, = field
woodcutters: after each delivery a woodcutter chops the wood nearest the stronghold within %d tiles of his house
fields: each farmer works one placed field; worn-out fields renew automatically
`, sim.HouseCost, sim.WorkRange)

var terrain = map[sim.Terrain]byte{sim.Grass: '.', sim.Forest: 'F', sim.Water: '~'}

var jobs = map[sim.HouseKind]string{sim.NoJob: "no job", sim.Woodcutter: "woodcutter", sim.Farmer: "farmer", sim.Duty: "duty at the stronghold"}

var loads = map[sim.Ware]string{sim.Nothing: "nothing", sim.Log: "a log", sim.Grain: "grain", sim.PalisadeLogs: "2 logs"}

var seed = flag.Uint64("seed", 1, "the seed of the map; the game window has no such flag and always plays map 1")

func main() {
	flag.Parse()
	if err := play(sim.NewWorld(*seed), os.Stdin, os.Stdout); err != nil {
		log.Fatal(err)
	}
}

// play runs the commands from in, one per line, and prints each one with its answer.
func play(w *sim.World, in io.Reader, out io.Writer) error {
	fmt.Fprint(out, help, screen(w))
	lines := bufio.NewScanner(in)
	for lines.Scan() {
		fmt.Fprintf(out, "\n> %s\n%s", lines.Text(), run(w, lines.Text()))
	}
	return lines.Err()
}

// run carries out one command and returns the screen after it, the reason for a
// refusal, or the list of commands if it does not know the command.
func run(w *sim.World, line string) string {
	switch err := command.Run(w, line); err {
	case nil:
		return screen(w)
	case command.ErrUnknown:
		return help
	default:
		return err.Error() + "\n"
	}
}

// screen returns what the game window draws, as text.
func screen(w *sim.World) string {
	var b strings.Builder
	b.WriteString(w.Status())
	b.WriteByte('\n')
	drawMap(&b, w)
	for _, f := range w.Fields {
		fmt.Fprintf(&b, "field %d,%d: harvests left %d\n", f.Tile.X, f.Tile.Y, f.Harvests)
	}
	for _, h := range w.Houses {
		name := jobs[h.Kind]
		fmt.Fprintf(&b, "house %d,%d: %s", h.Tile.X, h.Tile.Y, name)
		if h.Stall != "" && h.Stall != name {
			fmt.Fprintf(&b, ", %s", h.Stall)
		}
		b.WriteByte('\n')
	}
	for _, line := range workers(w) {
		b.WriteString(line)
	}
	return b.String()
}

// drawMap writes the map with the column numbers above it, tens over ones, and
// the row number before each row.
func drawMap(b *strings.Builder, w *sim.World) {
	m := w.Map
	tiles := make([]byte, len(m.Tiles))
	for i, t := range m.Tiles {
		tiles[i] = terrain[t]
	}
	set := func(p sim.Point, c byte) { tiles[p.Y*m.W+p.X] = c }
	for y := range sim.StrongholdSize {
		for x := range sim.StrongholdSize {
			set(sim.Point{X: w.Stronghold.Tile.X + x, Y: w.Stronghold.Tile.Y + y}, 'S')
		}
	}
	gate := w.Stronghold.Gate()
	for _, p := range w.Palisade {
		if slices.Contains(gate, p) {
			set(p, 'G')
		} else {
			set(p, '#')
		}
	}
	for _, f := range w.Fields {
		set(f.Tile, '=')
	}
	for _, h := range w.Houses {
		set(h.Tile, jobs[h.Kind][0])
	}
	tens, ones := "   ", "   "
	for x := range m.W {
		tens += strconv.Itoa(x / 10)
		ones += strconv.Itoa(x % 10)
	}
	fmt.Fprintf(b, "%s\n%s\n", tens, ones)
	for y := range m.H {
		fmt.Fprintf(b, "%2d %s\n", y, tiles[y*m.W:(y+1)*m.W])
	}
}

// workers returns one line for each worker, and one for the wood left on each
// tile where a woodcutter chops. The window draws all workers alike, so the lines
// are sorted, not in the order of the houses, which would tell who lives where.
// Of workers drawn in exactly the same spot only the last one shows; the wood
// left is drawn above the tile, so no worker on the tile hides it.
func workers(w *sim.World) []string {
	spots := map[sim.Point]string{} // by the drawn position, in steps of 1/TicksPerTile tile
	wood := map[sim.Point]int{}
	for i, k := range w.Workers {
		spot := sim.Point{X: k.Tile.X * sim.TicksPerTile, Y: k.Tile.Y * sim.TicksPerTile}
		if len(k.Path) > 0 {
			spot.X += k.Progress * (k.Path[0].X - k.Tile.X)
			spot.Y += k.Progress * (k.Path[0].Y - k.Tile.Y)
		}
		spots[spot] = fmt.Sprintf("worker %d,%d: carries %s\n", k.Tile.X, k.Tile.Y, loads[k.Carrying])
		if k.Working() && w.Houses[i].Kind == sim.Woodcutter {
			wood[k.Tile] = w.Map.Wood[k.Tile.Y*w.Map.W+k.Tile.X]
		}
	}
	lines := slices.Collect(maps.Values(spots))
	for p, n := range wood {
		lines = append(lines, fmt.Sprintf("wood left at %d,%d: %d\n", p.X, p.Y, n))
	}
	slices.Sort(lines)
	return lines
}
