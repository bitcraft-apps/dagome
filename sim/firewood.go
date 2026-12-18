package sim

// FirewoodTicks is how many ticks the stronghold needs to burn one log.
const FirewoodTicks = 60

// burnFirewood burns one log every FirewoodTicks ticks in the stronghold's
// hearth and bread oven. With no logs the hearth stops.
func (w *World) burnFirewood() {
	if w.Stronghold.Logs == 0 {
		return
	}
	if w.firewoodProgress++; w.firewoodProgress < FirewoodTicks {
		return
	}
	w.firewoodProgress = 0
	w.Stronghold.Logs--
}
