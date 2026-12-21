package sim

import (
	"fmt"
	"slices"
)

// FieldHarvests is how many harvests a field yields before it turns back to grass.
const FieldHarvests = 3

// HarvestTicks is how many ticks a farmer works a field for one harvest.
const HarvestTicks = 1800

// HarvestGrain is how much grain one harvest brings to the stronghold. A farmer
// working fields a few tiles out then feeds about two households.
const HarvestGrain = 4

// FieldNoticeTicks is how long a field renewal or hold reset notice stays on screen: 20 s at 1x.
const FieldNoticeTicks = 20 * TicksPerSecond

// FieldRule tells the player how farmers use and renew fields.
const FieldRule = "each farmer works any free placed field first; a worn-out field renews only when no placed field is free"

// noFreeField is the stall of a farmer when other farmers work every field, or none stands.
const noFreeField = "no free field left: place one; any farmer works any field"

// Field is a tilled tile. The terrain under it stays grass.
type Field struct {
	Tile     Point
	Harvests int // harvests left
}

// PlaceField adds a field at p. It returns an error and adds nothing if p is not free grass.
func (w *World) PlaceField(p Point) error {
	if err := w.checkFree(p); err != nil {
		return err
	}
	w.Fields = append(w.Fields, Field{Tile: p, Harvests: FieldHarvests})
	return nil
}

// fieldAt returns the index of the field at p, or -1 if none lies there.
func (w *World) fieldAt(p Point) int {
	return slices.IndexFunc(w.Fields, func(f Field) bool { return f.Tile == p })
}

// farm moves k, the farmer of house h, one tick forward at the end of his path:
// work the field he stands on and carry the harvest away, or look for a field.
func (w *World) farm(k *Worker, h *House) {
	i := w.fieldAt(k.Target)
	if !k.Working() || i < 0 { // another farmer may have worn it out
		w.findWork(k, h)
		return
	}
	if k.Work++; k.Work < HarvestTicks {
		return
	}
	k.Work = 0
	if w.Fields[i].Harvests--; w.Fields[i].Harvests == 0 {
		worn := w.Fields[i].Tile
		w.Fields = slices.Delete(w.Fields, i, i+1)
		if w.Selected != nil && *w.Selected == worn {
			w.Selected = nil
		}
		p, ok := w.nearestField(h, k)
		suffix := ""
		if ok {
			suffix = fmt.Sprintf("; moves to field %d,%d", p.X, p.Y)
		} else {
			p, ok = w.renewField(h, worn)
			if ok {
				suffix = fmt.Sprintf("; new field tilled at %d,%d", p.X, p.Y)
			} else {
				suffix = "; no free tile for a new field"
			}
		}
		w.FieldNotice = fmt.Sprintf("field %d,%d wore out%s", worn.X, worn.Y, suffix)
		w.fieldNoticeUntil = w.Ticks + FieldNoticeTicks
		if ok {
			k.Target, k.HasTarget = p, true // claim it before the haul
		}
	}
	w.haul(k, Grain)
}

// renewField tills a new field for the farmer household h on the free grass
// tile nearest to its house, other than the tile just worn out.
func (w *World) renewField(h *House, worn Point) (Point, bool) {
	best, ok := Point{}, false
	for y := range w.Map.H {
		for x := range w.Map.W {
			p := Point{x, y}
			if p == worn || w.checkFree(p) != nil {
				continue
			}
			if !ok || manhattan(h.Tile, p) < manhattan(h.Tile, best) {
				best, ok = p, true
			}
		}
	}
	if !ok {
		return Point{}, false
	}
	if err := w.PlaceField(best); err != nil {
		// The scan just checked this tile, so this should not happen; show the
		// reason instead of dropping it.
		h.Stall = err.Error()
		return Point{}, false
	}
	return best, true
}

// fieldTaken reports whether a farmer household other than k has claimed the
// field at p.
func (w *World) fieldTaken(k *Worker, p Point) bool {
	for i := range w.Workers {
		o := &w.Workers[i]
		if o != k && w.Houses[i].Kind == Farmer && o.HasTarget && o.Target == p {
			return true
		}
	}
	return false
}

// nearestField returns the field nearest to house h that no other farmer
// household has claimed. On a tie the one placed first wins.
func (w *World) nearestField(h *House, k *Worker) (p Point, ok bool) {
	for _, f := range w.Fields {
		if w.fieldTaken(k, f.Tile) {
			continue
		}
		if !ok || manhattan(h.Tile, f.Tile) < manhattan(h.Tile, p) {
			p, ok = f.Tile, true
		}
	}
	return p, ok
}
