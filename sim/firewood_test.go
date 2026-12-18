package sim

import "testing"

func TestFirewood(t *testing.T) {
	w := &World{Stronghold: Stronghold{Logs: 2}}
	for tick := 1; tick <= 2*FirewoodTicks; tick++ {
		w.Tick()
		if want := 2 - tick/FirewoodTicks; w.Stronghold.Logs != want {
			t.Fatalf("after %d ticks: %d logs, want %d", tick, w.Stronghold.Logs, want)
		}
	}
	for range 2 * FirewoodTicks {
		w.Tick()
	}
	if w.Stronghold.Logs != 0 {
		t.Errorf("after the logs ran out: %d logs, want 0", w.Stronghold.Logs)
	}
}
