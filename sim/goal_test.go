package sim

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// goalWorld returns a world with the ring complete, GoalHouseholds households and
// grain for longer than the hold time.
func goalWorld(t *testing.T) *World {
	t.Helper()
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
	// The goal tests start with households already fed.
	for i := range w.Houses {
		w.Houses[i].unfed = false
	}
	return w
}

// starve empties the granary and lets every household go hungry in one tick.
func starve(t *testing.T, w *World) {
	t.Helper()
	w.Stronghold.Grain = 0
	for i := range w.Houses {
		w.Houses[i].eat = EatTicks - 1
	}
	w.Tick()
	if !w.Houses[0].hungry {
		t.Fatal("the first household did not go hungry")
	}
}

// TestShortGoalHold pins the hold to one meal interval and checks that, after a
// mid-hold shortage, a full hold is needed again.
func TestShortGoalHold(t *testing.T) {
	if GoalHoldTicks != EatTicks || EatTicks != 2000 {
		t.Fatalf("GoalHoldTicks = %d, EatTicks = %d, want both 2000", GoalHoldTicks, EatTicks)
	}
	w := goalWorld(t)
	for range GoalHoldTicks / 2 {
		w.Tick()
	}
	starve(t, w)
	if got := w.GoalHold(); got != 0 || w.Won() {
		t.Fatalf("a shortage during the hold: hold %d and won %v, want hold 0 and no win", got, w.Won())
	}
	w.Stronghold.Grain = GoalHouseholds * (GoalHoldTicks/EatTicks + 2)
	for range GoalHoldTicks - 1 {
		w.Tick()
	}
	if w.Won() {
		t.Fatalf("won after %d ticks from a reset, want the win only after a full %d-tick hold", GoalHoldTicks-1, GoalHoldTicks)
	}
	w.Tick()
	if !w.Won() {
		t.Fatalf("not won after a full %d-tick hold from a reset", GoalHoldTicks)
	}
}

func TestScenarioGoal(t *testing.T) {
	w := goalWorld(t)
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
	g := w.Goal()
	if !g.Won || g.Hold != GoalHoldTicks || g.Fed != GoalHouseholds || g.Need != GoalHouseholds {
		t.Errorf("goal = %+v, want a won goal at full hold with %d of %d fed", g, GoalHouseholds, GoalHouseholds)
	}
	if g.Hint != "Goal met. Keep building" {
		t.Errorf("win hint = %q, want the win hint", g.Hint)
	}
}

func TestGoalState(t *testing.T) {
	w := goalWorld(t)
	g := w.Goal()
	if g.Fed != GoalHouseholds || g.Need != GoalHouseholds || !g.PalisadeComplete || g.Hold != 0 || g.HoldTicks != GoalHoldTicks || g.Reset || g.Won {
		t.Fatalf("fresh goal = %+v, want all fed, palisade complete, hold 0/%d", g, GoalHoldTicks)
	}
	if want := fmt.Sprintf("%d of %d households fed", GoalHouseholds, GoalHouseholds); g.Hint != want {
		t.Errorf("fresh hint = %q, want %q", g.Hint, want)
	}

	w.Houses[0].unfed = true
	if g := w.Goal(); g.Fed != GoalHouseholds-1 || g.Hint != fmt.Sprintf("%d of %d households fed", GoalHouseholds-1, GoalHouseholds) {
		t.Errorf("one unfed household: goal = %+v, want the fed hint with %d of %d", g, GoalHouseholds-1, GoalHouseholds)
	}
	w.Houses[0].unfed = false

	w.Tick()
	if g := w.Goal(); g.Hold != 1 || g.Hint != "Hold steady" {
		t.Errorf("hold running: goal = %+v, want hold 1 and the hold hint", g)
	}

	w.Palisade = w.Palisade[1:]
	w.Tick()
	if g := w.Goal(); g.PalisadeComplete || g.Hold != 0 || g.Hint != "Finish the palisade" {
		t.Errorf("ring incomplete: goal = %+v, want incomplete palisade, hold 0 and the palisade hint", g)
	}
	w.Stronghold.Grain = 0
	if g := w.Goal(); g.Hint != "No grain: switch a house to farmer" {
		t.Errorf("no grain with an incomplete ring: hint = %q, want the grain hint to win", g.Hint)
	}

	w = goalWorld(t)
	for range 10 {
		w.Tick()
	}
	if g := w.Goal(); g.Reset {
		t.Fatalf("goal shows a reset while the hold runs: %+v", g)
	}
	w.Stronghold.Grain = 0
	w.Houses[0].eat = EatTicks - 1
	w.Tick()
	if g := w.Goal(); !g.Reset || g.Hold != 0 || g.Hint != "Hold reset: too few households fed" {
		t.Errorf("after the reset: goal = %+v, want the reset hint to win with hold 0", g)
	}
	for range FieldNoticeTicks - 1 {
		w.Tick()
	}
	if g := w.Goal(); !g.Reset {
		t.Errorf("the reset notice ended before %d ticks: %+v", FieldNoticeTicks-1, g)
	}
	w.Tick()
	if g := w.Goal(); g.Reset || g.Hint != "No grain: switch a house to farmer" {
		t.Errorf("after the reset window: goal = %+v, want no reset and the grain hint", g)
	}

	w = goalWorld(t)
	for range GoalHoldTicks {
		w.Tick()
	}
	w.Stronghold.Grain = 0
	w.Houses[0].eat = EatTicks - 1
	w.Tick()
	if g := w.Goal(); !g.Won || g.Hint != "Goal met. Keep building" {
		t.Errorf("after a win and a later shortage: goal = %+v, want the win hint to win", g)
	}
}

