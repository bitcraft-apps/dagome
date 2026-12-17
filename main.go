// Command dagome opens the game window. It only draws; the rules live in package sim.
package main

import (
	"image"
	"image/color"
	"log"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/bitcraft-apps/dagome/sim"
)

const tileSize = 32

var colors = map[sim.Terrain]color.RGBA{
	sim.Grass:  {0x6a, 0xa8, 0x4f, 0xff},
	sim.Forest: {0x1f, 0x5a, 0x2a, 0xff},
	sim.Water:  {0x2f, 0x6f, 0xc8, 0xff},
}

type game struct {
	m sim.Map
}

func (g *game) Update() error { return nil }

func (g *game) Draw(screen *ebiten.Image) {
	for i, t := range g.m.Tiles {
		x, y := i%g.m.W*tileSize, i/g.m.W*tileSize
		r := image.Rect(x, y, x+tileSize, y+tileSize)
		screen.SubImage(r).(*ebiten.Image).Fill(colors[t])
	}
}

func (g *game) Layout(int, int) (int, int) {
	return g.m.W * tileSize, g.m.H * tileSize
}

func main() {
	m, err := sim.Parse(sim.StartMap)
	if err != nil {
		log.Fatal(err)
	}
	ebiten.SetWindowTitle("Dagome")
	ebiten.SetWindowSize(m.W*tileSize, m.H*tileSize)
	if err := ebiten.RunGame(&game{m: m}); err != nil {
		log.Fatal(err)
	}
}
