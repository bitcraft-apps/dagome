package sim

import "testing"

const houseNearWoods = `
FFFFF.
......
......
......
......
`

func idleWorld(t *testing.T, logs, grain int) (*World, Point) {
	t.Helper()
	m, err := Parse(houseNearWoods)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{2, 2}, Logs: logs, Grain: grain}}
	house := Point{0, 1}
	if err := w.PlaceHouse(house); err != nil {
		t.Fatal(err)
	}
	return w, house
}

func TestNewHouseHasNoJob(t *testing.T) {
	w, house := idleWorld(t, StartingLogs, StartingGrain)
	h, k := w.Houses[0], w.Workers[0]
	if h.Kind != NoJob || h.Stall != "no job" {
		t.Fatalf("new house: kind %v, stall %q; want no job and %q", h.Kind, h.Stall, "no job")
	}
	if k.Tile != house || k.HasTarget || k.Carrying != Nothing {
		t.Fatalf("new household: on %v target %v (%v) carrying %v; want him home and idle", k.Tile, k.Target, k.HasTarget, k.Carrying)
	}
	for range EatTicks {
		w.Tick()
	}
	if w.Stronghold.Logs != StartingLogs-HouseCost {
		t.Errorf("idle house delivered logs: stock %d, want %d", w.Stronghold.Logs, StartingLogs-HouseCost)
	}
	if h := w.Houses[0]; h.Kind != NoJob || h.Stall != "no job" || w.Workers[0].Tile != house {
		t.Errorf("after %d ticks: kind %v, stall %q, worker on %v; want still idle at home", EatTicks, h.Kind, h.Stall, w.Workers[0].Tile)
	}
}

func TestIdleHouseEats(t *testing.T) {
	w, _ := idleWorld(t, HouseCost, 2)
	tick := func(n int) {
		for range n {
			w.Tick()
		}
	}
	tick(EatTicks - 1)
	if got := w.Stronghold.Grain; got != 2 {
		t.Fatalf("after %d ticks: %d grain, want 2", EatTicks-1, got)
	}
	tick(1)
	if got := w.Stronghold.Grain; got != 1 {
		t.Fatalf("after %d ticks: %d grain, want 1", EatTicks, got)
	}
	tick(EatTicks)
	if got := w.Stronghold.Grain; got != 0 {
		t.Fatalf("after %d ticks: %d grain, want 0", 2*EatTicks, got)
	}
	if h := w.Houses[0]; h.hungry || h.Stall != "no job" {
		t.Fatalf("after eating: hungry %v, stall %q; want fed and no job", h.hungry, h.Stall)
	}
	tick(EatTicks)
	if h := w.Houses[0]; !h.hungry || h.Stall != "no grain" {
		t.Fatalf("with 0 grain: hungry %v, stall %q; want hungry and no grain", h.hungry, h.Stall)
	}
	w.Stronghold.Grain = 1
	w.Tick()
	if h, grain := w.Houses[0], w.Stronghold.Grain; h.hungry || h.Stall != "no job" || grain != 0 {
		t.Errorf("after grain arrived: hungry %v, stall %q, %d grain; want fed, no job and 0", h.hungry, h.Stall, grain)
	}
}

func TestSetJob(t *testing.T) {
	w, house := idleWorld(t, HouseCost, StartingGrain)
	want := []HouseKind{Woodcutter, Farmer, Duty, NoJob}
	for i, kind := range want {
		if !w.SetJob(house, kind) {
			t.Fatal("switching the job of the house failed")
		}
		if got := w.Houses[0].Kind; got != kind {
			t.Fatalf("job %d is %v, want %v", i+1, got, kind)
		}
	}
	if h := w.Houses[0]; h.Stall != "no job" {
		t.Errorf("after the last job: stall %q, want no job", h.Stall)
	}
	w.SetJob(house, Woodcutter)
	k := &w.Workers[0]
	k.Work = 7
	if w.SetJob(house, Woodcutter); k.Work != 7 {
		t.Errorf("setting the same job again leaves %d ticks of work, want 7", k.Work)
	}
}

func TestIdleHouseCountsAsWoodcutter(t *testing.T) {
	m, err := Parse(`
F.........
..........
..........
..........
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{3, 2}, Logs: StartingLogs, Grain: StartingGrain}}
	near, far := Point{1, 0}, Point{9, 3}
	if err := w.PlaceHouse(near); err != nil {
		t.Fatalf("placing a house near trees: %v", err)
	}
	if h := w.Houses[0]; h.Kind != NoJob {
		t.Fatalf("new house kind %v, want no job", h.Kind)
	}
	if wood := w.woodInRange(far); wood != 0 {
		t.Fatalf("%d wood in range of the far tile %v, want none", wood, far)
	}
	if err := w.PlaceHouse(far); err != nil {
		t.Fatalf("an idle house near trees did not unlock a house on open land: %v", err)
	}
	if len(w.Houses) != 2 || w.Stronghold.Logs != StartingLogs-2*HouseCost {
		t.Errorf("%d houses and %d logs, want 2 houses and %d logs", len(w.Houses), w.Stronghold.Logs, StartingLogs-2*HouseCost)
	}
	if w.DeadEnd() {
		t.Error("an idle house near trees is a dead end, want a possible woodcutter")
	}
}

func TestStuckMarker(t *testing.T) {
	w, house := idleWorld(t, 2*HouseCost, 1)
	h := &w.Houses[0]
	check := func(name string, want bool) {
		t.Helper()
		if h.Stuck() != want {
			t.Errorf("%s: marker %v with job %v and stall %q, want %v", name, h.Stuck(), h.Kind, h.Stall, want)
		}
	}
	check("a new house", true)
	w.SetJob(house, Woodcutter)
	check("a woodcutter with trees", false)
	for i := 0; w.Workers[0].Carrying != Log; i++ {
		if i == EatTicks {
			t.Fatal("the woodcutter brings no log")
		}
		w.Tick()
	}
	w.SetJob(house, NoJob)
	check("no job, but a load on the way", true)
	w.SetJob(house, Farmer)
	for w.Workers[0].Carrying != Nothing {
		w.Tick()
	}
	check("a farmer with no field", true)
	if err := w.PlaceField(Point{0, 2}); err != nil {
		t.Fatal(err)
	}
	for range 10 * TicksPerTile { // he walks home before he looks again
		w.Tick()
	}
	check("a farmer with a field", false)
	w.SetJob(house, Woodcutter)
	w.Stronghold.Grain, h.hungry = 0, true
	w.Tick()
	check("a hungry woodcutter", true)
}
