// Command dagome opens the game window. It only draws; the rules live in package sim.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/bitcraft-apps/dagome/command"
	"github.com/bitcraft-apps/dagome/sim"
)

const (
	tileSize   = 12
	walkerSize = 4
	walkerOff  = (tileSize - walkerSize) / 2 // centres the walker in its tile
	wallOff    = 1                           // shows the ground around a palisade segment
	wallSize   = tileSize - 2*wallOff
)

var colors = map[sim.Terrain]color.RGBA{
	sim.Grass:  {0x6a, 0xa8, 0x4f, 0xff},
	sim.Forest: {0x1f, 0x5a, 0x2a, 0xff},
	sim.Water:  {0x2f, 0x6f, 0xc8, 0xff},
}

var (
	strongholdFill = color.RGBA{0x8b, 0x5a, 0x2b, 0xff}
	outline        = color.RGBA{0x2a, 0x1a, 0x0d, 0xff}
	houseFill      = color.RGBA{0xb8, 0x96, 0x0b, 0xff} // dark yellow
	cutterFill     = color.RGBA{0xf0, 0xf0, 0xf0, 0xff} // white
	farmFill       = color.RGBA{0xc8, 0x6a, 0x2a, 0xff} // orange
	dutyFill       = color.RGBA{0x8e, 0x5b, 0xb5, 0xff} // purple
	fieldFill      = color.RGBA{0xa0, 0x7c, 0x48, 0xff} // tilled earth
	grainFill      = color.RGBA{0xf5, 0xc8, 0x28, 0xff} // yellow
	logFill        = color.RGBA{0x6b, 0x3e, 0x1e, 0xff} // brown
	palisadeFill   = color.RGBA{0x5a, 0x3a, 0x1e, 0xff} // dark brown
	gateFill       = color.RGBA{0xd9, 0xb3, 0x7a, 0xff} // light tan
)

// msgFrames is how long a placement error stays on screen: 2 s at 60 frames per second.
const msgFrames = 120

var walkerColors = map[sim.Kind]color.RGBA{
	sim.StressUnit:    {0xe8, 0x3a, 0x2e, 0xff},
	sim.StressCarrier: {0xf5, 0xd0, 0x40, 0xff},
}

var speedLabels = map[sim.Speed]string{
	sim.Paused:  "paused",
	sim.Speed1x: "1x",
	sim.Speed2x: "2x",
	sim.Speed4x: "4x",
}

var speedKeys = []struct {
	key   ebiten.Key
	speed sim.Speed
}{
	{ebiten.Key1, sim.Speed1x},
	{ebiten.Key2, sim.Speed2x},
	{ebiten.Key3, sim.Speed4x},
}

// controls tells the player what the mouse and the keys do.
var controls = fmt.Sprintf(`left click: build a house for %d logs
on a house, cycle its job: no job, woodcutter, farmer, stronghold duty, no job
after each delivery a woodcutter chops the wood nearest the stronghold within %d tiles of his house
right click: place a field
each farmer works one placed field; worn-out fields renew automatically
Space: pause or resume   1, 2, 3: speed 1x, 2x, 4x`, sim.HouseCost, sim.WorkRange)

type game struct {
	w       *sim.World
	terrain *ebiten.Image // the map, redrawn only when a tile changes
	drawn   []sim.Terrain // the tiles in terrain
	msg     string        // the last placement error
	msgLeft int           // frames until msg is hidden
	resume  sim.Speed     // the speed Space goes back to; never Paused
}

func (g *game) Update() error {
	g.keys()
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft) {
		if p := cursorTile(); !g.w.SwitchJob(p) {
			g.show(g.w.PlaceHouse(p))
		}
	}
	if inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight) {
		g.show(g.w.PlaceField(cursorTile()))
	}
	if g.msgLeft > 0 {
		g.msgLeft--
	}
	g.w.Frame()
	return nil
}

func cursorTile() sim.Point {
	x, y := ebiten.CursorPosition()
	return sim.Point{X: x / tileSize, Y: y / tileSize}
}

