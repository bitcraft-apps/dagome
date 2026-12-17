// Package sim holds the game rules. It must not import ebiten or any graphics package.
package sim

import (
	"fmt"
	"strings"
)

// Terrain is the type of one map tile.
type Terrain uint8

const (
	Grass Terrain = iota
	Forest
	Water
)

// StartMap is the 16×16 start map. '.' = grass, 'F' = forest, '~' = water.
const StartMap = `
................
..FFF.......~...
.FFFFF......~...
..FFF......~~...
...........~....
..........~~....
..........~.....
.........~~.....
.........~......
........~~......
....FF..~.......
...FFFF.~.......
...FFF.~~.......
.......~........
......~~........
......~.........
`

// Map is a grid of tiles, stored row by row.
type Map struct {
	W, H  int
	Tiles []Terrain
}

// Parse reads a map from text lines. All lines must have the same length.
// Empty lines at the start and end are ignored.
func Parse(s string) (Map, error) {
	lines := strings.Split(strings.Trim(s, "\n"), "\n")
	m := Map{W: len(lines[0]), H: len(lines)}
	for y, line := range lines {
		if len(line) != m.W {
			return Map{}, fmt.Errorf("line %d: length %d, want %d", y+1, len(line), m.W)
		}
		for x, c := range line {
			var t Terrain
			switch c {
			case '.':
				t = Grass
			case 'F':
				t = Forest
			case '~':
				t = Water
			default:
				return Map{}, fmt.Errorf("line %d, column %d: unknown character %q", y+1, x+1, c)
			}
			m.Tiles = append(m.Tiles, t)
		}
	}
	return m, nil
}
