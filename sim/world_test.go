package sim

import (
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
	for range 600 {
		w.Tick()
	}
	for i, wk := range w.Walkers {
		if !w.Map.Walkable(wk.Tile) {
			t.Errorf("walker %d stands on %v, which is not walkable", i, wk.Tile)
		}
		if wk.Goals == 0 {
			t.Errorf("walker %d reached no goal in 600 ticks", i)
		}
	}
}

func TestSameSeedSamePositions(t *testing.T) {
	tiles := func() []Point {
		w := NewWorld(seed)
		w.AddStressWalkers()
		for range 600 {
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