// show puts a placement error on screen. A nil error, from a placement that
// succeeded, hides the last one.
func (g *game) show(err error) {
	if err != nil {
		g.msg, g.msgLeft = err.Error(), msgFrames
	} else {
		g.msgLeft = 0
	}
}

// keys pauses and resumes with Space and sets the speed with 1, 2 and 3.
func (g *game) keys() {
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		if g.w.Speed == sim.Paused {
			g.w.Speed = g.resume
		} else {
			g.resume, g.w.Speed = g.w.Speed, sim.Paused
		}
	}
	for _, k := range speedKeys {
		if inpututil.IsKeyJustPressed(k.key) {
			g.resume, g.w.Speed = k.speed, k.speed
		}
	}
}

func (g *game) Draw(screen *ebiten.Image) {
	if m := g.w.Map; !slices.Equal(g.drawn, m.Tiles) {
		g.drawn = slices.Clone(m.Tiles)
		if g.terrain == nil {
			g.terrain = ebiten.NewImage(m.W*tileSize, m.H*tileSize)
		}
		for i, t := range m.Tiles {
			x, y := i%m.W*tileSize, i/m.W*tileSize
			r := image.Rect(x, y, x+tileSize, y+tileSize)
			g.terrain.SubImage(r).(*ebiten.Image).Fill(colors[t])
		}
	}
	screen.DrawImage(g.terrain, nil)
	sx, sy := float32(g.w.Stronghold.Tile.X*tileSize), float32(g.w.Stronghold.Tile.Y*tileSize)
	const ss = sim.StrongholdSize * tileSize
	vector.FillRect(screen, sx, sy, ss, ss, strongholdFill, false)
	vector.StrokeRect(screen, sx+0.5, sy+0.5, ss-1, ss-1, 1, outline, false) // 1 px inside the square
	gate := g.w.Stronghold.Gate()
	for _, p := range g.w.Palisade {
		x, y := float32(p.X*tileSize+wallOff), float32(p.Y*tileSize+wallOff)
		fill := palisadeFill
		if slices.Contains(gate, p) {
			fill = gateFill
		}
		vector.FillRect(screen, x, y, wallSize, wallSize, fill, false)
		vector.StrokeRect(screen, x+0.5, y+0.5, wallSize-1, wallSize-1, 1, outline, false)
	}
	status := g.w.Status()
	lines := strings.Count(status, "\n") + 1
	ebitenutil.DebugPrintAt(screen, status, int(sx), int(sy)-tileSize-16*lines) // above the palisade
	for _, f := range g.w.Fields {
		vector.FillRect(screen, float32(f.Tile.X*tileSize), float32(f.Tile.Y*tileSize), tileSize, tileSize, fieldFill, false)
		ebitenutil.DebugPrintAt(screen, fmt.Sprint(f.Harvests), f.Tile.X*tileSize+3, f.Tile.Y*tileSize-16)
	}
	for _, h := range g.w.Houses {
		hx, hy := float32(h.Tile.X*tileSize), float32(h.Tile.Y*tileSize)
		fill := houseFill
		switch h.Kind {
		case sim.Farmer:
			fill = farmFill
		case sim.Duty:
			fill = dutyFill
		}
		vector.FillRect(screen, hx, hy, tileSize, tileSize, fill, false)
		vector.StrokeRect(screen, hx+0.5, hy+0.5, tileSize-1, tileSize-1, 1, outline, false)
		if h.Stall != "" {
			// Under the house, but kept on screen at the map's edges. A debug
			// character is 6×16 px.
			b := screen.Bounds()
			x := min(max(h.Tile.X*tileSize-12, 0), b.Dx()-6*len(h.Stall))
			y := min((h.Tile.Y+1)*tileSize, b.Dy()-16)
			ebitenutil.DebugPrintAt(screen, h.Stall, x, y)
		}
	}
	for i, k := range g.w.Workers {
		x, y := between(k.Tile, k.Path, k.Progress)
		cx, cy := (x+0.5)*tileSize, (y+0.5)*tileSize
		vector.FillCircle(screen, cx, cy, tileSize/3, cutterFill, true)
		switch k.Carrying {
		case sim.Log:
			vector.FillCircle(screen, cx, cy, tileSize/6, logFill, true)
		case sim.PalisadeLogs:
			vector.FillCircle(screen, cx-tileSize/6, cy, tileSize/6, logFill, true)
			vector.FillCircle(screen, cx+tileSize/6, cy, tileSize/6, logFill, true)
		case sim.Grain:
			vector.FillCircle(screen, cx, cy, tileSize/6, grainFill, true)
		}
		if k.Working() && g.w.Houses[i].Kind == sim.Woodcutter {
			m := g.w.Map
			wood := m.Wood[k.Tile.Y*m.W+k.Tile.X]
			ebitenutil.DebugPrintAt(screen, fmt.Sprint(wood), k.Tile.X*tileSize+3, k.Tile.Y*tileSize-16)
		}
	}
	for _, wk := range g.w.Walkers {
		x, y := between(wk.Tile, wk.Path, wk.Progress)
		vector.FillRect(screen, x*tileSize+walkerOff, y*tileSize+walkerOff, walkerSize, walkerSize, walkerColors[wk.Kind], false)
	}
	ebitenutil.DebugPrint(screen, fmt.Sprintf("FPS: %.1f\nTPS: %.1f\nSpeed: %s",
		ebiten.ActualFPS(), ebiten.ActualTPS(), speedLabels[g.w.Speed]))
	ebitenutil.DebugPrintAt(screen, controls, 100, 0) // right of the FPS, TPS and speed
	if g.msgLeft > 0 {
		ebitenutil.DebugPrintAt(screen, g.msg, 4, screen.Bounds().Dy()-20)
	}
}

