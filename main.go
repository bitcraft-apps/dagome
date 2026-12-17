// Command dagome opens the game window. It only draws; the rules live in package sim.
package main

import (
	"fmt"
	"image"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/bitcraft-apps/dagome/sim"
)

const (
	tileSize   = 12
	walkerSize = 4
	walkerOff  = (tileSize - walkerSize) / 2 // centres the walker in its tile
)

var colors = map[sim.Terrain]color.RGBA{
	sim.Grass:  {0x6a, 0xa8, 0x4f, 0xff},
	sim.Forest: {0x1f, 0x5a, 0x2a, 0xff},
	sim.Water:  {0x2f, 0x6f, 0xc8, 0xff},
}

var walkerColors = map[sim.Kind]color.RGBA{
	sim.Unit:    {0xe8, 0x3a, 0x2e, 0xff},
	sim.Carrier: {0xf5, 0xd0, 0x40, 0xff},
}

type game struct {
	w       *sim.World
	terrain *ebiten.Image // the map does not change, so it is drawn once
}

func (g *game) Update() error {
	g.w.Tick()
	return nil
}

func (g *game) Draw(screen *ebiten.Image) {
	if g.terrain == nil {
		m := g.w.Map
		g.terrain = ebiten.NewImage(m.W*tileSize, m.H*tileSize)
		for i, t := range m.Tiles {
			x, y := i%m.W*tileSize, i/m.W*tileSize
			r := image.Rect(x, y, x+tileSize, y+tileSize)
			g.terrain.SubImage(r).(*ebiten.Image).Fill(colors[t])
		}
	}
	screen.DrawImage(g.terrain, nil)
	for _, wk := range g.w.Walkers {
		// Between two tiles, draw the walker part of the way to the next one.
		x, y := float32(wk.Tile.X), float32(wk.Tile.Y)
		if len(wk.Path) > 0 {
			f := float32(wk.Progress) / sim.TicksPerTile
			x += f * float32(wk.Path[0].X-wk.Tile.X)
			y += f * float32(wk.Path[0].Y-wk.Tile.Y)
		}
		vector.FillRect(screen, x*tileSize+walkerOff, y*tileSize+walkerOff, walkerSize, walkerSize, walkerColors[wk.Kind], false)
	}
	ebitenutil.DebugPrint(screen, fmt.Sprintf("FPS: %.1f\nTPS: %.1f", ebiten.ActualFPS(), ebiten.ActualTPS()))
}

func (g *game) Layout(int, int) (int, int) {
	return g.w.Map.W * tileSize, g.w.Map.H * tileSize
}

func main() {
	w := sim.NewWorld(1)
	ebiten.SetWindowTitle("Dagome")
	ebiten.SetWindowSize(w.Map.W*tileSize, w.Map.H*tileSize)
	if err := ebiten.RunGame(&game{w: w}); err != nil {
		log.Fatal(err)
	}
}
