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

	// the goal block sits at the top of the panel; the text and buttons start below it
	goalHeaderY = panelPad
	goalRowY    = goalHeaderY + 19
	goalBarY    = goalRowY + 18
	goalHintY   = goalBarY + 13
	stockY      = goalHintY + 21 // logs and grain icons below the goal block
	panelTop    = stockY + 22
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
	linen          = color.RGBA{0xe8, 0xdc, 0xc0, 0xff} // panel text
	gold           = color.RGBA{0xd9, 0xb3, 0x6a, 0xff} // goal progress
	dimFill        = color.RGBA{0x4a, 0x40, 0x38, 0xff} // missing pips and markers
	barFill        = color.RGBA{0x33, 0x2d, 0x27, 0xff} // empty hold bar
	warningFill    = color.RGBA{0xc8, 0x50, 0x3c, 0xff} // reset or shortage
	logIcon        = color.RGBA{0x8a, 0x5a, 0x33, 0xff} // log icon body
	logEnd         = color.RGBA{0xc9, 0xa0, 0x6b, 0xff} // cut face of a log
)

// buttonImage and currentImage are the looks of a button in the panel, the second
// one for the current job or speed and for the picked building.
var (
	buttonImage = &widget.ButtonImage{
		Idle:    uiimage.NewNineSliceColor(color.RGBA{0x4a, 0x42, 0x3a, 0xff}),
		Hover:   uiimage.NewNineSliceColor(color.RGBA{0x62, 0x58, 0x4e, 0xff}),
		Pressed: uiimage.NewNineSliceColor(strongholdFill),
	}
	currentImage = &widget.ButtonImage{Idle: buttonImage.Pressed, Pressed: buttonImage.Pressed}
)

var walkerColors = map[sim.Kind]color.RGBA{
	sim.StressUnit:    {0xe8, 0x3a, 0x2e, 0xff},
	sim.StressCarrier: {0xf5, 0xd0, 0x40, 0xff},
}

var speedKeys = []struct {
	key   ebiten.Key
	speed sim.Speed
}{
	{ebiten.Key1, sim.Speed1x},
	{ebiten.Key2, sim.Speed2x},
	{ebiten.Key3, sim.Speed4x},
}

// building is something the player picks in the panel and then places on the map.
type building struct {
	name  string
	rule  string // shown in the panel while it is picked
	place func(*sim.World, sim.Point) error
}

var buildings = []*building{
	{"House", fmt.Sprintf("a house costs %d logs", sim.HouseCost), (*sim.World).PlaceHouse},
	{"Field", sim.FieldRule, (*sim.World).PlaceField},
}

var speeds = []sim.Speed{sim.Paused, sim.Speed1x, sim.Speed2x, sim.Speed4x}

type game struct {
	w       *sim.World
	terrain *ebiten.Image     // the map, redrawn only when a tile changes
	drawn   []sim.Terrain     // the tiles in terrain
	msg     string            // the last placement error, until the next map click or panel action
	resume  sim.Speed         // the speed Space goes back to; never Paused
	ui      *ebitenui.UI      // the panel
	face    text.Face         // the panel font
	facts   *widget.Text      // the text below the goal block, set before each frame
	jobs    *widget.Container // the job buttons, shown while a house is selected
	buttons []*widget.Button  // one for each job, in the order of sim.HouseKind
	picked  *building         // what the next click on the map places; nil outside build mode
	builds  []*widget.Button  // one for each of buildings
	speeds  []*widget.Button  // one for each of speeds
}

