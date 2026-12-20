package sim

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestScenarioGoal(t *testing.T) {
	w := NewWorld(seed)
	w.Palisade = slices.Clone(w.palisadeRing())
	w.Stronghold.Logs = GoalHouseholds*HouseCost + StartingLogs
	for range GoalHouseholds {
		var spot Point
		found := false
		for y := range w.Map.H {
			for x := range w.Map.W {
				if p := (Point{x, y}); w.checkFree(p) == nil {
					spot, found = p, true
					break
				}
			}
			if found {
				break
			}
		}
		if !found {
			t.Fatal("no free tile for a house")
		}
		if err := w.PlaceHouse(spot); err != nil {
			t.Fatalf("placing a house at %v: %v", spot, err)
		}
	}
	w.Stronghold.Grain = GoalHouseholds * (GoalHoldTicks/EatTicks + 2)

	for range GoalHoldTicks - 1 {
		w.Tick()
	}
	if w.Won() {
		t.Fatalf("won after %d ticks, want the win after %d", GoalHoldTicks-1, GoalHoldTicks)
	}
	if got := w.GoalHold(); got != GoalHoldTicks-1 {
		t.Fatalf("after %d ticks: hold %d, want %d", GoalHoldTicks-1, got, GoalHoldTicks-1)
	}
	w.Tick()
	if !w.Won() {
		t.Fatalf("after %d ticks: not won, want a win", GoalHoldTicks)
	}
	if got := w.Ticks; got != GoalHoldTicks {
		t.Errorf("ticks %d, want %d", got, GoalHoldTicks)
	}
	if got := w.GoalHold(); got != GoalHoldTicks {
		t.Errorf("hold %d, want %d", got, GoalHoldTicks)
	}
	if got := w.FedHouseholds(); got != GoalHouseholds {
		t.Errorf("fed households %d, want %d", got, GoalHouseholds)
	}
	status := w.Status()
	for _, want := range []string{
		fmt.Sprintf("tick %d", GoalHoldTicks),
		fmt.Sprintf("households fed %d (need %d)", GoalHouseholds, GoalHouseholds),
		fmt.Sprintf("hold %d/%d ticks", GoalHoldTicks, GoalHoldTicks),
		"win:",
	} {
		if !strings.Contains(status, want) {
			t.Errorf("status does not show %q:\n%s", want, status)
		}
	}

	// A household going hungry clears the win and the hold.
	w.Stronghold.Grain = 0
	for i := range w.Houses {
		w.Houses[i].eat = EatTicks - 1
	}
	w.Tick()
	if !w.Houses[0].hungry {
		t.Fatal("the first household did not go hungry")
	}
	if w.Won() {
		t.Error("the win was not cleared when a household went hungry")
	}
	if got := w.GoalHold(); got != 0 {
		t.Errorf("after a household went hungry: hold %d, want 0", got)
	}
	if s := w.Status(); strings.Contains(s, "win:") {
		t.Errorf("the status still shows the win:\n%s", s)
	}

	// Feed them again, win, then make the ring incomplete.
	w.Stronghold.Grain = GoalHouseholds * (GoalHoldTicks/EatTicks + 2)
	for range GoalHoldTicks {
		w.Tick()
	}
	if !w.Won() {
		t.Fatal("not won after the households were fed again for the hold time")
	}
	w.Palisade = w.Palisade[1:]
	w.Tick()
	if w.Won() {
		t.Error("the win was not cleared when the ring became incomplete")
	}
	if got := w.GoalHold(); got != 0 {
		t.Errorf("after the ring became incomplete: hold %d, want 0", got)
	}
}