func TestIdleWithoutGrainLine(t *testing.T) {
	w := goalWorld(t)
	for i, kind := range []HouseKind{Woodcutter, Woodcutter, Farmer, Farmer} {
		w.SetJob(w.Houses[i].Tile, kind)
	}
	check := func(when, want string) {
		t.Helper()
		if got := w.Status(); want == "" && strings.Contains(got, "idle") || !strings.Contains(got, want) {
			t.Errorf("%s: want the idle line %q in the status:\n%s", when, want, got)
		}
	}
	check("all fed", "")
	starve(t, w) // the farmers go hungry too, but keep working
	check("two hungry woodcutters", "2 households idle with no grain")
	w.SetJob(w.Houses[0].Tile, Farmer)
	check("one of them a farmer now", "1 household idle with no grain")
	w.Stronghold.Grain = GoalHouseholds
	w.Tick()
	check("fed again", "")
}

func TestGrainZeroRecoveryRule(t *testing.T) {
	w := goalWorld(t)
	for i := range w.Houses {
		w.SetJob(w.Houses[i].Tile, Duty)
	}
	if !w.Select(w.Houses[0].Tile) {
		t.Fatal("selecting the first house failed")
	}
	starve(t, w)
	status := w.Status()
	if !strings.Contains(status, "\n\nselected house") {
		t.Fatalf("status has no selected-house panel:\n%s", status)
	}
	top, _, _ := strings.Cut(status, "\n\nselected house")
	if !strings.Contains(top, "4 households idle with no grain") {
		t.Errorf("status does not show the idle count:\n%s", status)
	}
	for _, gone := range []string{"a hungry farmer household keeps working", "switching a house to farmer is free"} {
		if strings.Contains(top, gone) {
			t.Errorf("status still shows the recovery prose %q above the selection:\n%s", gone, status)
		}
	}
	if got := w.Goal().Hint; got != "No grain: switch a house to farmer" {
		t.Errorf("goal hint = %q, want the no-grain hint", got)
	}
	for _, want := range []string{
		"no grain",
		"a hungry farmer household keeps working",
		"switching a house to farmer is free",
	} {
		if !strings.Contains(status, want) {
			t.Errorf("selected-house panel does not show %q:\n%s", want, status)
		}
	}
	logs := w.Stronghold.Logs
	if !w.SetJob(w.Houses[0].Tile, Farmer) {
		t.Fatal("switching the selected house to farmer failed")
	}
	if w.Stronghold.Logs != logs {
		t.Errorf("switching a house to farmer changed logs from %d to %d, want no cost", logs, w.Stronghold.Logs)
	}
	if got := Farmer.rule(); !strings.Contains(got, "a hungry farmer household keeps working") {
		t.Errorf("farmer rule %q does not say a hungry farmer household keeps working", got)
	}
}

func TestHoldResetsBeforeWin(t *testing.T) {
	for name, stop := range map[string]func(*World){
		"hungry household": func(w *World) { starve(t, w) },
		"incomplete ring":  func(w *World) { w.Palisade = w.Palisade[1:]; w.Tick() },
	} {
		w := goalWorld(t)
		for range GoalHoldTicks - 1 {
			w.Tick()
		}
		stop(w)
		if got := w.GoalHold(); got != 0 || w.Won() {
			t.Errorf("%s one tick before the win: hold %d and won %v, want hold 0 and no win", name, got, w.Won())
		}
	}
}

func TestWinStays(t *testing.T) {
	w := goalWorld(t)
	for range GoalHoldTicks {
		w.Tick()
	}
	check := func(when string, hold int) {
		t.Helper()
		g := w.Goal()
		if !g.Won || !w.Won() {
			t.Errorf("%s: the win is lost: %+v", when, g)
		}
		if g.Fed != w.FedHouseholds() || g.Need != GoalHouseholds || g.Hold != hold || g.HoldTicks != GoalHoldTicks {
			t.Errorf("%s: goal = %+v, want fed %d of %d at hold %d/%d", when, g, w.FedHouseholds(), GoalHouseholds, hold, GoalHoldTicks)
		}
		if g.Hint != "Goal met. Keep building" {
			t.Errorf("%s: hint = %q, want the win hint", when, g.Hint)
		}
	}
	check("at the win", GoalHoldTicks)

	starve(t, w)
	check("after the households went hungry", 0)

	// Meeting the goal again keeps the tick of the first win.
	w.Stronghold.Grain = GoalHouseholds * (GoalHoldTicks/EatTicks + 2)
	for range GoalHoldTicks {
		w.Tick()
	}
	check("after the goal is met again", GoalHoldTicks)
}
