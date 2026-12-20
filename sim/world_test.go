package sim

import (
	"reflect"
	"slices"
	"testing"
)

const seed = 1

func TestNewWorldHasNoWalkers(t *testing.T) {
	if n := len(NewWorld(seed).Walkers); n != 0 {
		t.Errorf("NewWorld made %d walkers, want 0", n)
	}
}

func TestWalkersReachGoals(t *testing.T) {
	w := NewWorld(seed)
	w.AddStressWalkers()
	// 150 tiles of walking, the same distance the old 600-tick run covered.
	for range 150 * TicksPerTile {
		w.Tick()
	}
	for i, wk := range w.Walkers {
		if !w.Map.Walkable(wk.Tile) {
			t.Errorf("walker %d stands on %v, which is not walkable", i, wk.Tile)
		}
		if wk.Goals == 0 {
			t.Errorf("walker %d reached no goal in %d ticks", i, 150*TicksPerTile)
		}
	}
}

func TestSameSeedSamePositions(t *testing.T) {
	tiles := func() []Point {
		w := NewWorld(seed)
		w.AddStressWalkers()
		for range 150 * TicksPerTile {
			w.Tick()
		}
		var ps []Point
		for _, wk := range w.Walkers {
			ps = append(ps, wk.Tile)
		}
		return ps
	}
	if a, b := tiles(), tiles(); !slices.Equal(a, b) {
		t.Error("the same seed gave different walker positions")
	}
}

func TestSpeed(t *testing.T) {
	// the same world every time: seed, walkers and two houses placed the same way
	run := func(frames int, s Speed) *World {
		w := NewWorld(seed)
		w.AddStressWalkers()
		w.Stronghold.Logs = 2*HouseCost + StartingLogs // place both houses without the wood refusal
		for _, p := range []Point{{34, 35}, {35, 35}} {
			_ = w.PlaceHouse(p)
		}
		for range 3 { // the first household to stronghold duty
			w.SwitchJob(w.Houses[0].Tile)
		}
		w.Speed = s
		for range frames {
			w.Frame()
		}
		return w
	}
	sameWorld := func(t *testing.T, a, b *World) {
		t.Helper()
		if !slices.Equal(a.Map.Tiles, b.Map.Tiles) || !slices.Equal(a.Map.Wood, b.Map.Wood) {
			t.Error("the map differs")
		}
		if !slices.Equal(a.Houses, b.Houses) || !reflect.DeepEqual(a.Workers, b.Workers) {
			t.Error("the households differ")
		}
		if !reflect.DeepEqual(a.Walkers, b.Walkers) {
			t.Error("the walkers differ")
		}
		if !slices.Equal(a.Palisade, b.Palisade) {
			t.Error("the palisade differs")
		}
	}

	t.Run("same world at every speed", func(t *testing.T) {
		const runTicks = 3 * PalisadeTicks
		slow, fast := run(runTicks, Speed1x), run(runTicks/4, Speed4x)
		if len(slow.Houses) != 2 {
			t.Fatalf("%d houses, want 2", len(slow.Houses))
		}
		if len(slow.Palisade) == 0 {
			t.Fatal("no palisade tile was raised, so the palisade is not compared")
		}
		sameWorld(t, slow, fast)
	})

	t.Run("paused frames change nothing", func(t *testing.T) {
		sameWorld(t, run(0, Paused), run(100, Paused))
	})
}

func BenchmarkTick600(b *testing.B) {
	for b.Loop() {
		b.StopTimer()
		w := NewWorld(seed)
		w.AddStressWalkers()
		b.StartTimer()
		for range 600 {
			w.Tick()
		}
	}
	b.ReportMetric(float64(b.Elapsed().Nanoseconds())/float64(b.N*600), "ns/tick")
}
