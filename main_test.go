package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/ebitenui/ebitenui/event"
	"github.com/ebitenui/ebitenui/widget"
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/basicfont"

	"github.com/bitcraft-apps/dagome/sim"
)

func TestPlaceMessage(t *testing.T) {
	m, err := sim.Parse(`
~.........
.F........
`)
	if err != nil {
		t.Fatal(err)
	}
	g := newGame(&sim.World{Map: m, Stronghold: sim.Stronghold{Tile: sim.Point{X: 2, Y: 0}, Logs: sim.HouseCost}})
	g.show(g.w.PlaceHouse(sim.Point{X: 0, Y: 0})) // water
	if g.msg == "" {
		t.Fatal("after a refusal: no message, want an error")
	}
	for range 10 * 60 {
		if err := g.Update(); err != nil {
			t.Fatal(err)
		}
	}
	if s := g.panelText(); !strings.Contains(s, "cannot build on water") {
		t.Fatalf("10 seconds after a refusal: the panel does not show the refusal:\n%s", s)
	}
	g.show(g.w.PlaceHouse(sim.Point{X: 9, Y: 0})) // too little wood in range
	want := fmt.Sprintf("not enough wood: a house needs %d wood in range or %d logs in stock", sim.HouseCost, 2*sim.HouseCost)
	if g.msg != want {
		t.Errorf("after a wood refusal: message %q, want %q", g.msg, want)
	}
	if len(g.w.Houses) != 0 {
		t.Fatalf("%d houses after a wood refusal, want 0", len(g.w.Houses))
	}
	g.show(g.w.PlaceHouse(sim.Point{X: 0, Y: 1}))
	if len(g.w.Houses) != 1 {
		t.Fatalf("%d houses, want 1", len(g.w.Houses))
	}
	if g.msg != "" {
		t.Errorf("after a placement: message %q, want none", g.msg)
	}
}

func TestNoopPanelClickKeepsRefusal(t *testing.T) {
	const left, right = ebiten.MouseButtonLeft, ebiten.MouseButtonRight
	g := newGame(sim.NewWorld(1))
	i := slices.Index(g.w.Map.Tiles, sim.Forest)
	forest := sim.Point{X: i % g.w.Map.W, Y: i / g.w.Map.W}
	press(g.builds[0])
	clickTile(g, left, forest)
	if g.msg == "" {
		t.Fatal("a refused placement shows no message")
	}
	g.click(left, g.w.Map.W*tileSize, 35*tileSize)
	if g.msg == "" {
		t.Error("a left click in the panel cleared the refusal, want it kept")
	}
	press(g.builds[0]) // picking the same building again
	if g.msg == "" {
		t.Error("picking the same building cleared the refusal, want it kept")
	}
	press(g.speeds[1]) // the current speed
	if g.msg == "" {
		t.Error("picking the current speed cleared the refusal, want it kept")
	}
	g.escape()
	g.click(right, g.w.Map.W*tileSize, 35*tileSize)
	if g.msg == "" {
		t.Error("a right click in the panel with nothing to cancel cleared the refusal, want it kept")
	}
}

