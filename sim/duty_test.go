package sim

import (
	"fmt"
	"slices"
	"testing"
)

const openLand = `
.........
.........
.........
.........
.........
.........
.........
.........
.........
`

// addDuty adds a household on stronghold duty at p, at no cost.
func addDuty(w *World, p Point) {
	w.Houses = append(w.Houses, House{Kind: Duty, Tile: p})
	w.Workers = append(w.Workers, Worker{Tile: p})
}

// dutyWorld returns a world on open land with a stronghold at 4,4 and one
// household on stronghold duty beside its ring.
func dutyWorld(t *testing.T, logs int) *World {
	t.Helper()
	m, err := Parse(openLand)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{4, 4}, Logs: logs, Grain: StartingGrain}}
	addDuty(w, Point{2, 4})
	return w
}

// tickUntil runs w until done reports true and fails the test after 100000 ticks.
func tickUntil(t *testing.T, w *World, what string, done func() bool) {
	t.Helper()
	for range 100000 {
		if done() {
			return
		}
		w.Tick()
	}
	t.Fatalf("after 100000 ticks: not %s", what)
}

// allLogs returns the logs of w in stock, in the workers' hands and in the palisade.
func allLogs(w *World) int {
	n := w.Stronghold.Logs + len(w.Palisade)*PalisadeCost
	for _, k := range w.Workers {
		switch k.Carrying {
		case Log:
			n++
		case PalisadeLogs:
			n += PalisadeCost
		}
	}
	return n
}

func TestStrongholdDuty(t *testing.T) {
	const ringTiles = 12
	const logs = ringTiles*PalisadeCost + HouseCost
	for _, households := range []int{1, 2} {
		w := dutyWorld(t, logs)
		w.Stronghold.Grain = 100 // enough for the whole test
		if households == 2 {
			addDuty(w, Point{7, 4})
		}
		for i := range w.Houses {
			w.Houses[i].Kind = Woodcutter
		}
		for range 1000 {
			w.Tick()
		}
		if len(w.Palisade) != 0 || w.Stronghold.Logs != logs {
			t.Fatalf("%d tiles and %d logs with no household on duty, want none and %d", len(w.Palisade), w.Stronghold.Logs, logs)
		}
		for i := range w.Houses {
			w.Houses[i].Kind = Duty
		}
		for range 4 * ringTiles * (PalisadeTicks + 4*TicksPerTile) {
			tiles := len(w.Palisade)
			before := slices.Clone(w.Workers)
			w.Tick()
			if got := allLogs(w); got != logs {
				t.Fatalf("%d logs in stock, hands and palisade, want %d", got, logs)
			}
			if len(w.Palisade) == tiles {
				continue
			}
			p := w.Palisade[tiles]
			if !slices.ContainsFunc(before, func(k Worker) bool { return k.Carrying == PalisadeLogs && k.Tile == p }) {
				t.Fatalf("tile %v rose without a worker and his logs on it", p)
			}
		}
		for _, p := range w.palisadeRing() {
			if !slices.Contains(w.Palisade, p) {
				t.Errorf("%d households: no palisade on %v", households, p)
			}
		}
		if len(w.Palisade) != ringTiles || w.Stronghold.Logs != HouseCost {
			t.Errorf("%d households: %d tiles and %d logs, want %d and %d", households, len(w.Palisade), w.Stronghold.Logs, ringTiles, HouseCost)
		}
		for i, h := range w.Houses {
			if h.Stall != "no wall to build" || w.Workers[i].Tile != h.Tile {
				t.Errorf("after the ring: stall %q, worker on %v; want %q, him at home", h.Stall, w.Workers[i].Tile, "no wall to build")
			}
		}
	}
}

