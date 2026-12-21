package sim

import (
	"fmt"
	"slices"
	"testing"
)

func TestFieldRuleMatchesBehavior(t *testing.T) {
	const want = "each farmer works any free placed field first; a worn-out field renews only when no placed field is free"
	if FieldRule != want {
		t.Errorf("FieldRule = %q, want %q", FieldRule, want)
	}
}

func TestFarmerUsesPlacedFields(t *testing.T) {
	m, err := Parse(`
................
................
................
................
..........F.....
................
................
................
................
................
................
................
`)
	if err != nil {
		t.Fatal(err)
	}
	house := Point{4, 4}
	near, far := Point{6, 4}, Point{8, 4}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 0}, Logs: HouseCost}}
	w.Palisade = palisadeRing(m, w.Stronghold)
	if err := w.PlaceHouse(house); err != nil {
		t.Fatal(err)
	}
	if err := w.PlaceField(near); err != nil {
		t.Fatal(err)
	}
	if err := w.PlaceField(far); err != nil {
		t.Fatal(err)
	}
	if !w.SetJob(house, Farmer) {
		t.Fatal("switching the house to farming failed")
	}

	workedNear, workedFar, placedGone, renewed := false, false, false, false
	const runTicks = 4*FieldHarvests*HarvestTicks + 100*TicksPerTile
	for tick := range runTicks {
		w.Tick()
		farStands := slices.ContainsFunc(w.Fields, func(f Field) bool { return f.Tile == far })
		placedStands := false
		for _, f := range w.Fields {
			if f.Tile == near || f.Tile == far {
				placedStands = true
			}
			if f.Tile == near && f.Harvests < FieldHarvests {
				workedNear = true
			}
			if f.Tile == far && f.Harvests < FieldHarvests {
				workedFar = true
			}
			if f.Tile != near && f.Tile != far && farStands {
				t.Fatalf("tick %d: tilled %v while the placed field %v still stands", tick+1, f.Tile, far)
			}
		}
		if !placedStands {
			placedGone = true
		}
		if placedGone && len(w.Fields) > 0 {
			renewed = true
		}
	}
	if !workedNear || !workedFar {
		t.Errorf("placed fields worked: near %t, far %t; want both", workedNear, workedFar)
	}
	if !renewed {
		t.Error("no new field was tilled after both placed fields wore out")
	}
}

func TestFarmersSharePlacedFields(t *testing.T) {
	m, err := Parse(`
....F...........
................
................
................
................
................
................
................
................
................
................
................
`)
	if err != nil {
		t.Fatal(err)
	}
	houses := []Point{{4, 4}, {5, 4}}
	fields := []Point{{4, 2}, {5, 2}, {10, 8}}
	w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 0}, Logs: StartingLogs}}
	w.Palisade = palisadeRing(m, w.Stronghold)
	for _, p := range houses {
		if err := w.PlaceHouse(p); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range fields {
		if err := w.PlaceField(p); err != nil {
			t.Fatal(err)
		}
	}
	for _, p := range houses {
		if !w.SetJob(p, Farmer) {
			t.Fatal("switching the house to farming failed")
		}
	}

	for tick := range 4*FieldHarvests*HarvestTicks + 100*TicksPerTile {
		w.Tick()
		for i, h := range w.Houses {
			if h.Stall == noFreeField {
				t.Fatalf("tick %d: house %d at %v shows no field, fields %v", tick+1, i, h.Tile, w.Fields)
			}
		}
	}
}

