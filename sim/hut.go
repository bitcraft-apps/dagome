package sim

import (
	"errors"
	"fmt"
)

// HutKind tells what a hut does. Woodcutter is the only kind for now.
type HutKind uint8

const Woodcutter HutKind = iota

// Hut is a building that covers one tile.
type Hut struct {
	Kind HutKind
	Tile Point
}

// PlaceHut adds a woodcutter hut at p. It returns an error and adds nothing
// if p is outside the map, water, forest, under the gród or under another hut.
func (w *World) PlaceHut(p Point) error {
	m := w.Map
	switch {
	case p.X < 0 || p.Y < 0 || p.X >= m.W || p.Y >= m.H:
		return fmt.Errorf("tile %d,%d is outside the map", p.X, p.Y)
	case m.Tiles[p.Y*m.W+p.X] == Water:
		return errors.New("cannot build on water")
	case m.Tiles[p.Y*m.W+p.X] == Forest:
		return errors.New("cannot build on forest")
	case p.X >= w.Grod.Tile.X && p.X < w.Grod.Tile.X+GrodSize &&
		p.Y >= w.Grod.Tile.Y && p.Y < w.Grod.Tile.Y+GrodSize:
		return errors.New("the gród stands here")
	}
	for _, h := range w.Huts {
		if h.Tile == p {
			return errors.New("a hut stands here")
		}
	}
	w.Huts = append(w.Huts, Hut{Woodcutter, p})
	return nil
}
