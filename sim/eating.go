package sim

// EatTicks is how often a household eats one grain from the stronghold granary.
const EatTicks = 450

// feed advances every household's eating timer. A household with grain in the
// granary takes one grain when its meal is due. A household that finds none
// becomes hungry: a woodcutter household stops working, while a farmer
// household keeps working. A hungry household eats as soon as grain is in the
// granary again.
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
		h.hungry, h.eat = false, 0
		if h.Stall == "no grain" {
			h.Stall = ""
		}
	}
}