// newGame returns a game that shows w, with the job, build and speed buttons at the
// bottom of the panel.
func newGame(w *sim.World) *game {
	var face text.Face = text.NewGoXFace(basicfont.Face7x13)
	g := &game{w: w, face: face, resume: sim.Speed1x}
	g.facts = widget.NewText(widget.TextOpts.Text("", &face, color.White), widget.TextOpts.MaxWidth(panelWidth-2*panelPad))
	root := widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
		widget.GridLayoutOpts.Columns(1),
		widget.GridLayoutOpts.Stretch([]bool{true}, []bool{true}),
		widget.GridLayoutOpts.Spacing(0, panelPad),
		widget.GridLayoutOpts.Padding(&widget.Insets{Left: w.Map.W*tileSize + panelPad, Right: panelPad, Top: panelTop, Bottom: panelPad}),
	)))
	group := func(columns int) *widget.Container {
		return widget.NewContainer(widget.ContainerOpts.Layout(widget.NewGridLayout(
			widget.GridLayoutOpts.Columns(columns),
			widget.GridLayoutOpts.Stretch(slices.Repeat([]bool{true}, columns), nil),
			widget.GridLayoutOpts.Spacing(2, 2),
		)))
	}
	button := func(in *widget.Container, name string, click func()) *widget.Button {
		b := widget.NewButton(
			widget.ButtonOpts.Image(buttonImage),
			widget.ButtonOpts.Text(name, &face, &widget.ButtonTextColor{Idle: color.White}),
			widget.ButtonOpts.TextPadding(widget.NewInsetsSimple(4)),
			widget.ButtonOpts.DisableDefaultKeys(), // Space pauses the game
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { click() }),
		)
		in.AddChild(b)
		return b
	}
	speedButton := func(in *widget.Container, s sim.Speed, click func()) *widget.Button {
		b := widget.NewButton(
			widget.ButtonOpts.Image(buttonImage),
			widget.ButtonOpts.Graphic(&widget.GraphicImage{Idle: speedGlyph(s)}),
			widget.ButtonOpts.GraphicPadding(*widget.NewInsetsSimple(4)),
			widget.ButtonOpts.DisableDefaultKeys(), // Space pauses the game
			widget.ButtonOpts.ClickedHandler(func(*widget.ButtonClickedEventArgs) { click() }),
		)
		in.AddChild(b)
		return b
	}
	g.jobs = group(1)
	for job := sim.NoJob; job <= sim.Duty; job++ {
		g.buttons = append(g.buttons, button(g.jobs, job.String(), func() {
			if h := g.w.SelectedHouse(); h != nil && h.Kind != job { // Esc may clear it in the same frame
				g.w.SetJob(h.Tile, job)
				g.msg = ""
			}
		}))
	}
	builds, speedRow := group(len(buildings)), group(len(speeds))
	for _, b := range buildings {
		g.builds = append(g.builds, button(builds, b.name, func() {
			if g.picked != b {
				g.picked = b
				g.msg = ""
			}
		}))
	}
	for _, s := range speeds {
		g.speeds = append(g.speeds, speedButton(speedRow, s, func() {
			if g.w.Speed != s {
				g.setSpeed(s)
				g.msg = ""
			}
		}))
	}
	root.AddChild(g.facts, g.jobs, builds, speedRow)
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
	g.w.Frame()
	return nil
}

// click does what button b does at x, y in the window. The right button cancels
// build mode. The left one places the picked building, or selects what stands there
// if none is picked; in the panel it does nothing here, as the buttons handle it.
// A click on the map or one that acts clears the last refusal; a click in the panel
// that does nothing leaves it.
func (g *game) click(b ebiten.MouseButton, x, y int) {
	onMap := x < g.w.Map.W*tileSize
	if b == ebiten.MouseButtonRight {
		if g.picked != nil || onMap {
			g.picked = nil
			g.msg = ""
		}
		return
	}
	if !onMap {
		return
	}
	p := sim.Point{X: x / tileSize, Y: y / tileSize}
	if g.picked == nil {
		g.msg = ""
		g.w.Select(p)
		return
	}
	err := g.picked.place(g.w, p)
	if err == nil {
		g.picked = nil
	}
	g.show(err)
}

// show puts a placement error on screen. A nil error, from a placement that
// succeeded, hides the last one.
func (g *game) show(err error) {
	g.msg = ""
	if err != nil {
		g.msg = err.Error()
	}
}

// keys pauses and resumes with Space, sets the speed with 1, 2 and 3 and goes back
// with Esc.
func (g *game) keys() {
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) {
		g.escape()
	}
	if inpututil.IsKeyJustPressed(ebiten.KeySpace) {
		if g.w.Speed == sim.Paused {
			g.setSpeed(g.resume)
		} else {
			g.setSpeed(sim.Paused)
		}
	}
	for _, k := range speedKeys {
		if inpututil.IsKeyJustPressed(k.key) {
			g.setSpeed(k.speed)
		}
	}
}

// escape cancels build mode, or clears the selection outside build mode.
func (g *game) escape() {
	if g.picked != nil {
		g.picked = nil
	} else {
		g.w.Selected = nil
	}
}

