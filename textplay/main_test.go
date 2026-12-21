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
	const commands = "house 28 28\njob 28 28 woodcutter\nwait 5000\n"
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
	placed, rest, ok := strings.Cut(rest, "\n> job 28 28 woodcutter\n")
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
var dutyStall = fmt.Sprintf("needs %d logs in stock: %d for the next tile and %d kept for a house", sim.PalisadeCost+sim.HouseCost, sim.PalisadeCost, sim.HouseCost)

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
			// The second covers the first, who chops here.
			{HasTarget: true},
			{Path: []sim.Point{{X: 1, Y: 0}}, Carrying: sim.Log},
			{Tile: sim.Point{X: 6, Y: 3}, Carrying: sim.PalisadeLogs},
			{Tile: sim.Point{X: 4, Y: 0}},
		},
	}
	want := fmt.Sprintf(`Found the stronghold
households fed %d/%d
palisade incomplete
hold 0/%d
Finish the palisade
logs 6
grain 2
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
worker 0,0: carries a log
worker 4,0: carries nothing
worker 5,2: carries grain
worker 5,4: carries a log
worker 6,3: carries 2 logs
`, sim.GoalHouseholds, sim.GoalHouseholds, sim.GoalHoldTicks, stall, dutyStall)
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
	for range sim.EatTicks + sim.GoalHoldTicks {
		w.Tick()
	}
	if !w.Won() {
		t.Fatal("not won after the first meal and the hold time")
	}
	g := w.Goal()
	if !g.Won || g.Fed != sim.GoalHouseholds || g.Need != sim.GoalHouseholds || g.Hold != sim.GoalHoldTicks || !g.PalisadeComplete {
		t.Fatalf("goal = %+v, want a won goal with the full palisade and hold", g)
	}
	out := screen(w)
	for _, want := range []string{
		"Found the stronghold\n",
		fmt.Sprintf("households fed %d/%d\n", sim.GoalHouseholds, sim.GoalHouseholds),
		"palisade complete\n",
		fmt.Sprintf("hold %d/%d\n", sim.GoalHoldTicks, sim.GoalHoldTicks),
		"Goal met. Keep building\n",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("screen does not show %q:\n%s", want, out)
		}
	}
	for _, gone := range []string{"tick ", "goal: households fed", "hold 2000/2000 ticks", "the hold needs", "win:"} {
		if strings.Contains(out, gone) {
			t.Errorf("screen still shows the old goal text %q:\n%s", gone, out)
		}
	}
}

func TestHelp(t *testing.T) {
	for _, want := range []string{
		fmt.Sprintf("house for %d logs", sim.HouseCost),
		sim.FieldRule,
		"job X Y JOB", "none, woodcutter, farmer or duty",
		"duty builds the palisade and any house can take it",
		"select X Y",
		"n house with no job",
	} {
		if !strings.Contains(help, want) {
			t.Errorf("want %q in\n%s", want, help)
		}
	}
}

func TestSeedFlagUsage(t *testing.T) {
	const want = "the game window has no such flag and always plays map 1"
	if usage := flag.Lookup("seed").Usage; !strings.Contains(usage, want) {
		t.Errorf("want %q in %q", want, usage)
	}
}

func TestGrainZeroRecoveryOnScreen(t *testing.T) {
	w := &sim.World{
		Map: parse(t, `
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
	house := sim.Point{X: 4, Y: 4}
	if err := w.PlaceHouse(house); err != nil {
		t.Fatal(err)
	}
	if !w.SetJob(house, sim.Duty) {
		t.Fatal("switching the house to duty failed")
	}
	w.Select(house)
	out := run(w, fmt.Sprintf("wait %d", sim.EatTicks))
	for _, want := range []string{
		"grain 0 (no grain)\n",
		"1 household idle with no grain",
		"a hungry farmer household keeps working",
		"switching a house to farmer is free",
		"selected house 4,4: duty at the stronghold\nno grain",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("screen does not show %q:\n%s", want, out)
		}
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
	if !w.SetJob(sim.Point{X: 4, Y: 4}, sim.Farmer) {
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
		{"job 0 1 farmer", "no house stands here\n"},
		{"select 0 1", "no house, field, stronghold or palisade ring is here\n"},
		{"job", help},
		{"job 0 1", help},
		{"job 0 1 miner", help},
		{"select 0 1 farmer", help},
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
		{"job 0 1 woodcutter", "house 0,1: woodcutter\n"},
		{"job 0 1 farmer", "house 0,1: farmer, no free field left: place one; any farmer works any field\n"},
		{"field 0 2", "field 0,2: harvests left 3\n"},
		{"job 0 1 duty", "house 0,1: duty at the stronghold, " + dutyStall + "\n"},
		{"select 0 1", "selected house 0,1: duty at the stronghold\n" + dutyStall + "\n"},
		{"job 0 1 none", "house 0,1: no job\n"},
		{"select 0 2", "selected field 0,2: harvests left 3\n"},
		{"select 4 2", "selected stronghold\n0 of 12 palisade tiles raised\nduty builds the palisade"},
		{"select 3 3", "selected palisade tile 3,3: gate, not raised yet\n"},
	} {
		if got := run(w, tt.line); !strings.Contains(got, tt.want) {
			t.Errorf("%q prints\n%swant %q in it", tt.line, got, tt.want)
		}
	}
}
