package sim

import (
	"fmt"
	"strings"
)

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

// GoalState is the goal as the panel and textplay show it, with one hint line.
type GoalState struct {
	Fed              int
	Need             int
	PalisadeComplete bool
	Hold             int
	HoldTicks        int
	Reset            bool // a hold reset is inside its notice window
	Won              bool
	Hint             string
}

// Goal returns the goal state and the one hint line. Hint priority: won, hold
// reset, no grain, incomplete palisade, hold running, then the fed count.
func (w *World) Goal() GoalState {
	g := GoalState{
		Fed:              w.FedHouseholds(),
		Need:             GoalHouseholds,
		PalisadeComplete: w.PalisadeLeft() == 0,
		Hold:             w.hold,
		HoldTicks:        GoalHoldTicks,
		Reset:            w.resetAt > 0 && w.Ticks < w.resetAt+FieldNoticeTicks,
		Won:              w.Won(),
	}
	switch {
	case g.Won:
		g.Hint = "Goal met. Keep building"
	case g.Reset:
		g.Hint = "Hold reset: too few households fed"
	case w.Stronghold.Grain == 0:
		g.Hint = "No grain: switch a house to farmer"
	case !g.PalisadeComplete:
		g.Hint = "Finish the palisade"
	case g.Hold > 0:
		g.Hint = "Hold steady"
	default:
		g.Hint = fmt.Sprintf("%d of %d households fed", min(g.Fed, g.Need), g.Need)
	}
	return g
}

// Won reports whether the scenario goal has been met: the ring was complete and
// GoalHouseholds households stayed fed for GoalHoldTicks. A win is never lost.
func (w *World) Won() bool { return w.wonAt > 0 }

// updateGoal advances the hold while the ring is complete and enough households
// are fed. Too few fed households or an incomplete ring clear the hold, not a win.
func (w *World) updateGoal() {
	fed := w.FedHouseholds()
	if w.PalisadeLeft() != 0 || fed < GoalHouseholds {
		if w.hold > 0 && fed < GoalHouseholds {
			w.resetAt = w.Ticks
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

// Status returns the idle household, notice and selected house, field,
// stronghold or ring tile lines that the window shows below the goal and stock
// blocks.
func (w *World) Status() string {
	var lines, sel []string
	if n := w.idleWithoutGrain(); n > 0 {
		unit := "households"
		if n == 1 {
			unit = "household"
		}
		lines = append(lines, fmt.Sprintf("%d %s idle with no grain", n, unit))
	}
	if w.FieldNotice != "" {
		lines = append(lines, w.FieldNotice)
	}
	if w.Selected != nil {
		if i := w.fieldAt(*w.Selected); i >= 0 {
			f := w.Fields[i]
			sel = append(sel, fmt.Sprintf("selected field %d,%d: harvests left %d", f.Tile.X, f.Tile.Y, f.Harvests))
		} else if p := w.selectedPalisade(*w.Selected); p != "" {
			sel = append(sel, p)
		}
	}
	if h := w.SelectedHouse(); h != nil {
		sel = append(sel, fmt.Sprintf("selected house %d,%d: %v", h.Tile.X, h.Tile.Y, h.Kind))
		if h.Kind == Woodcutter {
			sel = append(sel, fmt.Sprintf("%d wood left within %d tiles", w.woodInRange(h.Tile), WorkRange))
			if h.Stall == "" {
				if a := w.Workers[w.houseAt(h.Tile)].activity(); a != "" {
					sel = append(sel, "now: "+a)
				}
			}
		}
		if h.Stall != "" && h.Stall != h.Kind.String() {
			sel = append(sel, h.Stall)
		}
		if w.Stronghold.Grain == 0 {
			sel = append(sel, grainRecovery)
		}
		sel = append(sel, fmt.Sprintf("%s\neach household eats 1 grain every %d ticks", h.Kind.rule(), EatTicks))
	}
	if len(sel) > 0 {
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		lines = append(lines, sel...)
	}
	return strings.Join(lines, "\n")
}
