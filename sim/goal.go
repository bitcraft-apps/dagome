package sim

import "fmt"

// GoalHouseholds is how many households must be fed at once for the scenario
// goal. It is provisional until the balance task sets it from balance runs.
const GoalHouseholds = 4

// GoalHoldTicks is how many ticks in a row GoalHouseholds households must stay
// fed with the ring complete. It is provisional until the balance task sets it
// from balance runs.
const GoalHoldTicks = 2 * 60 * TicksPerSecond

// FedHouseholds returns how many households are not hungry.
func (w *World) FedHouseholds() int {
	n := 0
	for _, h := range w.Houses {
		if !h.hungry {
			n++
		}
	}
	return n
}

// GoalHold returns how many ticks the goal conditions have held so far.
func (w *World) GoalHold() int { return w.hold }

// Won reports whether the scenario goal is met: the ring is complete and
// GoalHouseholds households have stayed fed for GoalHoldTicks.
func (w *World) Won() bool { return w.hold == GoalHoldTicks }

// updateGoal advances the hold while the ring is complete and enough households
// are fed. A hungry household or an incomplete ring clears the hold and the win.
func (w *World) updateGoal() {
	if w.PalisadeLeft() != 0 || w.FedHouseholds() < GoalHouseholds {
		w.hold = 0
		return
	}
	if w.hold < GoalHoldTicks {
		w.hold++
	}
}

// Status returns the stock, grain eating rate, palisade, tick, goal and win lines
// that the window shows.
func (w *World) Status() string {
	s := fmt.Sprintf("logs %d\ngrain %d\neach household eats 1 grain every %d ticks\n%s\ntick %d\ngoal: households fed %d (need %d), hold %d/%d ticks",
		w.Stronghold.Logs, w.Stronghold.Grain, EatTicks, w.PalisadeStatus(), w.Ticks,
		w.FedHouseholds(), GoalHouseholds, w.hold, GoalHoldTicks)
	if w.Won() {
		s += "\nwin: the ring is complete and the households stay fed"
	}
	if w.FieldNotice != "" {
		s += "\n" + w.FieldNotice
	}
	return s
}