// between returns the position in tiles of something on tile that has
// walked progress ticks towards path[0]: part of the way to the next tile.
func between(tile sim.Point, path []sim.Point, progress int) (x, y float32) {
	x, y = float32(tile.X), float32(tile.Y)
	if len(path) > 0 {
		f := float32(progress) / sim.TicksPerTile
		x += f * float32(path[0].X-tile.X)
		y += f * float32(path[0].Y-tile.Y)
	}
	return x, y
}

func (g *game) Layout(int, int) (int, int) {
	return g.w.Map.W * tileSize, g.w.Map.H * tileSize
}

// picture is a game that saves one frame to file and ends.
type picture struct {
	*game
	file string
}

func (p picture) Update() error {
	img := ebiten.NewImage(p.Layout(0, 0))
	p.Draw(img)
	f, err := os.Create(p.file)
	if err != nil {
		return err
	}
	defer f.Close()
	if err := png.Encode(f, img); err != nil {
		return err
	}
	return ebiten.Termination
}

// play runs the text commands from in, one per line. A refused placement shows
// its reason, as a click does, until a later command succeeds. It is logged too,
// because the picture does not show it then.
func (g *game) play(in io.Reader) error {
	lines := bufio.NewScanner(in)
	for lines.Scan() {
		err := command.Run(g.w, lines.Text())
		if err == command.ErrUnknown || err == command.ErrNoHouse {
			return fmt.Errorf("%q: %w", lines.Text(), err)
		}
		if err != nil {
			log.Printf("%q: %v", lines.Text(), err)
		}
		g.show(err)
	}
	return lines.Err()
}

func main() {
	stress := flag.Bool("stress", false, "show the 400 stress-test walkers")
	file := flag.String("picture", "", "play textplay commands from the standard input, save the window to this PNG file and quit")
	flag.Parse()
	w := sim.NewWorld(1)
	if *stress {
		w.AddStressWalkers()
	}
	g := &game{w: w, resume: sim.Speed1x}
	var run ebiten.Game = g
	if *file != "" {
		if err := g.play(os.Stdin); err != nil {
			log.Fatal(err)
		}
		run = picture{g, *file}
	}
	ebiten.SetWindowTitle("Dagome")
	ebiten.SetWindowSize(w.Map.W*tileSize, w.Map.H*tileSize)
	if err := ebiten.RunGame(run); err != nil {
		log.Fatal(err)
	}
}
