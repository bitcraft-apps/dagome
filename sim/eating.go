package sim

// EatTicks is how often a household eats one grain from the stronghold granary.
const EatTicks = 2000

// hungryFarmerRule tells the player that a hungry farmer household keeps working.
const hungryFarmerRule = "a hungry farmer household keeps working"

// grainRecovery tells the player the way back from an empty granary. Switching a
// house job costs no logs.
const grainRecovery = hungryFarmerRule + "; switching a house to farmer is free"

// feed advances every household's eating timer. A household with grain in the
// granary takes one grain when its meal is due. A household that finds none
// becomes hungry and stops working, except a farmer household, which keeps
// working. A hungry household eats as soon as grain is in the granary again.
// A new household is not fed until it has eaten its first meal.
func (w *World) feed() {
	for i := range w.Houses {
		h := &w.Houses[i]
		if !h.hungry {
			if h.eat++; h.eat < EatTicks {
				continue
			}
		}
		if w.Stronghold.Grain == 0 {
			h.hungry = true
			continue
		}
		w.Stronghold.Grain--
		h.hungry, h.unfed, h.eat = false, false, 0
		if h.Stall == "no grain" {
			h.Stall = ""
		}
	}
}
