package sim

import "testing"

func TestFieldHarvest(t *testing.T) {
	m, err := Parse(`
..........
..........
..........
........F.
..........
..........
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 0}, Logs: 2 * HouseCost, Grain: StartingGrain}}
	w.Palisade = palisadeRing(m, w.Stronghold) // keep the palisade from spending the logs
	farm, cutter := Point{4, 4}, Point{8, 5}
	// Near and far from the house; far is the nearer one from the stronghold.
	near, far := Point{4, 2}, Point{0, 3}
	for _, p := range []Point{farm, cutter} {
		if err := w.PlaceHouse(p); err != nil {
			t.Fatal(err)
		}
	}
	w.SwitchJob(cutter)
	for _, p := range []Point{far, near} {
		if err := w.PlaceField(p); err != nil {
			t.Fatal(err)
		}
	}
	if err := w.PlaceHouse(near); err == nil {
		t.Error("placing a house on a field succeeded, want refusal")
	}
	if err := w.PlaceField(cutter); err == nil {
		t.Error("placing a field on a house succeeded, want refusal")
	}
	if !w.SwitchJob(farm) || !w.SwitchJob(farm) || w.SwitchJob(near) {
		t.Error("SwitchJob must report true on a house and false elsewhere")
	}

	k := &w.Workers[0]
	ticks := 0
	tick := func(n int) {
		for range n {
			w.Tick()
			ticks++
		}
	}
	tick(2 * TicksPerTile) // from the house to the near field
	for i := 1; i <= FieldHarvests; i++ {
		tick(HarvestTicks)
		if k.Carrying != Grain {
			t.Fatalf("harvest %d: farmer carries %v, want grain", i, k.Carrying)
		}
		if i < FieldHarvests && (len(w.Fields) != 2 || w.Fields[1].Harvests != FieldHarvests-i) {
			t.Fatalf("harvest %d: fields %v, want %d harvests left on %v", i, w.Fields, FieldHarvests-i, near)
		}
		tick(6 * TicksPerTile)          // to the stronghold
		meals := 2 * (ticks / EatTicks) // two households eat every EatTicks
		if want := StartingGrain + i*HarvestGrain - meals; w.Stronghold.Grain != want {
			t.Fatalf("harvest %d: %d grain, want %d", i, w.Stronghold.Grain, want)
		}
		if i < FieldHarvests {
			tick(6 * TicksPerTile) // back to the field
		}
	}
	tick(6 * TicksPerTile) // to the stronghold, then on to the field still standing
	if want := (Field{Tile: far, Harvests: FieldHarvests}); len(w.Fields) != 1 || w.Fields[0] != want || k.Target != far {
		t.Errorf("fields %v, target %v; want only the placed field %v the farmer is heading to", w.Fields, k.Target, want)
	}
	if err := w.checkFree(near); err != nil {
		t.Errorf("worn-out field: %v, want free grass", err)
	}
	if h, c := w.Houses[1], w.Workers[1]; h.Kind != Woodcutter || m.Wood[3*m.W+8] == TreeWood || c.Carrying == Grain {
		t.Errorf("other house is %v, its worker carries %v; want a woodcutter who chops", h.Kind, c.Carrying)
	}

	w.Fields = nil
	tick(100 * TicksPerTile)
	if h := w.Houses[0]; h.Stall != noFreeField || k.Tile != farm {
		t.Errorf("without a field: stall %q, farmer on %v; want %q, him at home", h.Stall, k.Tile, noFreeField)
	}
}

func TestFarmersSpreadOverFields(t *testing.T) {
	newWorld := func(t *testing.T) *World {
		t.Helper()
		m, err := Parse(`
....F.....
..........
..........
..........
..........
..........
..........
..........
`)
		if err != nil {
			t.Fatal(err)
		}
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 5}, Logs: StartingLogs}}
		w.Palisade = palisadeRing(m, w.Stronghold) // keep the palisade from spending the logs
		for _, p := range []Point{{4, 4}, {5, 4}} {
			if err := w.PlaceHouse(p); err != nil {
				t.Fatal(err)
			}
		}
		return w
	}
	near, far := Point{4, 2}, Point{0, 3} // both houses are nearer to near
	tick := func(w *World, n int) {
		for range n {
			w.Tick()
		}
	}

	t.Run("two fields", func(t *testing.T) {
		w := newWorld(t)
		for _, p := range []Point{near, far} {
			if err := w.PlaceField(p); err != nil {
				t.Fatal(err)
			}
		}
		if !w.SwitchJob(Point{4, 4}) || !w.SwitchJob(Point{4, 4}) || !w.SwitchJob(Point{5, 4}) || !w.SwitchJob(Point{5, 4}) {
			t.Fatal("switching both houses to farming failed")
		}
		tick(w, 6*TicksPerTile)
		a, b := w.Workers[0], w.Workers[1]
		if !a.Working() || !b.Working() || a.Target == b.Target {
			t.Errorf("workers target %v and %v, working %v and %v; want two different fields worked",
				a.Target, b.Target, a.Working(), b.Working())
		}
		if (a.Target != near || b.Target != far) && (a.Target != far || b.Target != near) {
			t.Errorf("workers target %v and %v, want %v and %v", a.Target, b.Target, near, far)
		}
	})

	t.Run("one field", func(t *testing.T) {
		w := newWorld(t)
		if err := w.PlaceField(near); err != nil {
			t.Fatal(err)
		}
		if !w.SwitchJob(Point{4, 4}) || !w.SwitchJob(Point{4, 4}) || !w.SwitchJob(Point{5, 4}) || !w.SwitchJob(Point{5, 4}) {
			t.Fatal("switching both houses to farming failed")
		}
		tick(w, 6*TicksPerTile)
		first, second := w.Workers[0], w.Workers[1]
		if !first.Working() || first.Target != near {
			t.Errorf("first worker targets %v, working %v; want %v", first.Target, first.Working(), near)
		}
		if h := w.Houses[1]; second.HasTarget || second.Tile != h.Tile || h.Stall != noFreeField {
			t.Errorf("second house: stall %q, worker at %v targeting %v (%v); want %q, him at home",
				h.Stall, second.Tile, second.Target, second.HasTarget, noFreeField)
		}

		// Switching the first household to woodcutting frees the field.
		if !w.SwitchJob(Point{4, 4}) || !w.SwitchJob(Point{4, 4}) || !w.SwitchJob(Point{4, 4}) {
			t.Fatal("switching the first house to woodcutting failed")
		}
		w.Tick()
		if h, k := w.Houses[0], w.Workers[0]; h.Kind != Woodcutter || k.Target == near {
			t.Errorf("first house kind %v, worker targets %v; want a woodcutter who left %v", h.Kind, k.Target, near)
		}
		if h, k := w.Houses[1], w.Workers[1]; !k.HasTarget || k.Target != near || h.Stall != "" {
			t.Errorf("second house: stall %q, worker targets %v (%v); want it to take the freed field %v",
				h.Stall, k.Target, k.HasTarget, near)
		}
	})
}

func TestNoFreeFieldStall(t *testing.T) {
	m, err := Parse(`
......
......
......
......
`)
	if err != nil {
		t.Fatal(err)
	}
	w := &World{Map: m, Stronghold: Stronghold{Logs: 3 * HouseCost}}
	if err := w.PlaceField(Point{4, 1}); err != nil {
		t.Fatal(err)
	}
	for _, p := range []Point{{4, 3}, {5, 3}} {
		if err := w.PlaceHouse(p); err != nil {
			t.Fatal(err)
		}
		if !w.SwitchJob(p) || !w.SwitchJob(p) {
			t.Fatal("switching the house to farming failed")
		}
	}
	if h := w.Houses[0]; h.Stall != "" {
		t.Errorf("farmer with the only field: stall %q, want none", h.Stall)
	}
	const want = "no free field left: place one; any farmer works any field"
	if h := w.Houses[1]; h.Stall != want {
		t.Errorf("farmer with every field taken: stall %q, want %q", h.Stall, want)
	}
}

func TestSwitchJobDeliversLoad(t *testing.T) {
	m, err := Parse(`
.....F
......
......
......
`)
	if err != nil {
		t.Fatal(err)
	}
	house := Point{5, 3}
	w := &World{Map: m, Stronghold: Stronghold{Logs: HouseCost}}
	if err := w.PlaceHouse(house); err != nil {
		t.Fatal(err)
	}
	w.Workers[0] = Worker{Tile: Point{0, 2}}
	w.haul(&w.Workers[0], Log)
	w.SwitchJob(house)
	w.SwitchJob(house)
	for range 2 * TicksPerTile {
		w.Tick()
	}
	if w.Stronghold.Logs != 1 || w.Stronghold.Grain != 0 {
		t.Errorf("%d logs and %d grain, want the 1 log he carried", w.Stronghold.Logs, w.Stronghold.Grain)
	}
	if h := w.Houses[0]; h.Kind != Farmer || h.Stall != noFreeField {
		t.Errorf("house kind %v, stall %q; want a farmer without a field", h.Kind, h.Stall)
	}
}