func TestFarmerRenewsField(t *testing.T) {
	t.Run("keeps harvesting", func(t *testing.T) {
		m, err := Parse(`
................
................
................
................
..........F.....
................
................
................
................
................
................
................
`)
		if err != nil {
			t.Fatal(err)
		}
		house := Point{4, 4}
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 0}, Logs: HouseCost}}
		w.Palisade = palisadeRing(m, w.Stronghold) // keep the palisade from spending the logs
		if err := w.PlaceHouse(house); err != nil {
			t.Fatal(err)
		}
		if err := w.PlaceField(Point{6, 4}); err != nil {
			t.Fatal(err)
		}
		if !w.SetJob(house, Farmer) {
			t.Fatal("switching the house to farming failed")
		}

		const minRenewals = 8
		const runTicks = 3 * minRenewals * FieldHarvests * HarvestTicks
		renewals, harvests := 0, 0
		prevTile, prevHarvests := w.Fields[0].Tile, w.Fields[0].Harvests
		for range runTicks {
			w.Tick()
			if len(w.Fields) != 1 {
				t.Fatalf("%d fields, want 1: %v", len(w.Fields), w.Fields)
			}
			f := w.Fields[0]
			if f.Harvests != prevHarvests {
				harvests++
			}
			if prevHarvests == 1 && f.Harvests == FieldHarvests {
				renewals++
				if f.Tile == prevTile {
					t.Fatalf("renewal %d tilled the worn-out tile %v again", renewals, prevTile)
				}
			}
			prevTile, prevHarvests = f.Tile, f.Harvests
		}
		if renewals < minRenewals {
			t.Errorf("%d renewals in %d ticks, want at least %d", renewals, runTicks, minRenewals)
		}
		if harvests < minRenewals*FieldHarvests {
			t.Errorf("%d harvests in %d ticks, want at least %d", harvests, runTicks, minRenewals*FieldHarvests)
		}
		if w.Stronghold.Grain < HarvestGrain*minRenewals {
			t.Errorf("%d grain in %d ticks, want at least %d", w.Stronghold.Grain, runTicks, HarvestGrain*minRenewals)
		}
	})

	t.Run("no free tile", func(t *testing.T) {
		m, err := Parse(`
....
....
..F~
`)
		if err != nil {
			t.Fatal(err)
		}
		house, field := Point{3, 0}, Point{3, 1}
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 0}, Logs: HouseCost}}
		w.Palisade = palisadeRing(m, w.Stronghold)
		if err := w.PlaceHouse(house); err != nil {
			t.Fatal(err)
		}
		if err := w.PlaceField(field); err != nil {
			t.Fatal(err)
		}
		if !w.SetJob(house, Farmer) {
			t.Fatal("switching the house to farming failed")
		}
		tick := func(n int) {
			for range n {
				w.Tick()
			}
		}
		tick(FieldHarvests*HarvestTicks + 100*TicksPerTile)
		if h := w.Houses[0]; h.Stall != noFreeField {
			t.Fatalf("after wearing out the only field: stall %q, want %q", h.Stall, noFreeField)
		}
		if len(w.Fields) != 0 {
			t.Fatalf("fields %v, want none", w.Fields)
		}

		if err := w.PlaceField(field); err != nil {
			t.Fatalf("placing a field again: %v", err)
		}
		grain := w.Stronghold.Grain
		const settleTicks = HarvestTicks + 20*TicksPerTile
		tick(settleTicks)
		if h, k := w.Houses[0], w.Workers[0]; h.Stall != "" || k.Target != field {
			t.Errorf("stall %q, target %v; want the farmer working %v", h.Stall, k.Target, field)
		}
		maxMeals := (settleTicks + EatTicks - 1) / EatTicks
		if w.Stronghold.Grain < grain+HarvestGrain-maxMeals || w.Stronghold.Grain > grain+HarvestGrain {
			t.Errorf("%d grain, want between %d and %d after the harvest and meals", w.Stronghold.Grain, grain+HarvestGrain-maxMeals, grain+HarvestGrain)
		}
	})

	t.Run("woodcutter", func(t *testing.T) {
		m, err := Parse(`
........
........
........
........
....F...
`)
		if err != nil {
			t.Fatal(err)
		}
		house, field := Point{5, 4}, Point{5, 3}
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 0}, Logs: HouseCost}}
		w.Palisade = palisadeRing(m, w.Stronghold)
		if err := w.PlaceHouse(house); err != nil {
			t.Fatal(err)
		}
		if err := w.PlaceField(field); err != nil {
			t.Fatal(err)
		}
		if !w.SetJob(house, Farmer) {
			t.Fatal("switching the house to farming failed")
		}
		for range 2*HarvestTicks + 20*TicksPerTile {
			w.Tick()
		}
		if !w.SetJob(house, Woodcutter) {
			t.Fatal("switching the house to woodcutting failed")
		}
		for range 20000 {
			w.Tick()
		}
		if len(w.Fields) != 1 || w.Fields[0].Tile != field {
			t.Errorf("fields %v, want only the original %v", w.Fields, field)
		}
	})
}

