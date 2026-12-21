package main

import (
	"flag"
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

// dutyStall is what a house on duty shows when the stronghold has too few logs.
var dutyStall = fmt.Sprintf("needs %d logs in stock: %d kept for a house", sim.PalisadeCost+sim.HouseCost, sim.HouseCost)

func TestScreen(t *testing.T) {
	stall := fmt.Sprintf("no trees within %d tiles", sim.WorkRange)
	w := &sim.World{
		Map: parse(t, `
F.......
........
........
........
.......~
`),
		Stronghold: sim.Stronghold{Tile: sim.Point{X: 3, Y: 1}, Logs: 6, Grain: 2},
		Palisade:   []sim.Point{{X: 2, Y: 0}, {X: 3, Y: 3}},
		Fields:     []sim.Field{{Tile: sim.Point{X: 6, Y: 0}, Harvests: 2}},
		Houses: []sim.House{
			{Kind: sim.Woodcutter, Tile: sim.Point{X: 0, Y: 4}, Stall: stall},
			{Kind: sim.Farmer, Tile: sim.Point{X: 7, Y: 2}},
			{Kind: sim.Woodcutter, Tile: sim.Point{X: 0, Y: 2}},
			{Kind: sim.Woodcutter, Tile: sim.Point{X: 1, Y: 2}},
			{Kind: sim.Duty, Tile: sim.Point{X: 7, Y: 3}, Stall: dutyStall},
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
	want := fmt.Sprintf(`logs 6
grain 2
each household eats 1 grain every %d ticks
palisade 2/12 tiles, 2 logs each
tick 0
goal: households fed 6 (need %d), hold 0/%d ticks
the hold waits for the full palisade
   00000000
   01234567
 0 F.#.n.=.
 1 ...SS...
 2 ww.SS..f
 3 ...G...d
 4 w......~
field 6,0: harvests left 2
house 0,4: woodcutter, %s
house 7,2: farmer
house 0,2: woodcutter
house 1,2: woodcutter
house 7,3: duty at the stronghold, %s
house 4,0: no job
wood left at 0,0: 5
worker 0,0: carries a log
worker 4,0: carries nothing
worker 5,2: carries grain
worker 5,4: carries a log
worker 6,3: carries 2 logs
`, sim.EatTicks, sim.GoalHouseholds, sim.GoalHoldTicks, stall, dutyStall)
	if got := screen(w); got != want {
		t.Errorf("screen is\n%swant\n%s", got, want)
	}
}

func TestWinStatus(t *testing.T) {
	w := sim.NewWorld(1)
	w.Stronghold.Logs = 100
	w.Stronghold.Grain = 10000
	for _, p := range []sim.Point{{X: 29, Y: 31}, {X: 28, Y: 29}, {X: 34, Y: 32}, {X: 34, Y: 36}} {
		if err := w.PlaceHouse(p); err != nil {
			t.Fatalf("placing a house at %v: %v", p, err)
		}
	}
	s := w.Stronghold
	for y := s.Tile.Y - 1; y <= s.Tile.Y+sim.StrongholdSize; y++ {
		for x := s.Tile.X - 1; x <= s.Tile.X+sim.StrongholdSize; x++ {
			inside := x >= s.Tile.X && x < s.Tile.X+sim.StrongholdSize &&
				y >= s.Tile.Y && y < s.Tile.Y+sim.StrongholdSize
			if p := (sim.Point{X: x, Y: y}); !inside && w.Map.Walkable(p) {
				w.Palisade = append(w.Palisade, p)
			}
		}
	}
	for range sim.GoalHoldTicks {
		w.Tick()
	}
	if !w.Won() {
		t.Fatal("not won after the hold time")
	}
	out := screen(w)
	for _, want := range []string{
		fmt.Sprintf("tick %d", sim.GoalHoldTicks),
		fmt.Sprintf("households fed %d (need %d)", sim.GoalHouseholds, sim.GoalHouseholds),
		fmt.Sprintf("hold %d/%d ticks", sim.GoalHoldTicks, sim.GoalHoldTicks),
		"win:",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("screen does not show %q:\n%s", want, out)
		}
	}
}

func TestJobHelp(t *testing.T) {
	const cycle = "no job, woodcutter, farmer, stronghold duty, no job"
	for _, line := range strings.Split(help, "\n") {
		if strings.Contains(line, "job X Y") {
			if !strings.Contains(line, cycle) {
				t.Errorf("job help %q does not give the cycle order %q", line, cycle)
			}
			return
		}
	}
	t.Fatal("help has no job line")
}

func TestHelp(t *testing.T) {
	for _, want := range []string{
		fmt.Sprintf("house for %d logs", sim.HouseCost),
		"no job, woodcutter, farmer, stronghold duty",
		"n house with no job",
		"each farmer works one placed field; worn-out fields renew automatically",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("want %q in\n%s", want, help)
		}
	}
}

func TestWoodcutterHelp(t *testing.T) {
	want := fmt.Sprintf("after each delivery a woodcutter chops the wood nearest the stronghold within %d tiles of his house", sim.WorkRange)
	if !strings.Contains(help, want) {
		t.Errorf("want %q in\n%s", want, help)
	}
}

func TestSeedFlagUsage(t *testing.T) {
	const want = "the game window has no such flag and always plays map 1"
	if usage := flag.Lookup("seed").Usage; !strings.Contains(usage, want) {
		t.Errorf("want %q in %q", want, usage)
	}
}

func TestFieldRenewalNotice(t *testing.T) {
	w := &sim.World{
		Map: parse(t, `
............
............
............
............
............
............
............
............
............
............
............
............
`),
		Stronghold: sim.Stronghold{Tile: sim.Point{X: 0, Y: 0}, Logs: 2 * sim.HouseCost},
	}
	worn := sim.Point{X: 6, Y: 4}
	if err := w.PlaceHouse(sim.Point{X: 4, Y: 4}); err != nil {
		t.Fatal(err)
	}
	if err := w.PlaceField(worn); err != nil {
		t.Fatal(err)
	}
	if !w.SwitchJob(sim.Point{X: 4, Y: 4}) || !w.SwitchJob(sim.Point{X: 4, Y: 4}) {
		t.Fatal("switching the house to farming failed")
	}
	out := run(w, "wait 10000")
	if len(w.Fields) != 1 || w.Fields[0].Tile == worn {
		t.Fatalf("fields %v after the wait, want one renewed field not at %v", w.Fields, worn)
	}
	renewed := w.Fields[0].Tile
	for _, want := range []string{
		fmt.Sprintf("field %d,%d wore out", worn.X, worn.Y),
		fmt.Sprintf("new field tilled at %d,%d", renewed.X, renewed.Y),
	} {
		if !strings.Contains(out, want) {
			t.Errorf("screen after the wait does not show %q:\n%s", want, out)
		}
	}
	out = run(w, fmt.Sprintf("wait %d", sim.FieldNoticeTicks))
	if strings.Contains(out, "wore out") || w.FieldNotice != "" {
		t.Errorf("screen still shows the renewal notice after %d ticks:\n%s", sim.FieldNoticeTicks, out)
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
		{"job 0 1", "house 0,1: farmer, no free field left: place one; any farmer works any field\n"},
		{"field 0 2", "field 0,2: harvests left 3\n"},
		{"job 0 1", "house 0,1: duty at the stronghold, " + dutyStall + "\n"},
		{"job 0 1", "house 0,1: no job\n"},
	} {
		if got := run(w, tt.line); !strings.Contains(got, tt.want) {
			t.Errorf("%q prints\n%swant %q in it", tt.line, got, tt.want)
		}
	}
}