func TestRefusalClearsOnSelectAndJob(t *testing.T) {
	const left = ebiten.MouseButtonLeft
	g := newGame(sim.NewWorld(1))
	i := slices.Index(g.w.Map.Tiles, sim.Forest)
	forest := sim.Point{X: i % g.w.Map.W, Y: i / g.w.Map.W}
	at := sim.Point{X: 34, Y: 35}
	press(g.builds[0])
	clickTile(g, left, at) // builds a house and leaves build mode
	press(g.builds[0])
	clickTile(g, left, forest)
	if g.msg == "" {
		t.Fatal("a refused placement shows no message")
	}
	g.escape() // cancels build mode; not a click, so the refusal stays
	clickTile(g, left, at)
	if g.w.SelectedHouse() == nil || g.msg != "" {
		t.Errorf("selecting a house gives house %v and message %q, want the house selected and no message", g.w.SelectedHouse(), g.msg)
	}
	press(g.builds[0])
	clickTile(g, left, forest)
	if g.msg == "" {
		t.Fatal("a refused placement shows no message")
	}
	press(g.buttons[sim.Farmer])
	if g.w.SelectedHouse().Kind != sim.Farmer || g.msg != "" {
		t.Errorf("changing a job gives job %v and message %q, want a farmer and no message", g.w.SelectedHouse().Kind, g.msg)
	}
	press(g.builds[0])
	clickTile(g, left, forest)
	if g.msg == "" {
		t.Fatal("a refused placement shows no message")
	}
	g.escape()
	clickTile(g, left, forest) // empty map tile: the map click clears the message
	if g.msg != "" {
		t.Errorf("a click on empty map leaves message %q, want none", g.msg)
	}
}

func TestPictureShowsRefusalUntilSuccess(t *testing.T) {
	g := &game{w: sim.NewWorld(1)}
	if err := g.play(strings.NewReader("house 99 99\n")); err != nil {
		t.Fatal(err)
	}
	if s := g.panelText(); !strings.Contains(s, "outside the map") {
		t.Errorf("a refused command in a picture run shows no reason:\n%s", s)
	}
	if err := g.play(strings.NewReader("wait 1\n")); err != nil {
		t.Fatal(err)
	}
	if s := g.panelText(); strings.Contains(s, "outside the map") {
		t.Errorf("a later command that succeeds leaves the reason:\n%s", s)
	}
}

// press clicks a panel button.
func press(b *widget.Button) {
	b.Click()
	event.ExecuteDeferred()
}

// clickTile clicks b on the map tile p.
func clickTile(g *game, b ebiten.MouseButton, p sim.Point) {
	g.click(b, p.X*tileSize, p.Y*tileSize)
}

func TestBuildMode(t *testing.T) {
	const left, right = ebiten.MouseButtonLeft, ebiten.MouseButtonRight
	const house, field = 0, 1 // in buildings
	g := newGame(sim.NewWorld(1))
	check := func(when string, houses, fields int, picked *building) {
		t.Helper()
		if len(g.w.Houses) != houses || len(g.w.Fields) != fields || g.picked != picked {
			t.Fatalf("%s: %d houses, %d fields and %v picked, want %d, %d and %v", when, len(g.w.Houses), len(g.w.Fields), g.picked, houses, fields, picked)
		}
		g.setPanel()
		if got := strings.Contains(g.facts.Label, "right click or Esc cancels"); got != (picked != nil) {
			t.Errorf("%s: the panel says how to cancel: %v", when, got)
		}
		for i, b := range buildings {
			if got := strings.Contains(g.facts.Label, b.rule); got != (b == picked) {
				t.Errorf("%s: the panel shows the rule of %s: %v:\n%s", when, b.name, got, g.facts.Label)
			}
			if got := g.builds[i].Image() == currentImage; got != (b == picked) {
				t.Errorf("%s: the button %s shows as picked: %v", when, b.name, got)
			}
		}
	}
	at, next := sim.Point{X: 34, Y: 35}, sim.Point{X: 33, Y: 35}
	i := slices.Index(g.w.Map.Tiles, sim.Forest)
	forest := sim.Point{X: i % g.w.Map.W, Y: i / g.w.Map.W}
	clickTile(g, left, at)
	clickTile(g, right, at)
	check("clicks with nothing picked", 0, 0, nil)

	press(g.builds[house])
	check("House picked", 0, 0, buildings[house])
	if want := fmt.Sprintf("costs %d logs", sim.HouseCost); !strings.Contains(g.facts.Label, want) {
		t.Errorf("the panel does not show %q:\n%s", want, g.facts.Label)
	}
	clickTile(g, left, forest)
	check("a refused house", 0, 0, buildings[house])
	if want := "cannot build on forest"; !strings.Contains(g.facts.Label, want) {
		t.Errorf("the panel does not show %q:\n%s", want, g.facts.Label)
	}
	clickTile(g, left, at)
	check("a placed house", 1, 0, nil)
	clickTile(g, left, next)
	check("a click after the house", 1, 0, nil)

	press(g.builds[field])
	clickTile(g, left, at)
	check("a field on a house", 1, 0, buildings[field])
	if g.w.Selected != nil {
		t.Error("a refused placement selects the house")
	}
	clickTile(g, left, next)
	check("a placed field", 1, 1, nil)

	free := sim.Point{X: 35, Y: 35}
	press(g.builds[house])
	clickTile(g, right, free)
	check("a right click", 1, 1, nil)
	clickTile(g, left, at) // select the house
	press(g.builds[field])
	g.escape() // as Esc does
	check("Esc", 1, 1, nil)
	if g.w.SelectedHouse() == nil {
		t.Error("Esc in build mode clears the selection too")
	}
	if g.escape(); g.w.Selected != nil {
		t.Error("Esc outside build mode does not clear the selection")
	}
}

