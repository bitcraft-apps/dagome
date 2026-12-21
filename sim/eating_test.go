package sim

import (
	"reflect"
	"slices"
	"testing"
)

func TestEating(t *testing.T) {
	m, err := Parse(`
FFFFFFFF
FFFFFFFF
........
........
........
........
........
........
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{5, 5}, Logs: HouseCost, Grain: 2}}
	house := Point{2, 3}
	if err := w.PlaceHouse(house); err != nil {
		t.Fatal(err)
	}
	w.SetJob(house, Woodcutter) // a woodcutter, so the test checks he stops and resumes
	tick := func(n int) {
		for range n {
			w.Tick()
		}
	}

	tick(EatTicks - 1)
	if got := w.Stronghold.Grain; got != 2 {
		t.Fatalf("after %d ticks: %d grain, want 2", EatTicks-1, got)
	}
	tick(1)
	if got := w.Stronghold.Grain; got != 1 {
		t.Fatalf("after %d ticks: %d grain, want 1", EatTicks, got)
	}
	tick(EatTicks - 1)
	if got := w.Stronghold.Grain; got != 1 {
		t.Fatalf("after %d ticks: %d grain, want 1", 2*EatTicks-1, got)
	}
	tick(1)
	if got := w.Stronghold.Grain; got != 0 {
		t.Fatalf("after %d ticks: %d grain, want 0", 2*EatTicks, got)
	}
	if h := w.Houses[0]; h.hungry || h.Stall == "no grain" {
		t.Fatalf("after the second meal: hungry %v, stall %q; want fed", h.hungry, h.Stall)
	}

	tick(EatTicks - 1)
	if h := w.Houses[0]; h.hungry || h.Stall == "no grain" {
		t.Fatalf("before the next meal: hungry %v, stall %q; want still fed", h.hungry, h.Stall)
	}
	tick(1)
	h := w.Houses[0]
	if !h.hungry || h.Stall != "no grain" || w.Stronghold.Grain != 0 {
		t.Fatalf("with 0 grain: hungry %v, stall %q, %d grain; want hungry, %q and 0",
			h.hungry, h.Stall, w.Stronghold.Grain, "no grain")
	}

	// A hungry woodcutter household finishes a load already on the way, then stops working.
	if w.Workers[0].Carrying == Nothing {
		t.Fatal("the woodcutter carries no load when hunger starts, so finishing a load is not tested")
	}
	tickUntil(t, w, "the hungry woodcutter to put down his load", func() bool { return w.Workers[0].Carrying == Nothing })
	frozen := w.Workers[0]
	beforeWood := totalWood(m)
	tick(100)
	if !reflect.DeepEqual(w.Workers[0], frozen) {
		t.Errorf("hungry woodcutter moved from %v to %v", frozen, w.Workers[0])
	}
	if totalWood(m) != beforeWood {
		t.Errorf("hungry woodcutter chopped wood: %d wood left, want %d", totalWood(m), beforeWood)
	}
	if h := w.Houses[0]; !h.hungry || h.Stall != "no grain" {
		t.Errorf("while still hungry: hungry %v, stall %q; want hungry and %q", h.hungry, h.Stall, "no grain")
	}

	// He eats as soon as grain arrives and works again on that tick.
	w.Stronghold.Grain = 1
	w.Tick()
	h = w.Houses[0]
	if h.hungry || h.Stall == "no grain" || w.Stronghold.Grain != 0 {
		t.Fatalf("after grain arrived: hungry %v, stall %q, %d grain; want fed, no stall and 0",
			h.hungry, h.Stall, w.Stronghold.Grain)
	}
	if reflect.DeepEqual(w.Workers[0], frozen) {
		t.Error("woodcutter did not resume working after eating")
	}
}

func TestNewHouseFedOnlyAfterFirstMeal(t *testing.T) {
	m, err := Parse(`
FFFFFFFF
FFFFFFFF
........
........
........
........
........
........
`)
	if err != nil {
		t.Fatal(err)
	}
	place := func(grain int) *World {
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{5, 5}, Logs: HouseCost, Grain: grain}}
		if err := w.PlaceHouse(Point{2, 3}); err != nil {
			t.Fatal(err)
		}
		return w
	}

	t.Run("before and after the first meal", func(t *testing.T) {
		w := place(1)
		if got := w.FedHouseholds(); got != 0 {
			t.Fatalf("new house counts as %d fed households, want 0", got)
		}
		for range EatTicks - 1 {
			w.Tick()
		}
		if got, grain := w.FedHouseholds(), w.Stronghold.Grain; got != 0 || grain != 1 {
			t.Fatalf("before the first meal: %d fed households, %d grain; want 0 and 1", got, grain)
		}
		w.Tick()
		if got, grain := w.FedHouseholds(), w.Stronghold.Grain; got != 1 || grain != 0 {
			t.Fatalf("after the first meal: %d fed households, %d grain; want 1 and 0", got, grain)
		}
	})

	t.Run("missed first meal with no grain", func(t *testing.T) {
		w := place(0)
		for range EatTicks {
			w.Tick()
		}
		if h := w.Houses[0]; !h.hungry {
			t.Fatalf("after a missed meal: hungry %v, want hungry", h.hungry)
		}
		if got := w.FedHouseholds(); got != 0 {
			t.Fatalf("after a missed meal: %d fed households, want 0", got)
		}
		w.Stronghold.Grain = 1
		w.Tick()
		if got, grain := w.FedHouseholds(), w.Stronghold.Grain; got != 1 || grain != 0 {
			t.Fatalf("after eating: %d fed households, %d grain; want 1 and 0", got, grain)
		}
	})
}

func totalWood(m Map) (n int) {
	for _, w := range m.Wood {
		n += w
	}
	return n
}

func TestHungerRecovery(t *testing.T) {
	m, err := Parse(`
FFFFFFFFFF
FFFFFFFFFF
..........
..........
..........
..........
..........
..........
..........
..........
`)
	if err != nil {
		t.Fatal(err)
	}
	field := Point{4, 4}
	farmhouse, cuthouse := Point{2, 3}, Point{9, 3}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{8, 8}, Logs: 2 * HouseCost}}
	for _, p := range []Point{farmhouse, cuthouse} {
		if err := w.PlaceHouse(p); err != nil {
			t.Fatal(err)
		}
	}
	w.SetJob(cuthouse, Woodcutter)
	if err := w.PlaceField(field); err != nil {
		t.Fatal(err)
	}
	for range EatTicks {
		w.Tick()
	}
	for i, h := range w.Houses {
		if !h.hungry || h.Stall != "no grain" {
			t.Fatalf("with 0 grain, house %d: hungry %v, stall %q; want hungry and %q", i, h.hungry, h.Stall, "no grain")
		}
	}
	if !w.SetJob(farmhouse, Farmer) {
		t.Fatal("switching the first house to farming failed")
	}
	if w.Houses[1].Kind != Woodcutter || w.Houses[1].Stall != "no grain" {
		t.Fatalf("second house: kind %v, stall %q; want a hungry woodcutter", w.Houses[1].Kind, w.Houses[1].Stall)
	}

	tickUntil(t, w, "the woodcutter household to eat after the other switched to farming", func() bool { return !w.Houses[1].hungry })
	if h := w.Houses[1]; h.Stall == "no grain" {
		t.Fatalf("woodcutter stalled with %q after eating", h.Stall)
	}
	beforeWood := totalWood(w.Map)
	tickUntil(t, w, "the woodcutter household to chop wood again after eating", func() bool { return totalWood(w.Map) < beforeWood })
}

// TestFarmerYieldsThreeGrain checks that one harvest adds 3 grain to the
// granary, and that one farmer beside the palisade ring feeds about two
// households: his own and one on stronghold duty stay fed, while with a third,
// a woodcutter household, one of the three goes hungry.
func TestFarmerYieldsThreeGrain(t *testing.T) {
	t.Run("one harvest adds 3 grain", func(t *testing.T) {
		m, err := Parse(`
........
........
........
........
`)
		if err != nil {
			t.Fatal(err)
		}
		house, field := Point{4, 3}, Point{4, 2}
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 0}, Logs: 2 * HouseCost}}
		if err := w.PlaceHouse(house); err != nil {
			t.Fatal(err)
		}
		if err := w.PlaceField(field); err != nil {
			t.Fatal(err)
		}
		if !w.SetJob(house, Farmer) {
			t.Fatal("switching the house to farming failed")
		}
		tickUntil(t, w, "one harvest to reach the granary", func() bool { return w.Stronghold.Grain > 0 })
		if got := w.Stronghold.Grain; got != 3 {
			t.Errorf("%d grain after one harvest, want 3", got)
		}
	})

	const ticks = 60000
	for _, n := range []int{2, 3} {
		w := NewWorld(seed)
		ring := w.palisadeRing()
		// Pay for the houses, the complete palisade ring and the 5 logs the
		// palisade leaves.
		w.Stronghold.Logs = 4*HouseCost + len(ring)*PalisadeCost
		houses := []Point{{29, 31}, {34, 32}, {28, 29}}[:n]
		jobs := []HouseKind{Farmer, Duty, Woodcutter}
		for i, p := range houses {
			if err := w.PlaceHouse(p); err != nil {
				t.Fatalf("placing a house at %v: %v", p, err)
			}
			w.SetJob(p, jobs[i])
		}
		if err := w.PlaceField(Point{31, 34}); err != nil {
			t.Fatal(err)
		}
		hungry := 0
		for tick := 1; tick <= ticks && hungry == 0; tick++ {
			w.Tick()
			if slices.ContainsFunc(w.Houses, func(h House) bool { return h.hungry }) {
				hungry = tick
			}
		}
		switch {
		case n == 2 && hungry != 0:
			t.Errorf("one farmer and one other household: a household went hungry at tick %d, want both fed for %d ticks", hungry, ticks)
		case n == 3 && hungry == 0:
			t.Errorf("one farmer and two other households: all fed for %d ticks, want one hungry before", ticks)
		}
		if n == 2 && len(w.Palisade) != len(ring) {
			t.Errorf("%d palisade tiles, want the complete ring of %d", len(w.Palisade), len(ring))
		}
	}
}

func TestHungryFarmerSwitchedToWoodcutterDeliversGrain(t *testing.T) {
	m, err := Parse(`
..........
..........
..........
..........
........F.
..........
..........
..........
..........
..........
`)
	if err != nil {
		t.Fatal(err)
	}
	house, field := Point{4, 4}, Point{4, 2}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 0}, Logs: HouseCost}}
	if err := w.PlaceHouse(house); err != nil {
		t.Fatal(err)
	}
	if err := w.PlaceField(field); err != nil {
		t.Fatal(err)
	}
	if !w.SetJob(house, Farmer) {
		t.Fatal("switching the house to farming failed")
	}
	for range 2 * EatTicks {
		w.Tick()
		if w.Workers[0].Carrying == Grain && w.Houses[0].hungry {
			break
		}
	}
	if k, h := w.Workers[0], w.Houses[0]; k.Carrying != Grain || !h.hungry || w.Stronghold.Grain != 0 {
		t.Fatalf("before the switch: carrying %v, hungry %v, %d grain; want a hungry farmer carrying grain",
			k.Carrying, h.hungry, w.Stronghold.Grain)
	}
	if !w.SetJob(house, Woodcutter) {
		t.Fatal("switching the house back to woodcutting failed")
	}
	if k := w.Workers[0]; k.Carrying != Grain {
		t.Fatalf("after the switch: carrying %v, want the grain still carried", k.Carrying)
	}
	for range 10 * TicksPerTile {
		w.Tick()
	}
	if w.Stronghold.Grain == 0 {
		t.Fatal("the hungry woodcutter never delivered the grain he was carrying")
	}
	if h := w.Houses[0]; h.hungry || h.Stall == "no grain" {
		t.Errorf("after delivering the grain: hungry %v, stall %q; want the household fed", h.hungry, h.Stall)
	}
}
