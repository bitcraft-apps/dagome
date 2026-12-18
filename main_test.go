package main

import (
	"testing"

	"github.com/bitcraft-apps/dagome/sim"
)

func TestPlaceMessage(t *testing.T) {
	m, err := sim.Parse(`
~...
....
`)
	if err != nil {
		t.Fatal(err)
	}
	g := &game{w: &sim.World{Map: m, Stronghold: sim.Stronghold{Tile: sim.Point{X: 2, Y: 0}, Logs: sim.HouseCost}}}
	g.show(g.w.PlaceHouse(sim.Point{X: 0, Y: 0})) // water
	if g.msg == "" || g.msgLeft != msgFrames {
		t.Fatalf("after a refusal: message %q for %d frames, want an error for %d frames", g.msg, g.msgLeft, msgFrames)
	}
	g.show(g.w.PlaceHouse(sim.Point{X: 0, Y: 1}))
	if len(g.w.Houses) != 1 {
		t.Fatalf("%d houses, want 1", len(g.w.Houses))
	}
	if g.msgLeft != 0 {
		t.Errorf("after a placement: message %q for %d frames, want none", g.msg, g.msgLeft)
	}
}