// setSpeed sets the speed and remembers it for Space, unless it pauses the game.
func (g *game) setSpeed(s sim.Speed) {
	g.w.Speed = s
	if s != sim.Paused {
		g.resume = s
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
		size := float32(tileSize)
		if *p == g.w.Stronghold.Tile {
			size = ss
		}
		vector.StrokeRect(screen, float32(p.X*tileSize), float32(p.Y*tileSize), size, size, 2, selectedLine, false)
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
	g.drawGoal(screen)
	g.drawStocks(screen)
	g.setPanel()
	g.ui.Draw(screen)
}

// drawGoal draws the goal block at the top of the panel: a header, household
// pips with a count, a palisade marker, a hold bar and one hint line.
func (g *game) drawGoal(screen *ebiten.Image) {
	gs := g.w.Goal()
	x0 := float32(g.w.Map.W*tileSize + panelPad)
	width := float32(panelWidth - 2*panelPad)
	drawText(screen, g.face, "Found the stronghold", x0, goalHeaderY, linen)
	for i := range gs.Need {
		drawPip(screen, x0+float32(i*14), goalRowY, i < gs.Fed)
	}
	countX := x0 + float32(gs.Need*14+4)
	drawText(screen, g.face, fmt.Sprintf("%d/%d", min(gs.Fed, gs.Need), gs.Need), countX, goalRowY, linen)
	drawPalisadeMark(screen, x0+width-34, goalRowY, gs.PalisadeComplete)
	vector.FillRect(screen, x0, goalBarY, width, 8, barFill, false)
	if gs.HoldTicks > 0 {
		fill := width * float32(min(gs.Hold, gs.HoldTicks)) / float32(gs.HoldTicks)
		clr := gold
		if gs.Reset {
			clr = warningFill
		}
		if fill > 0 {
			vector.FillRect(screen, x0, goalBarY, fill, 8, clr, false)
		}
	}
	vector.StrokeRect(screen, x0+0.5, goalBarY+0.5, width-1, 7, 1, dimFill, false)
	hintClr := linen
	if gs.Won {
		hintClr = gold
	} else if gs.Reset || g.w.Stocks().NoGrain {
		hintClr = warningFill
	}
	drawText(screen, g.face, gs.Hint, x0, goalHintY, hintClr)
}

// drawStocks draws the log and grain icons with their counts below the goal
// block. An empty granary shows its count in the warning colour and a mark.
func (g *game) drawStocks(screen *ebiten.Image) {
	s := g.w.Stocks()
	x0 := float32(g.w.Map.W*tileSize + panelPad)
	width := float32(panelWidth - 2*panelPad)
	drawLogIcon(screen, x0, stockY)
	drawText(screen, g.face, fmt.Sprintf("%d", s.Logs), x0+24, stockY, linen)
	gx := x0 + 136
	drawSheafIcon(screen, gx, stockY)
	grainClr := linen
	if s.NoGrain {
		grainClr = warningFill
	}
	drawText(screen, g.face, fmt.Sprintf("%d", s.Grain), gx+24, stockY, grainClr)
	if s.NoGrain {
		drawWarningMark(screen, x0+width-8, stockY+2)
	}
}

// drawLogIcon draws a small log with a bright cut face.
func drawLogIcon(dst *ebiten.Image, x, y float32) {
	vector.FillRect(dst, x+2, y+3, 14, 7, logIcon, false)
	vector.FillCircle(dst, x+16, y+6.5, 3.5, logIcon, true)
	vector.FillCircle(dst, x+3, y+6.5, 3.5, logEnd, true)
	vector.FillCircle(dst, x+3, y+6.5, 1.5, logIcon, true)
}

// drawSheafIcon draws a small sheaf of grain tied with a band.
func drawSheafIcon(dst *ebiten.Image, x, y float32) {
	for i := -1; i <= 1; i++ {
		gx := x + 8 + float32(i)*2.5
		vector.StrokeLine(dst, gx, y+11, gx+float32(i)*2.5, y+3, 1.5, gold, false)
		vector.FillCircle(dst, gx+float32(i)*2.5, y+2, 1.8, gold, true)
	}
	vector.FillRect(dst, x+3, y+10, 10, 2, logIcon, false)
}

// drawWarningMark draws a small exclamation mark for an empty granary.
func drawWarningMark(dst *ebiten.Image, x, y float32) {
	vector.FillRect(dst, x+2, y, 3, 7, warningFill, false)
	vector.FillRect(dst, x+2, y+9, 3, 2, warningFill, false)
}

// drawText draws s with its top-left corner at x, y.
func drawText(dst *ebiten.Image, face text.Face, s string, x, y float32, clr color.Color) {
	opts := &text.DrawOptions{}
	opts.GeoM.Translate(float64(x), float64(y))
	opts.ColorScale.ScaleWithColor(clr)
	text.Draw(dst, s, face, opts)
}

// drawPip draws one small house-shaped household pip at x, y.
func drawPip(dst *ebiten.Image, x, y float32, filled bool) {
	clr := dimFill
	if filled {
		clr = gold
	}
	for i := range 5 {
		w := float32(2 + 2*i)
		vector.FillRect(dst, x+5-w/2, y+float32(i), w, 1, clr, false)
	}
	vector.FillRect(dst, x+1, y+5, 8, 6, clr, false)
}

// drawPalisadeMark draws a small palisade: bright posts with a check when the
// ring is complete, dim posts while tiles are missing.
func drawPalisadeMark(dst *ebiten.Image, x, y float32, complete bool) {
	clr := dimFill
	if complete {
		clr = gold
	}
	for i := range 4 {
		vector.FillRect(dst, x+float32(i*4), y+2, 2, 9, clr, false)
	}
	if complete {
		vector.StrokeLine(dst, x+18, y+6, x+21, y+9, 2, gold, false)
		vector.StrokeLine(dst, x+21, y+9, x+27, y+3, 2, gold, false)
	}
}

// drawSign draws a "!" inside the tile at x, y, so that it stays on the map at the
// edges and covers no neighbour. The colour of the house shows at both sides.
func drawSign(screen *ebiten.Image, x, y float32) {
	vector.FillRect(screen, x+3, y+1, 6, 10, signFill, false)
	vector.FillRect(screen, x+5, y+2, 2, 5, color.White, false)
	vector.FillRect(screen, x+5, y+8, 2, 2, color.White, false)
}

// setPanel sets the text of the panel, marks the picked building and the speed, and
// shows the job buttons for the selected house, if there is one.
func (g *game) setPanel() {
	g.facts.Label = g.panelText()
	for i, b := range g.builds {
		mark(b, buildings[i] == g.picked)
	}
	for i, b := range g.speeds {
		mark(b, speeds[i] == g.w.Speed)
	}
	h := g.w.SelectedHouse()
	if h == nil {
		g.jobs.GetWidget().SetVisibility(widget.Visibility_Hide_Blocking)
		return
	}
	g.jobs.GetWidget().SetVisibility(widget.Visibility_Show)
	for job, b := range g.buttons {
		mark(b, sim.HouseKind(job) == h.Kind)
	}
}

// mark gives b the look of the current choice or of any other button.
func mark(b *widget.Button, current bool) {
	if current {
		b.SetImage(currentImage)
	} else {
		b.SetImage(buttonImage)
	}
}

// panelText returns the text the panel shows below the goal and stock blocks.
// The frame rates matter only in the stress test.
func (g *game) panelText() string {
	s := g.w.Status()
	if len(g.w.Walkers) > 0 {
		s = fmt.Sprintf("FPS %.1f\nTPS %.1f", ebiten.ActualFPS(), ebiten.ActualTPS()) + joinBlock(s)
	}
	if g.picked != nil {
		s = joinBlock(s) + g.picked.rule + "\nclick free grass to place it; right click or Esc cancels"
	}
	if g.msg != "" {
		s = joinBlock(s) + g.msg
	}
	return s
}

// joinBlock separates two blocks of panel text with an empty line, if both have text.
func joinBlock(s string) string {
	if s == "" {
		return ""
	}
	return s + "\n\n"
}

// speedGlyph draws the icon of one speed: pause bars, or one, two and three play
// marks for 1x, 2x and 4x.
func speedGlyph(s sim.Speed) *ebiten.Image {
	img := ebiten.NewImage(26, 12)
	switch s {
	case sim.Paused:
		vector.FillRect(img, 8, 0, 4, 12, linen, false)
		vector.FillRect(img, 14, 0, 4, 12, linen, false)
	case sim.Speed1x:
		drawPlayMark(img, 9)
	case sim.Speed2x:
		drawPlayMark(img, 5)
		drawPlayMark(img, 13)
	case sim.Speed4x:
		drawPlayMark(img, 1)
		drawPlayMark(img, 7)
		drawPlayMark(img, 13)
	}
	return img
}

// drawPlayMark draws one right-pointing play triangle with its base at x.
func drawPlayMark(dst *ebiten.Image, x float32) {
	var p vector.Path
	p.MoveTo(x, 0)
	p.LineTo(x+8, 6)
	p.LineTo(x, 12)
	p.Close()
	opts := &vector.DrawPathOptions{}
	opts.ColorScale.ScaleWithColor(linen)
	vector.FillPath(dst, &p, nil, opts)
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