func TestSpeedButtons(t *testing.T) {
	g := newGame(sim.NewWorld(1))
	for i, want := range []sim.Speed{sim.Paused, sim.Speed1x, sim.Speed2x, sim.Speed4x, sim.Paused} {
		press(g.speeds[i%len(g.speeds)])
		g.setPanel()
		if g.w.Speed != want {
			t.Errorf("the button %d sets the speed %d, want %d", i%len(g.speeds), g.w.Speed, want)
		}
		for j, b := range g.speeds {
			if got := b.Image() == currentImage; got != (speeds[j] == want) {
				t.Errorf("at speed %d the button %d shows as current: %v", want, j, got)
			}
		}
	}
	if g.resume != sim.Speed4x {
		t.Errorf("after the pause button Space goes back to speed %d, want %d", g.resume, sim.Speed4x)
	}
}

func TestSpeedNoText(t *testing.T) {
	g := newGame(sim.NewWorld(1))
	img := ebiten.NewImage(g.Layout(0, 0))
	g.Draw(img)
	glyphs := map[*ebiten.Image]bool{}
	for j, b := range g.speeds {
		gi := b.GraphicImage()
		if gi == nil || gi.Idle == nil || gi.Idle.Bounds().Empty() {
			t.Errorf("the speed button %d has no drawn glyph", j)
			continue
		}
		if glyphs[gi.Idle] {
			t.Errorf("the speed button %d shares its glyph with another speed", j)
		}
		glyphs[gi.Idle] = true
		if txt := b.Text(); txt != nil && txt.Label != "" {
			t.Errorf("the speed button %d has a word label %q, want a drawn glyph", j, txt.Label)
		}
	}
	if len(glyphs) != len(speeds) {
		t.Errorf("%d distinct speed glyphs, want %d", len(glyphs), len(speeds))
	}
	for i, want := range speeds {
		press(g.speeds[i])
		g.setPanel()
		if s := g.panelText(); strings.Contains(s, "speed") {
			t.Errorf("at speed %d the panel prints a speed line:\n%s", want, s)
		}
		for j, b := range g.speeds {
			if got := b.Image() == currentImage; got != (speeds[j] == want) {
				t.Errorf("at speed %d the button %d shows as current: %v", want, j, got)
			}
		}
	}
}

