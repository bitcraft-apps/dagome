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
}

func TestGoalStatus(t *testing.T) {
	w := goalWorld(t)
	w.Tick()
	status := w.Status()
	var fedLine, holdLine string
	for _, line := range strings.Split(status, "\n") {
		if strings.HasPrefix(line, "goal: households fed ") {
			fedLine = line
		}
		if strings.HasPrefix(line, "hold ") {
			holdLine = line
		}
	}
	want := fmt.Sprintf("hold %d/%d ticks", 1, GoalHoldTicks)
	if holdLine != want {
		t.Errorf("hold line is %q, want %q in the status:\n%s", holdLine, want, status)
	}
	if fedLine == "" {
		t.Errorf("no fed households line in the status:\n%s", status)
	}
	if strings.Contains(fedLine, "hold ") {
		t.Errorf("fed line %q contains the hold\n%s", fedLine, status)
	}
}

func TestHoldRuleShown(t *testing.T) {
	rule := fmt.Sprintf("the hold needs the full palisade and %d fed households at once and resets to 0 if either condition fails", GoalHouseholds)
	check := func(when string, w *World, shown bool) {
		t.Helper()
		status := w.Status()
		if got := strings.Contains(status, rule); got != shown {
			t.Errorf("%s: status shows the hold rule = %v, want %v:\n%s", when, got, shown, status)
		}
	}
	w := goalWorld(t)
	w.Tick()
	check("hold running", w, true)
	w.Palisade = w.Palisade[1:]
	w.Tick()
	check("ring incomplete", w, true)
	w = goalWorld(t)
	starve(t, w)
	check("too few fed", w, true)
	w = goalWorld(t)
	for range GoalHoldTicks {
		w.Tick()
	}
	check("after the win", w, false)
}

func TestGoalLineWaitsForRing(t *testing.T) {
	w := goalWorld(t)
	ring := w.Palisade
	rule := fmt.Sprintf("\nthe hold needs the full palisade and %d fed households at once and resets to 0 if either condition fails", GoalHouseholds)
	for _, tt := range []struct {
		palisade []Point
		hold     int
	}{
		{ring[1:], 0},
		{ring, 1},
	} {
		w.Palisade = tt.palisade
		w.Tick()
		want := fmt.Sprintf("goal: households fed %d (need %d)\nhold %d/%d ticks%s",
			GoalHouseholds, GoalHouseholds, tt.hold, GoalHoldTicks, rule)
		if got := w.Status(); !strings.HasSuffix(got, want) {
			t.Errorf("with %d of %d palisade tiles: status does not end with %q:\n%s", len(tt.palisade), len(ring), want, got)
		}
	}
}

func TestHoldResetNotice(t *testing.T) {
	w := goalWorld(t)
	hunger := func(i int) { // household i finds no grain in the next tick
		w.Stronghold.Grain = 0
		w.Houses[i].eat = EatTicks - 1
		w.Tick()
	}
	for range 10 {
		w.Tick()
	}
	if got := w.Status(); strings.Contains(got, "hold reset") {
		t.Fatalf("status shows a reset while the hold runs:\n%s", got)
	}
	hunger(0)
	if got := w.GoalHold(); got != 0 {
		t.Fatalf("hold %d with a hungry household, want 0", got)
	}
	want := fmt.Sprintf("\nhold reset at tick 11: no grain, fed %d (need %d)", GoalHouseholds-1, GoalHouseholds)
	hunger(1) // the hold is 0 already, so this is no new reset
	for range FieldNoticeTicks - 2 {
		w.Tick()
	}
	if got := w.Status(); !strings.Contains(got, want) {
		t.Errorf("status %d ticks after the reset does not show %q:\n%s", FieldNoticeTicks-1, want, got)
	}
	w.Tick()
	if got := w.Status(); strings.Contains(got, "hold reset") {
		t.Errorf("status still shows the reset after %d ticks:\n%s", FieldNoticeTicks, got)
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
	check("two hungry woodcutters", "\n2 households idle with no grain")
	w.SetJob(w.Houses[0].Tile, Farmer)
	check("one of them a farmer now", "\n1 household idle with no grain")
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
	status, panel, ok := strings.Cut(w.Status(), "\n\nselected house")
	if !ok {
		t.Fatalf("status has no selected-house panel:\n%s", w.Status())
	}
	for _, want := range []string{
		"4 households idle with no grain",
		"a hungry farmer household keeps working",
		"switching a house to farmer is free",
	} {
		if !strings.Contains(status, want) {
			t.Errorf("status does not show %q:\n%s", want, status)
		}
	}
	for _, want := range []string{
		"no grain",
		"a hungry farmer household keeps working",
		"switching a house to farmer is free",
	} {
		if !strings.Contains(panel, want) {
			t.Errorf("selected-house panel does not show %q:\n%s", want, panel)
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
		if !w.Won() {
			t.Errorf("%s: the win is lost", when)
		}
		status := w.Status()
		for _, want := range []string{
			fmt.Sprintf("win: goal met at tick %d;", GoalHoldTicks),
			fmt.Sprintf("households fed %d (need %d)", w.FedHouseholds(), GoalHouseholds),
			fmt.Sprintf("hold %d/%d ticks", hold, GoalHoldTicks),
		} {
			if !strings.Contains(status, want) {
				t.Errorf("%s: status does not show %q:\n%s", when, want, status)
			}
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