func TestWornFieldNoticeNamesNextField(t *testing.T) {
	newWorld := func(t *testing.T, fields ...Point) *World {
		t.Helper()
		m, err := Parse(`
................
................
................
................
..........F.....
................
................
................
................
................
................
................
`)
		if err != nil {
			t.Fatal(err)
		}
		w := &World{Map: m, Stronghold: Stronghold{Tile: Point{0, 0}, Logs: HouseCost}}
		w.Palisade = palisadeRing(m, w.Stronghold)
		if err := w.PlaceHouse(Point{4, 4}); err != nil {
			t.Fatal(err)
		}
		for _, p := range fields {
			if err := w.PlaceField(p); err != nil {
				t.Fatal(err)
			}
		}
		if !w.SetJob(Point{4, 4}, Farmer) {
			t.Fatal("switching the house to farming failed")
		}
		return w
	}
	waitForNotice := func(t *testing.T, w *World) {
		t.Helper()
		for i := 0; w.FieldNotice == ""; i++ {
			if i == 10*HarvestTicks {
				t.Fatal("no field wears out")
			}
			w.Tick()
		}
	}

	t.Run("moves to placed field", func(t *testing.T) {
		worn, next := Point{6, 4}, Point{8, 4}
		w := newWorld(t, worn, next)
		w.Fields[w.fieldAt(worn)].Harvests = 1
		waitForNotice(t, w)
		want := fmt.Sprintf("field %d,%d wore out; moves to field %d,%d", worn.X, worn.Y, next.X, next.Y)
		if w.FieldNotice != want {
			t.Errorf("notice = %q, want %q", w.FieldNotice, want)
		}
		if len(w.Fields) != 1 || w.Fields[0].Tile != next || w.Workers[0].Target != next {
			t.Errorf("fields %v, target %v; want only %v worked", w.Fields, w.Workers[0].Target, next)
		}
	})

	t.Run("tills new field", func(t *testing.T) {
		worn := Point{6, 4}
		w := newWorld(t, worn)
		w.Fields[w.fieldAt(worn)].Harvests = 1
		waitForNotice(t, w)
		if len(w.Fields) != 1 || w.Fields[0].Tile == worn {
			t.Fatalf("fields %v, want one renewed field not at %v", w.Fields, worn)
		}
		renewed := w.Fields[0].Tile
		want := fmt.Sprintf("field %d,%d wore out; new field tilled at %d,%d", worn.X, worn.Y, renewed.X, renewed.Y)
		if w.FieldNotice != want {
			t.Errorf("notice = %q, want %q", w.FieldNotice, want)
		}
	})
}

func TestWornFieldClearsSelection(t *testing.T) {
	w, house := idleWorld(t, 2*HouseCost, 100)
	worn, other := Point{0, 2}, Point{5, 4}
	for _, p := range []Point{worn, other} {
		if err := w.PlaceField(p); err != nil {
			t.Fatal(err)
		}
	}
	w.SetJob(house, Farmer)
	for _, tt := range []struct {
		selected Point
		keeps    bool
	}{{other, true}, {worn, false}} {
		w.Fields[w.fieldAt(worn)].Harvests = 1
		w.Select(tt.selected)
		for i := 0; w.fieldAt(worn) >= 0; i++ {
			if i == 10*HarvestTicks {
				t.Fatal("the field does not wear out")
			}
			w.Tick()
		}
		if got := w.Selected != nil; got != tt.keeps {
			t.Errorf("with %v selected, the worn-out field %v leaves a selection: %v, want %v", tt.selected, worn, got, tt.keeps)
		}
		if err := w.PlaceField(worn); err != nil { // for the next case
			t.Fatal(err)
		}
	}
}
