package main

import (
	"fmt"
	"strings"
	"testing"

	"github.com/bitcraft-apps/dagome/sim"
)

func TestPlaceMessage(t *testing.T) {
	m, err := sim.Parse(`
~.........
.F........
`)
	if err != nil {
		t.Fatal(err)
	}
	g := &game{w: &sim.World{Map: m, Stronghold: sim.Stronghold{Tile: sim.Point{X: 2, Y: 0}, Logs: sim.HouseCost}}}
	g.show(g.w.PlaceHouse(sim.Point{X: 0, Y: 0})) // water
	if g.msg == "" || g.msgLeft != msgFrames {
		t.Fatalf("after a refusal: message %q for %d frames, want an error for %d frames", g.msg, g.msgLeft, msgFrames)
	}
	g.show(g.w.PlaceHouse(sim.Point{X: 9, Y: 0})) // too little wood in range
	want := fmt.Sprintf("not enough wood: a house needs %d wood in range or %d logs in stock", sim.HouseCost, 2*sim.HouseCost)
	if g.msg != want || g.msgLeft != msgFrames {
		t.Errorf("after a wood refusal: message %q for %d frames, want %q for %d frames", g.msg, g.msgLeft, want, msgFrames)
	}
	if len(g.w.Houses) != 0 {
		t.Fatalf("%d houses after a wood refusal, want 0", len(g.w.Houses))
	}
	g.show(g.w.PlaceHouse(sim.Point{X: 0, Y: 1}))
	if len(g.w.Houses) != 1 {
		t.Fatalf("%d houses, want 1", len(g.w.Houses))
	}
	if g.msgLeft != 0 {
		t.Errorf("after a placement: message %q for %d frames, want none", g.msg, g.msgLeft)
	}
}

func TestControls(t *testing.T) {
	for _, want := range []string{
		"left click", "right click", "Space", "1, 2, 3",
		"no job, woodcutter, farmer, stronghold duty, no job",
		"each farmer works one placed field; worn-out fields renew automatically",
		fmt.Sprintf("house for %d logs", sim.HouseCost),
	} {
		if !strings.Contains(controls, want) {
			t.Errorf("want %q in\n%s", want, controls)
		}
	}
}

func TestWoodcutterHelp(t *testing.T) {
	want := fmt.Sprintf("after each delivery a woodcutter chops the wood nearest the stronghold within %d tiles of his house", sim.WorkRange)
	if !strings.Contains(controls, want) {
		t.Errorf("want %q in\n%s", want, controls)
	}
}

func TestPlay(t *testing.T) {
	g := &game{w: sim.NewWorld(1)}
	if err := g.play(strings.NewReader("house 34 35\njob 34 35\nwait 5000\nhouse 35 35\njob 35 35\njob 35 35\nfield 33 35\nhouse 33 34\njob 33 34\njob 33 34\njob 33 34\nwait 80000\n")); err != nil {
		t.Fatal(err)
	}
	if got := g.w.PalisadeStatus(); !strings.HasPrefix(got, "palisade 12/12 ") || g.w.Stronghold.Logs != 21 {
		t.Errorf("%s and %d logs, want the full ring and 21 logs", got, g.w.Stronghold.Logs)
	}
	if err := g.play(strings.NewReader("house 99 99\n")); err != nil || g.msgLeft == 0 {
		t.Errorf("a refused house gives error %v and message %q for %d frames, want only a message", err, g.msg, g.msgLeft)
	}
	for _, line := range []string{"dig 1 1", "job 0 0"} {
		if err := g.play(strings.NewReader(line)); err == nil {
			t.Errorf("%q gives no error", line)
		}
	}
}

func TestWindowShowsWinStatus(t *testing.T) {
	g := &game{w: sim.NewWorld(1)}
	const script = "house 34 35\njob 34 35\nwait 5000\nhouse 35 35\njob 35 35\njob 35 35\nfield 33 35\nhouse 33 34\njob 33 34\njob 33 34\njob 33 34\nwait 80000\nhouse 34 36\njob 34 36\njob 34 36\nfield 33 36\nwait 20000\n"
	if err := g.play(strings.NewReader(script)); err != nil {
		t.Fatal(err)
	}
	if !g.w.Won() {
		t.Fatal("the window script did not reach the win")
	}
	status := g.w.Status()
	for _, want := range []string{
		"tick 105000",
		fmt.Sprintf("each household eats 1 grain every %d ticks", sim.EatTicks),
		fmt.Sprintf("households fed %d (need %d)", sim.GoalHouseholds, sim.GoalHouseholds),
		fmt.Sprintf("hold %d/%d ticks", sim.GoalHoldTicks, sim.GoalHoldTicks),
		"win:",
	} {
		if !strings.Contains(status, want) {
			t.Errorf("window status does not show %q:\n%s", want, status)
		}
	}
}
