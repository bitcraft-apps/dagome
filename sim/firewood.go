package sim

// FirewoodTicks is how many ticks the stronghold needs to burn one log.
const FirewoodTicks = 120

// burnFirewood burns one log every FirewoodTicks ticks in the stronghold's
// hearth and bread oven. It stops at HouseCost logs, to leave the price
// of a house.
func (w *World) burnFirewood() {
	if w.Stronghold.Logs <= HouseCost {
		return
	}
	if w.firewoodProgress++; w.firewoodProgress < FirewoodTicks {
		return
	}
	w.firewoodProgress = 0
	w.Stronghold.Logs--
}