func TestPlay(t *testing.T) {
	g := &game{w: sim.NewWorld(1)}
	if err := g.play(strings.NewReader("house 34 35\njob 34 35 woodcutter\nwait 5000\nhouse 35 35\njob 35 35 farmer\nfield 33 35\nhouse 33 34\njob 33 34 duty\nwait 80000\n")); err != nil {
		t.Fatal(err)
	}
	if got := g.w.PalisadeStatus(); !strings.HasPrefix(got, "palisade 12/12 ") || g.w.Stronghold.Logs != 12 {
		t.Errorf("%s and %d logs, want the full ring and 12 logs", got, g.w.Stronghold.Logs)
	}
	if err := g.play(strings.NewReader("house 99 99\n")); err != nil || g.msg == "" {
		t.Errorf("a refused house gives error %v and message %q, want only a message", err, g.msg)
	}
	for _, line := range []string{"dig 1 1", "job 0 0 farmer", "select 0 0"} {
		if err := g.play(strings.NewReader(line)); err == nil {
			t.Errorf("%q gives no error", line)
		}
	}
}

// winScript plays map 1 to the win.
const winScript = "house 34 35\njob 34 35 woodcutter\nwait 5000\nhouse 35 35\njob 35 35 farmer\nfield 33 35\nhouse 33 34\njob 33 34 duty\nwait 80000\nhouse 34 36\njob 34 36 farmer\nfield 33 36\njob 34 35 farmer\nfield 33 37\nwait 20000\n"

func TestWindowShowsWinStatus(t *testing.T) {
	g := &game{w: sim.NewWorld(1)}
	if err := g.play(strings.NewReader(winScript)); err != nil {
		t.Fatal(err)
	}
	if !g.w.Won() {
		t.Fatal("the window script did not reach the win")
	}
	goal := g.w.Goal()
	if !goal.Won || goal.Hint != "Goal met. Keep building" || goal.Fed != sim.GoalHouseholds || goal.Need != sim.GoalHouseholds || !goal.PalisadeComplete || goal.Hold != sim.GoalHoldTicks {
		t.Errorf("the won goal state is %+v, want the full win block", goal)
	}
	status := g.panelText()
	for _, gone := range []string{"tick ", "goal: households fed", "hold 2000/2000 ticks", "the hold needs", "win:", "palisade ", "logs ", "grain "} {
		if strings.Contains(status, gone) {
			t.Errorf("the panel still shows the old goal text %q:\n%s", gone, status)
		}
	}
}

func TestPanelLayout(t *testing.T) {
	g := newGame(sim.NewWorld(1))
	mapW := g.w.Map.W * tileSize
	if w, _ := g.Layout(0, 0); w <= mapW {
		t.Fatalf("window is %d px wide, want more than the map's %d px", w, mapW)
	}
	g.Draw(ebiten.NewImage(g.Layout(0, 0)))
	for _, c := range g.ui.Container.Children() {
		if x := c.GetWidget().Rect.Min.X; x < mapW {
			t.Errorf("panel text starts at x = %d, want %d or more", x, mapW)
		}
	}
	for _, b := range slices.Concat(g.builds, g.speeds) {
		if r := b.GetWidget().Rect; r.Empty() || r.Min.X < mapW {
			t.Errorf("a build or speed button is drawn at %v, want it in the panel", r)
		}
	}
	if g.facts.Label != g.panelText() {
		t.Errorf("the panel draws %q, want %q", g.facts.Label, g.panelText())
	}
	for _, b := range buildings {
		g.picked = b
		g.click(ebiten.MouseButtonLeft, mapW, 35*tileSize)
		if len(g.w.Houses) != 0 || len(g.w.Fields) != 0 || g.msg != "" || g.picked != b {
			t.Errorf("a click in the panel gives %d houses, %d fields, message %q and %v picked, want no change", len(g.w.Houses), len(g.w.Fields), g.msg, g.picked)
		}
		if g.click(ebiten.MouseButtonRight, mapW, 35*tileSize); g.picked != nil {
			t.Errorf("a right click in the panel does not cancel %s", b.name)
		}
	}
}