func TestDutyKeepsHousePrice(t *testing.T) {
	const logs = PalisadeCost + HouseCost
	w := dutyWorld(t, logs+PalisadeCost-1) // one log short of a second tile
	h := &w.Houses[0]
	wait := func() {
		t.Helper()
		for range PalisadeTicks + 10*TicksPerTile {
			w.Tick()
			if w.Stronghold.Logs < HouseCost {
				t.Fatalf("%d logs, want at least %d", w.Stronghold.Logs, HouseCost)
			}
		}
	}
	wait()
	if len(w.Palisade) != 1 || h.Stall == "" {
		t.Fatalf("%d tiles, stall %q; want 1 tile and a stall", len(w.Palisade), h.Stall)
	}
	w.Stronghold.Logs++
	w.Tick()
	if h.Stall != "" {
		t.Errorf("stall %q when logs arrive, want none", h.Stall)
	}
	wait()
	if len(w.Palisade) != 2 || w.Stronghold.Logs != HouseCost {
		t.Errorf("%d tiles and %d logs, want 2 and %d", len(w.Palisade), w.Stronghold.Logs, HouseCost)
	}
}

func TestDutyStallNamesTilePrice(t *testing.T) {
	w := dutyWorld(t, 6)
	w.Tick()
	want := fmt.Sprintf("needs %d logs in stock: %d for the next tile and %d kept for a house", PalisadeCost+HouseCost, PalisadeCost, HouseCost)
	if got := w.Houses[0].Stall; got != want {
		t.Errorf("stall %q with %d logs, want %q", got, w.Stronghold.Logs, want)
	}
}

func TestSetJobReturnsPalisadeLogs(t *testing.T) {
	const logs = StartingLogs
	for _, tt := range []struct {
		name string
		when func(w *World, k *Worker) bool
	}{
		{"just taken", func(w *World, k *Worker) bool { return k.building() }},
		{"on the way", func(w *World, k *Worker) bool { return k.building() && k.Tile != w.Stronghold.Tile && len(k.Path) > 0 }},
		{"raising", func(w *World, k *Worker) bool { return k.building() && k.Work > 0 }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			w := dutyWorld(t, logs)
			h, k := &w.Houses[0], &w.Workers[0]
			tickUntil(t, w, tt.name, func() bool { return tt.when(w, k) })
			w.SetJob(h.Tile, NoJob)
			if h.Kind != NoJob || len(w.Palisade) != 0 {
				t.Fatalf("job %v and %d tiles, want no job and none", h.Kind, len(w.Palisade))
			}
			tickUntil(t, w, "empty-handed", func() bool { return k.Carrying == Nothing })
			if w.Stronghold.Logs != logs {
				t.Errorf("%d logs, want %d", w.Stronghold.Logs, logs)
			}
			tickUntil(t, w, "at home", func() bool { return k.Tile == h.Tile })
		})
	}
}

func TestHungryDuty(t *testing.T) {
	w := dutyWorld(t, 100)
	w.Stronghold.Grain = 0
	h, k := &w.Houses[0], &w.Workers[0]
	tickUntil(t, w, "hungry", func() bool { return h.hungry })
	tickUntil(t, w, "a load on the way at its tile", func() bool { return k.Carrying == Nothing || len(k.Path) == 0 })
	tiles, work, at := len(w.Palisade), k.Work, k.Tile
	for range 500 {
		w.Tick()
	}
	if h.Stall != "no grain" || len(w.Palisade) != tiles || k.Work != work || k.Tile != at {
		t.Errorf("stall %q, %d tiles, %d ticks of work on %v; want %q and still %d, %d, %v",
			h.Stall, len(w.Palisade), k.Work, k.Tile, "no grain", tiles, work, at)
	}
	w.Stronghold.Grain = 1
	for range PalisadeTicks + 10*TicksPerTile {
		w.Tick()
	}
	if h.Stall != "" || len(w.Palisade) <= tiles {
		t.Errorf("after a meal: stall %q and %d tiles, want none and more than %d", h.Stall, len(w.Palisade), tiles)
	}
}
