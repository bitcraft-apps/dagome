// Package command plays the game through text commands, for textplay and for the
// pictures of the game window.
package command

import (
	"errors"
	"strconv"
	"strings"

	"github.com/bitcraft-apps/dagome/sim"
)

var (
	ErrUnknown = errors.New("unknown command")
	ErrNoHouse = errors.New("no house stands here")
	ErrNothing = errors.New("no house, field, stronghold or palisade ring is here")
)

var jobs = map[string]sim.HouseKind{"none": sim.NoJob, "woodcutter": sim.Woodcutter, "farmer": sim.Farmer, "duty": sim.Duty}

// Run carries out one command on w. The error is ErrUnknown, ErrNoHouse,
// ErrNothing or the reason why w refused a placement.
func Run(w *sim.World, line string) error {
	words := strings.Fields(line)
	if len(words) == 0 {
		return ErrUnknown
	}
	var job sim.HouseKind
	if words[0] == "job" {
		last, ok := len(words)-1, false
		if job, ok = jobs[words[last]]; !ok {
			return ErrUnknown
		}
		words = words[:last]
	}
	var args []int
	for _, word := range words[1:] {
		n, err := strconv.Atoi(word)
		if err != nil {
			return ErrUnknown
		}
		args = append(args, n)
	}
	if words[0] == "wait" && len(args) == 1 && args[0] > 0 {
		for range args[0] {
			w.Tick()
		}
		return nil
	}
	if len(args) != 2 {
		return ErrUnknown
	}
	p := sim.Point{X: args[0], Y: args[1]}
	switch words[0] {
	case "house":
		return w.PlaceHouse(p)
	case "field":
		return w.PlaceField(p)
	case "job":
		if !w.SetJob(p, job) {
			return ErrNoHouse
		}
		return nil
	case "select":
		if !w.Select(p) {
			return ErrNothing
		}
		return nil
	}
	return ErrUnknown
}