func TestPanelFits(t *testing.T) {
	g := newGame(sim.NewWorld(1))
	const noFarmers = "job 35 35 none\njob 34 36 none\njob 34 35 none\nselect 33 34\n"
	if err := g.play(strings.NewReader(winScript + noFarmers)); err != nil {
		t.Fatal(err)
	}
	for i := 0; !g.w.Goal().Reset; i++ {
		if i == 200000 {
			t.Fatal("hunger did not reset the hold")
		}
		g.w.Tick()
	}
	g.w.AddStressWalkers()
	g.w.FieldNotice = "field 33,35 wore out; new field tilled at 33,36"
	g.show(fmt.Errorf("not enough wood: a house needs %d wood in range or %d logs in stock", sim.HouseCost, 2*sim.HouseCost))
	g.picked = buildings[1] // the longer rule
	g.setPanel()
	if goal := g.w.Goal(); !goal.Reset || goal.Hold != 0 {
		t.Errorf("goal at the reset is %+v, want the reset notice and an empty hold", goal)
	}
	if s := g.w.Stocks(); s.Grain != 0 || !s.NoGrain {
		t.Errorf("stocks at the reset = %+v, want an empty granary with the zero-grain flag", s)
	}
	for _, want := range []string{"FPS", "idle", "selected house", g.w.FieldNotice, g.picked.rule, g.msg} {
		if !strings.Contains(g.facts.Label, want) {
			t.Errorf("the panel does not show %q:\n%s", want, g.facts.Label)
		}
	}
	for _, line := range strings.Split(g.facts.Label, "\n") {
		if strings.HasPrefix(line, "logs ") || strings.HasPrefix(line, "grain ") {
			t.Errorf("the panel text still shows the old stock line %q:\n%s", line, g.facts.Label)
		}
	}
	w, h := g.ui.Container.PreferredSize()
	if maxW, maxH := g.Layout(0, 0); w > maxW || h > maxH {
		t.Errorf("the panel needs a window of %dx%d px, want at most %dx%d:\n%s", w, h, maxW, maxH, g.facts.Label)
	}
}

func TestGoalHintsFitPanel(t *testing.T) {
	var face text.Face = text.NewGoXFace(basicfont.Face7x13)
	maxWidth := float64(panelWidth - 2*panelPad)
	hints := []string{
		"Goal met. Keep building",
		"Hold reset: too few households fed",
		"No grain: switch a house to farmer",
		"Finish the palisade",
		"Hold steady",
		fmt.Sprintf("%d of %d households fed", sim.GoalHouseholds, sim.GoalHouseholds),
		"Found the stronghold",
	}
	for _, line := range hints {
		if w, _ := text.Measure(line, face, 0); w > maxWidth {
			t.Errorf("the goal text %q is %.0f px wide, want at most %.0f px so it does not wrap", line, w, maxWidth)
		}
	}
}

func TestGoalBlockSpace(t *testing.T) {
	g := newGame(sim.NewWorld(1))
	g.Draw(ebiten.NewImage(g.Layout(0, 0)))
	if y := g.facts.GetWidget().Rect.Min.Y; y < panelTop {
		t.Errorf("the panel text starts at y = %d, want %d or more below the goal block", y, panelTop)
	}
}

func TestFrameRatesOnlyInStressTest(t *testing.T) {
	g := newGame(sim.NewWorld(1))
	if s := g.panelText(); strings.Contains(s, "FPS") || strings.Contains(s, "TPS") {
		t.Errorf("frame rates without stress walkers:\n%s", s)
	}
	g.w.AddStressWalkers()
	if s := g.panelText(); !strings.Contains(s, "FPS") || !strings.Contains(s, "TPS") {
		t.Errorf("no frame rates with stress walkers:\n%s", s)
	}
}

