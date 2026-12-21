package sim

import "fmt"

// GoalHouseholds is how many households must be fed at once for the scenario
// goal. Balance runs set it (STEP-57).
const GoalHouseholds = 4

// GoalHoldTicks is how many ticks in a row GoalHouseholds households must stay
// fed with the ring complete: one meal interval. Balance runs set it (STEP-57,
// STEP-83).
const GoalHoldTicks = EatTicks

// FedHouseholds returns how many households have eaten and are not hungry.
func (w *World) FedHouseholds() int {
	n := 0
	for _, h := range w.Houses {
		if !h.hungry && !h.unfed {
			n++
		}
	}
	return n
}

// idleWithoutGrain returns how many households do no work because they are
// hungry. A hungry farmer household keeps working.
func (w *World) idleWithoutGrain() int {
	n := 0
	for _, h := range w.Houses {
		if h.hungry && h.Kind != Farmer {
			n++
		}
	}
	return n
}

// GoalHold returns how many ticks the goal conditions have held so far.
func (w *World) GoalHold() int { return w.hold }

// Won reports whether the scenario goal has been met: the ring was complete and
// GoalHouseholds households stayed fed for GoalHoldTicks. A win is never lost.
func (w *World) Won() bool { return w.wonAt > 0 }

// updateGoal advances the hold while the ring is complete and enough households
// are fed. Too few fed households or an incomplete ring clear the hold, not a win.
func (w *World) updateGoal() {
	fed := w.FedHouseholds()
	if w.PalisadeLeft() != 0 || fed < GoalHouseholds {
		if w.hold > 0 && fed < GoalHouseholds {
			w.resetAt, w.resetFed = w.Ticks, fed
		}
		w.hold = 0
		return
	}
	if w.hold < GoalHoldTicks {
		w.hold++
	}
	if w.hold == GoalHoldTicks && !w.Won() {
		w.wonAt = w.Ticks
	}
}

// Status returns the stock, palisade, tick, goal, idle household and win lines, the
// notices and the selected house, field, stronghold or ring tile that the window shows.
func (w *World) Status() string {
	s := fmt.Sprintf("logs %d\ngrain %d\n%s\ntick %d\ngoal: households fed %d (need %d)\nhold %d/%d ticks",
		w.Stronghold.Logs, w.Stronghold.Grain, w.PalisadeStatus(), w.Ticks,
		w.FedHouseholds(), GoalHouseholds, w.hold, GoalHoldTicks)
	if !w.Won() {
		s += fmt.Sprintf("\nthe hold needs the full palisade and %d fed households at once and resets to 0 if either condition fails", GoalHouseholds)
	}
	if n := w.idleWithoutGrain(); n > 0 {
		unit := "households"
		if n == 1 {
			unit = "household"
		}
		s += fmt.Sprintf("\n%d %s idle with no grain", n, unit)
	}
	if w.Stronghold.Grain == 0 {
		s += "\n" + grainRecovery
	}
	if w.resetAt > 0 && w.Ticks < w.resetAt+FieldNoticeTicks {
		s += fmt.Sprintf("\nhold reset at tick %d: no grain, fed %d (need %d)", w.resetAt, w.resetFed, GoalHouseholds)
	}
	if w.Won() {
		s += fmt.Sprintf("\nwin: goal met at tick %d; you can keep building", w.wonAt)
	}
	if w.FieldNotice != "" {
		s += "\n" + w.FieldNotice
	}
	if w.Selected != nil {
		if i := w.fieldAt(*w.Selected); i >= 0 {
			f := w.Fields[i]
			s += fmt.Sprintf("\n\nselected field %d,%d: harvests left %d", f.Tile.X, f.Tile.Y, f.Harvests)
		} else if p := w.selectedPalisade(*w.Selected); p != "" {
			s += "\n\n" + p
		}
	}
	if h := w.SelectedHouse(); h != nil {
		s += fmt.Sprintf("\n\nselected house %d,%d: %v", h.Tile.X, h.Tile.Y, h.Kind)
		if h.Kind == Woodcutter {
			s += fmt.Sprintf("\n%d wood left within %d tiles", w.woodInRange(h.Tile), WorkRange)
			if h.Stall == "" {
				if a := w.Workers[w.houseAt(h.Tile)].activity(); a != "" {
					s += "\nnow: " + a
				}
			}
		}
		if h.Stall != "" && h.Stall != h.Kind.String() {
			s += "\n" + h.Stall
		}
		if w.Stronghold.Grain == 0 {
			s += "\n" + grainRecovery
		}
		s += fmt.Sprintf("\n%s\neach household eats 1 grain every %d ticks", h.Kind.rule(), EatTicks)
	}
	return s
}
