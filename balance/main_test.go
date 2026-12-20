package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/bitcraft-apps/dagome/sim"
)

func TestBalanceReport(t *testing.T) {
	const barren = 2 // the seed of the map without forest
	world := func(seed uint64) *sim.World {
		w := sim.NewWorld(seed)
		if seed == barren {
			for i, tile := range w.Map.Tiles {
				if tile == sim.Forest {
					w.Map.Tiles[i], w.Map.Wood[i] = sim.Grass, 0
				}
			}
		}
		return w
	}
	got := report(world, 3, 4000)
	if again := report(world, 3, 4000); again != got {
		t.Errorf("the same maps and players give\n%sand then\n%s", got, again)
	}
	_, table, _ := strings.Cut(got, "\n\n")
	rows := strings.Split(strings.TrimSpace(table), "\n")
	if len(rows) != 1+len(players) {
		t.Fatalf("want a header and one line for each player in\n%s", got)
	}
	for _, column := range []string{"ring finished", "median tick", "longest without 5 logs", "dead ends (seeds)"} {
		if !strings.Contains(rows[0], column) {
			t.Errorf("want the column %q in\n%s", column, got)
		}
	}
	for i, row := range rows[1:] {
		a, b := players[i].play(world(1), 4000), players[i].play(world(3), 4000)
		median := "-"
		if a.ring > 0 && b.ring > 0 {
			median = fmt.Sprint((a.ring + b.ring) / 2)
		} else if ring := max(a.ring, b.ring); ring > 0 {
			median = fmt.Sprint(ring)
		}
		poor := max(a.poor, b.poor, players[i].play(world(barren), 4000).poor)
		if f := strings.Fields(row); f[2] != median || f[3] != fmt.Sprint(poor) {
			t.Errorf("want the median %s and the longest time %d in %q", median, poor, row)
		}
		if _, dead, _ := strings.Cut(row, " ticks"); strings.TrimSpace(dead) != "2" {
			t.Errorf("want seed %d as the only dead end in %q", barren, row)
		}
	}
	// He finishes the ring on both maps with forest. The late player has not started yet.
	for i, share := range []string{"66%", "0%"} {
		if f := strings.Fields(rows[1+i]); f[0] != players[i].name || f[1] != share {
			t.Errorf("want %s with %s of the rings finished, got %q", players[i].name, share, rows[1+i])
		}
	}
}

func TestPlayers(t *testing.T) {
	for _, p := range players {
		w := sim.NewWorld(1)
		r := p.play(w, ticks)
		if !slices.ContainsFunc(w.Houses, func(h sim.House) bool { return h.Kind == sim.Duty }) {
			t.Errorf("%s: no household is on stronghold duty", p.name)
		}
		if r.ring <= p.start {
			t.Errorf("%s: the ring was finished at tick %d, want it after tick %d", p.name, r.ring, p.start)
		}
	}
}

// deadEndError says which player hit a dead end on which seed, and when his last
// log arrived, so that the game can be replayed.
func deadEndError(p player, seed int, r result) error {
	if !r.deadEnd {
		return nil
	}
	return fmt.Errorf("%s hits a dead end on seed %d; his last log was at tick %d", p.name, seed, r.lastLog)
}

func TestNoDeadEnds(t *testing.T) {
	for _, p := range players {
		for seed := 1; seed <= maps; seed++ {
			r := p.play(sim.NewWorld(uint64(seed)), ticks)
			if err := deadEndError(p, seed, r); err != nil {
				t.Error(err)
			}
		}
	}
}

func TestDeadEndNamesPlayerSeedAndLastLog(t *testing.T) {
	newWorld := func() *sim.World {
		m, err := sim.Parse(`
........
.F......
........
`)
		if err != nil {
			t.Fatal(err)
		}
		m.Wood[1*m.W+1] = 1 // one log in reach, so its delivery is the last
		return &sim.World{
			Map:        m,
			Stronghold: sim.Stronghold{Tile: sim.Point{X: 4, Y: 2}, Logs: sim.HouseCost},
			Houses:     []sim.House{{Kind: sim.Woodcutter, Tile: sim.Point{X: 0, Y: 0}}},
			Workers:    []sim.Worker{{Tile: sim.Point{X: 0, Y: 0}}},
		}
	}
	p := player{name: "stuck"}
	r := p.play(newWorld(), 1000)
	if !r.deadEnd {
		t.Fatal("want a dead end")
	}
	if r.lastLog == 0 {
		t.Fatal("want the tick of the last log")
	}
	w := newWorld()
	for range r.lastLog - 1 {
		w.Tick()
	}
	if w.Stronghold.Logs != sim.HouseCost {
		t.Errorf("at tick %d the stronghold has %d logs, want %d", r.lastLog-1, w.Stronghold.Logs, sim.HouseCost)
	}
	w.Tick()
	if w.Stronghold.Logs != sim.HouseCost+1 {
		t.Errorf("at tick %d the stronghold has %d logs, want %d", r.lastLog, w.Stronghold.Logs, sim.HouseCost+1)
	}
	err := deadEndError(p, 7, r)
	if err == nil {
		t.Fatal("want a failure for a dead end")
	}
	for _, want := range []string{"stuck", "seed 7", fmt.Sprintf("tick %d", r.lastLog)} {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("failure %q does not name %q", err, want)
		}
	}
	if deadEndError(p, 7, result{}) != nil {
		t.Error("want no failure without a dead end")
	}
}

func TestLongestWithoutLogs(t *testing.T) {
	// One woodcutter near trees and a stock one log short: the time without the logs
	// for a house ends with his first log.
	start := func() *sim.World {
		w := sim.NewWorld(1)
		if err := w.PlaceHouse(sim.Point{X: 28, Y: 28}); err != nil {
			t.Fatal(err)
		}
		w.SwitchJob(sim.Point{X: 28, Y: 28})
		w.Stronghold.Logs = sim.HouseCost - 1
		return w
	}
	want := 0
	for w := start(); ; want++ {
		if w.Tick(); w.Stronghold.Logs == sim.HouseCost {
			break
		}
	}
	if got := (player{}).play(start(), 2*want).poor; got != want {
		t.Errorf("the longest time is %d ticks, want %d", got, want)
	}
}