func TestSelectHouse(t *testing.T) {
	g := newGame(sim.NewWorld(1))
	const eating, onDuty = "each household eats", "logs from the stronghold for each palisade tile"
	rules := []string{"waits until you give it one", "a woodcutter chops the wood nearest", "works any free placed field first", onDuty}
	g.setPanel()
	for _, rule := range append(rules, eating, "no job") {
		if strings.Contains(g.facts.Label, rule) {
			t.Errorf("with no house selected the panel shows %q:\n%s", rule, g.facts.Label)
		}
	}
	if g.jobs.GetWidget().IsVisible() {
		t.Error("the job buttons show with no house selected")
	}
	first, second := sim.Point{X: 34, Y: 35}, sim.Point{X: 35, Y: 35}
	for _, p := range []sim.Point{first, second} {
		press(g.builds[0])
		clickTile(g, ebiten.MouseButtonLeft, p)
	}
	if len(g.w.Houses) != 2 || g.w.Selected != nil {
		t.Fatalf("placing houses gives %d houses and selection %v, want 2 and none", len(g.w.Houses), g.w.Selected)
	}
	clickTile(g, ebiten.MouseButtonLeft, first)
	h := &g.w.Houses[0]
	if g.w.SelectedHouse() != h || h.Kind != sim.NoJob {
		t.Fatalf("a click on a house selects %v and gives it the job %v, want the house with no job", g.w.Selected, h.Kind)
	}
	for _, job := range []sim.HouseKind{sim.Duty, sim.Farmer, sim.Woodcutter, sim.NoJob} {
		press(g.buttons[job])
		g.setPanel()
		if h.Kind != job || g.w.Houses[1].Kind != sim.NoJob {
			t.Errorf("the button %v gives the jobs %v and %v, want only the selected house changed", job, h.Kind, g.w.Houses[1].Kind)
		}
		for _, want := range []string{"selected house 34,35: " + job.String(), h.Stall, rules[job], eating} {
			if !strings.Contains(g.facts.Label, want) {
				t.Errorf("the panel does not show %q:\n%s", want, g.facts.Label)
			}
		}
		if !g.jobs.GetWidget().IsVisible() || g.buttons[job].Image() != currentImage {
			t.Errorf("the button %v does not show as the current job", job)
		}
	}
	g.w.Selected = nil // as Esc does
	press(g.buttons[sim.Farmer])
	if h.Kind != sim.NoJob {
		t.Errorf("a button with no house selected gives the job %v", h.Kind)
	}
}

func TestSelectField(t *testing.T) {
	g := newGame(sim.NewWorld(1))
	field := sim.Point{X: 33, Y: 35}
	press(g.builds[1])
	clickTile(g, ebiten.MouseButtonLeft, field)
	const want = "selected field 33,35: harvests left 3"
	if g.setPanel(); strings.Contains(g.facts.Label, want) {
		t.Errorf("placing a field selects it:\n%s", g.facts.Label)
	}
	clickTile(g, ebiten.MouseButtonLeft, field)
	if g.setPanel(); !strings.Contains(g.facts.Label, want) || g.msg != "" {
		t.Errorf("after a click on the field the panel does not show %q, or shows the message %q:\n%s", want, g.msg, g.facts.Label)
	}
	if g.jobs.GetWidget().IsVisible() {
		t.Error("the job buttons show for a field")
	}
}

func TestSelectStronghold(t *testing.T) {
	g := newGame(sim.NewWorld(1))
	s := g.w.Stronghold.Tile
	for _, tt := range []struct {
		p    sim.Point
		want string
	}{
		{sim.Point{X: s.X + 1, Y: s.Y + 1}, "selected stronghold"},
		{g.w.Stronghold.Gate()[0], "gate, not raised yet"},
	} {
		clickTile(g, ebiten.MouseButtonLeft, tt.p)
		g.setPanel()
		for _, want := range []string{tt.want, sim.DutyRule} {
			if !strings.Contains(g.facts.Label, want) {
				t.Errorf("after a click on %v the panel does not show %q:\n%s", tt.p, want, g.facts.Label)
			}
		}
		if g.jobs.GetWidget().IsVisible() {
			t.Errorf("the job buttons show for %v", tt.p)
		}
	}
}
