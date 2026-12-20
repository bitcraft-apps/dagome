package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bitcraft-apps/dagome/sim"
)

func parse(t *testing.T, s string) sim.Map {
	t.Helper()
	m, err := sim.Parse(s)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

func TestTextPlay(t *testing.T) {
	const commands = "house 28 28\njob 28 28\nwait 5000\n"
	texts := [2]string{}
	for i := range texts {
		var out strings.Builder
		if err := play(sim.NewWorld(1), strings.NewReader(commands), &out); err != nil {
			t.Fatal(err)
		}
		texts[i] = out.String()
	}
	if texts[0] != texts[1] {
		t.Error("the same commands with the same seed print different texts")
	}
	start, rest, _ := strings.Cut(texts[0], "\n> house 28 28\n")
	placed, rest, ok := strings.Cut(rest, "\n> job 28 28\n")
	if !ok {
		t.Fatalf("the text does not repeat the commands:\n%s", texts[0])
	}
	cutter, waited, ok := strings.Cut(rest, "\n> wait 5000\n")
	if !ok {
		t.Fatalf("the text does not repeat the commands:\n%s", texts[0])
	}
	for _, s := range []struct{ name, text, want string }{
		{"start", start, "logs 10\n"},
		{"after the house", placed, "house 28,28: no job\n"},
		{"after the job", cutter, "house 28,28: woodcutter\n"},
		{"after the wait", waited, "logs 10\n"},
	} {
		if !strings.Contains(s.text, s.want) {
			t.Errorf("%s: want %q in\n%s", s.name, s.want, s.text)
		}
	}
}

func TestScreen(t *testing.T) {
	w := &sim.World{
		Map: parse(t, `
F.......
........
........
........
.......~
`),
		Stronghold: sim.Stronghold{Tile: sim.Point{X: 3, Y: 1}, Logs: 7, Grain: 2},
		Palisade:   []sim.Point{{X: 2, Y: 0}, {X: 3, Y: 3}},
		Fields:     []sim.Field{{Tile: sim.Point{X: 6, Y: 0}, Harvests: 2}},
		Houses: []sim.House{
			{Kind: sim.Woodcutter, Tile: sim.Point{X: 0, Y: 4}, Stall: "no trees"},
			{Kind: sim.Farmer, Tile: sim.Point{X: 7, Y: 2}},
			{Kind: sim.Woodcutter, Tile: sim.Point{X: 0, Y: 2}},
			{Kind: sim.Woodcutter, Tile: sim.Point{X: 1, Y: 2}},
			{Kind: sim.Duty, Tile: sim.Point{X: 7, Y: 3}, Stall: "no logs"},
			{Kind: sim.NoJob, Tile: sim.Point{X: 4, Y: 0}, Stall: "no job"},
		},
		Workers: []sim.Worker{
			{Tile: sim.Point{X: 5, Y: 4}, Carrying: sim.Log},
			{Tile: sim.Point{X: 5, Y: 2}, Carrying: sim.Grain},
			// The second covers the first, but not the wood left on the tile.
			{HasTarget: true},
			{Path: []sim.Point{{X: 1, Y: 0}}, Carrying: sim.Log},
			{Tile: sim.Point{X: 6, Y: 3}, Carrying: sim.PalisadeLogs},
			{Tile: sim.Point{X: 4, Y: 0}},
		},
	}
	const want = `logs 7
grain 2
palisade 2/12 tiles, 2 logs each
   00000000
   01234567
 0 F.#.n.=.
 1 ...SS...
 2 ww.SS..f
 3 ...G...d
 4 w......~
field 6,0: harvests left 2
house 0,4: woodcutter, no trees
house 7,2: farmer
house 0,2: woodcutter
house 1,2: woodcutter
house 7,3: duty at the stronghold, no logs
house 4,0: no job
wood left at 0,0: 5
worker 0,0: carries a log
worker 4,0: carries nothing
worker 5,2: carries grain
worker 5,4: carries a log
worker 6,3: carries 2 logs
`
	if got := screen(w); got != want {
		t.Errorf("screen is\n%swant\n%s", got, want)
	}
}

func TestHelp(t *testing.T) {
	for _, want := range []string{
		fmt.Sprintf("house for %d logs", sim.HouseCost),
		"no job, woodcutter, farmer, stronghold duty",
		"n house with no job",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("want %q in\n%s", want, help)
		}
	}
}

func TestRun(t *testing.T) {
	w := &sim.World{
		Map: parse(t, `
F......
.......
......~
.......
`),
		Stronghold: sim.Stronghold{Tile: sim.Point{X: 3, Y: 1}, Logs: sim.HouseCost},
	}
	before := screen(w)
	for _, tt := range []struct{ line, want string }{
		{"house 6 2", "cannot build on water\n"},
		{"field 0 0", "cannot build on forest\n"},
		{"field 9 9", "tile 9,9 is outside the map\n"},
		{"job 0 1", "no house stands here\n"},
		{"", help},
		{"dig 1 1", help},
		{"house 1", help},
		{"house a b", help},
		{"wait 0", help},
	} {
		if got := run(w, tt.line); got != tt.want {
			t.Errorf("%q prints %q, want %q", tt.line, got, tt.want)
		}
	}
	if got := screen(w); got != before {
		t.Errorf("refused commands changed the screen to\n%s", got)
	}
	for _, tt := range []struct{ line, want string }{
		{"house 0 1", "house 0,1: no job\n"},
		{"house 0 2", "not enough logs: a house costs 5 logs\n"},
		{"job 0 1", "house 0,1: woodcutter\n"},
		{"job 0 1", "house 0,1: farmer, no field\n"},
		{"field 0 2", "field 0,2: harvests left 3\n"},
		{"job 0 1", "house 0,1: duty at the stronghold, no logs\n"},
		{"job 0 1", "house 0,1: no job\n"},
	} {
		if got := run(w, tt.line); !strings.Contains(got, tt.want) {
			t.Errorf("%q prints\n%swant %q in it", tt.line, got, tt.want)
		}
	}
}
