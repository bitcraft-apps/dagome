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

	"github.com/ebitenui/ebitenui"
	uiimage "github.com/ebitenui/ebitenui/image"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"golang.org/x/image/font/basicfont"

	"github.com/bitcraft-apps/dagome/command"
	"github.com/bitcraft-apps/dagome/sim"
)

const (
	tileSize   = 12
	walkerSize = 4
	walkerOff  = (tileSize - walkerSize) / 2 // centres the walker in its tile
	wallOff    = 1                           // shows the ground around a palisade segment
	wallSize   = tileSize - 2*wallOff
	panelWidth = 288 // the panel at the right side of the map
	panelPad   = 8   // the empty edge inside the panel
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
	selectedLine   = color.RGBA{0x40, 0xf0, 0xff, 0xff} // cyan
	signFill       = color.RGBA{0xc8, 0x10, 0x10, 0xff} // red
	panelFill      = color.RGBA{0x24, 0x20, 0x1c, 0xff} // near black
)

// jobImage and currentJobImage are the looks of a job button in the panel, the
// second one for the job that the selected house has.
var (
	jobImage = &widget.ButtonImage{
		Idle:    uiimage.NewNineSliceColor(color.RGBA{0x4a, 0x42, 0x3a, 0xff}),
		Hover:   uiimage.NewNineSliceColor(color.RGBA{0x62, 0x58, 0x4e, 0xff}),
		Pressed: uiimage.NewNineSliceColor(strongholdFill),
	}
	currentJobImage = &widget.ButtonImage{Idle: jobImage.Pressed, Pressed: jobImage.Pressed}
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
on a house or field: select it; a house gets its job here
Esc: clear the selection
right click: place a field
Space: pause or resume
1, 2, 3: speed 1x, 2x, 4x`, sim.HouseCost)

type game struct {
	w       *sim.World
	terrain *ebiten.Image     // the map, redrawn only when a tile changes
	drawn   []sim.Terrain     // the tiles in terrain
	msg     string            // the last placement error
	msgLeft int               // frames until msg is hidden
	resume  sim.Speed         // the speed Space goes back to; never Paused
	ui      *ebitenui.UI      // the panel
	facts   *widget.Text      // the text at the top of the panel, set before each frame
	jobs    *widget.Container // the job buttons, shown while a house is selected
	buttons []*widget.Button  // one for each job, in the order of sim.HouseKind
}

// newGame returns a game that shows w, with the job buttons and the controls at the
// bottom of the panel.
func newGame(w *sim.World) *game {
	var face text.Face = text.NewGoXFace(basicfont.Face7x13)
	label := func(s string) *widget.Text {
		return widget.NewText(widget.TextOpts.Text(s, &face, color.White), widget.TextOpts.MaxWidth(panelWidth-2*panelPad))
	}
	g := &game{w: w, resume: sim.Speed1x, facts: label("")}
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1),
		widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true, false, false}),
		widget.GridLayoutOpts.Spacing(0, panelPad),
		widget.GridLayoutOpts.Padding(&widget.Insets{Left: w.Map.W*tileSize + panelPad, Right: panelPad, Top: panelPad, Bottom: panelPad}),
	)))
	g.jobs = widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1),
		widget.GridLayoutOpts.Stretch([]bool{true}, nil),
		widget.GridLayoutOpts.Spacing(0, 2),
	)))
	for job := sim.NoJob; job <= sim.Duty; job++ {
		b := widget.NewButton(
			widget.ButtonOpts.Image(jobImage),
			widget.ButtonOpts.Text(job.String(), &face, &widget.ButtonTextColor{Idle: color.White}),
			widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(4)),
			widget.ButtonOpts.DisableDefaultKeys(), // Space pauses the game
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) {
				if h := g.w.SelectedHouse(); h != nil { // Esc may clear it in the same frame
					g.w.SetJob(h.Tile, job)
				}
			}),
		)
		g.buttons = append(g.buttons, b)
		g.jobs.AddChild(b)
	}
	root.AddChild(g.facts, g.jobs, label(strings.ReplaceAll(controls, "\n", "\n\n"))) // the lines wrap, so set them apart
	g.ui = &ebitenui.UI{Container: root}
	return g
}

func (g *game) Update() error {
	g.keys()
	for _, b := range []ebiten.MouseButton{ebiten.MouseButtonLeft, ebiten.MouseButtonRight} {
		if inpututil.IsMouseButtonJustPressed(b) {
			x, y := ebiten.CursorPosition()
			g.click(b, x, y)
		}
	}
	g.ui.Update()
	if g.msgLeft > 0 {
		g.msgLeft--
	}
	g.w.Frame()
	return nil
}

// click does what button b does at x, y in the window. A click in the panel does nothing.
func (g *game) click(b ebiten.MouseButton, x, y int) {
	if x >= g.w.Map.W*tileSize {
		return
	}
	p := sim.Point{X: x / tileSize, Y: y / tileSize}
	if b == ebiten.MouseButtonRight {
		g.show(g.w.PlaceField(p))
	} else if !g.w.Select(p) {
		g.show(g.w.PlaceHouse(p))
	}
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

// keys pauses and resumes with Space, sets the speed with 1, 2 and 3 and clears
// the selection with Esc.
func (g *game) keys() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.w.Selected = nil
	}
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
	for _, f := range g.w.Fields {
		vector.FillRect(screen, float32(f.Tile.X*tileSize), float32(f.Tile.Y*tileSize), tileSize, tileSize, fieldFill, false)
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
	}
	if p := g.w.Selected; p != nil { // after all houses, so that no neighbour covers it
		vector.StrokeRect(screen, float32(p.X*tileSize), float32(p.Y*tileSize), tileSize, tileSize, 2, selectedLine, false)
	}
	for _, k := range g.w.Workers {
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
	}
	for _, h := range g.w.Houses { // after the workers: an idle one stands on his house
		if h.Stuck() {
			drawSign(screen, float32(h.Tile.X*tileSize), float32(h.Tile.Y*tileSize))
		}
	}
	for _, wk := range g.w.Walkers {
		x, y := between(wk.Tile, wk.Path, wk.Progress)
		vector.FillRect(screen, x*tileSize+walkerOff, y*tileSize+walkerOff, walkerSize, walkerSize, walkerColors[wk.Kind], false)
	}
	px := float32(g.w.Map.W * tileSize)
	vector.FillRect(screen, px, 0, panelWidth, float32(screen.Bounds().Dy()), panelFill, false)
	g.setPanel()
	g.ui.Draw(screen)
}

// drawSign draws a "!" inside the tile at x, y, so that it stays on the map at the
// edges and covers no neighbour. The colour of the house shows at both sides.
func drawSign(screen *ebiten.Image, x, y float32) {
	vector.FillRect(screen, x+3, y+1, 6, 10, signFill, false)
	vector.FillRect(screen, x+5, y+2, 2, 5, color.White, false)
	vector.FillRect(screen, x+5, y+8, 2, 2, color.White, false)
}

// setPanel sets the text of the panel and shows the job buttons for the selected
// house, if there is one.
func (g *game) setPanel() {
	g.facts.Label = g.panelText()
	h := g.w.SelectedHouse()
	if h == nil {
		g.jobs.GetWidget().SetVisibility(widget.Visibility_Hide_Blocking)
		return
	}
	g.jobs.GetWidget().SetVisibility(widget.Visibility_Show)
	for job, b := range g.buttons {
		if sim.HouseKind(job) == h.Kind {
			b.SetImage(currentJobImage)
		} else {
			b.SetImage(jobImage)
		}
	}
}

// panelText returns what the panel shows above the controls. The frame rates
// matter only in the stress test.
func (g *game) panelText() string {
	s := "speed " + speedLabels[g.w.Speed] + "\n" + g.w.Status()
	if len(g.w.Walkers) > 0 {
		s = fmt.Sprintf("FPS %.1f\nTPS %.1f\n", ebiten.ActualFPS(), ebiten.ActualTPS()) + s
	}
	if g.msgLeft > 0 {
		s += "\n\n" + g.msg
	}
	return s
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
	return g.w.Map.W*tileSize + panelWidth, g.w.Map.H * tileSize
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
		if err == command.ErrUnknown || err == command.ErrNoHouse || err == command.ErrNothing {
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
	g := newGame(w)
	var run ebiten.Game = g
	if *file != "" {
		if err := g.play(os.Stdin); err != nil {
			log.Fatal(err)
		}
		run = picture{g, *file}
	}
	ebiten.SetWindowTitle("Dagome")
	ebiten.SetWindowSize(g.Layout(0, 0))
	if err := ebiten.RunGame(run); err != nil {
		log.Fatal(err)
	}
}
