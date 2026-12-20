package burippy

import (
	"image/color"
	"testing"

	ebiten "github.com/sat0ken/ikaten"
	"github.com/sat0ken/ikaten/hardware"
)

func playing() *Game {
	g := NewGame()
	g.start()
	return g
}

// A leap rises about 36 pixels, half the opening, and takes about 22 ticks
// to top out.
func TestLeap(t *testing.T) {
	g := playing()
	g.nets = [nets]net{} // out of the way
	for i := range g.nets {
		g.nets[i] = net{x: 1e6, gap: 0}
	}
	y0 := g.y
	g.step(true)
	top, ticks := g.y, 1
	for g.vy < 0 {
		g.step(false)
		top = min(top, g.y)
		ticks++
	}
	rise := y0 - top
	t.Logf("a leap rises %.1f pixels in %d ticks", rise, ticks)
	if rise < 30 || rise > 44 || ticks < 18 || ticks > 26 {
		t.Fatalf("a leap rises %.1f pixels in %d ticks", rise, ticks)
	}
}

// Openings are within the screen, above the sea, and within reach of the
// one before.
func TestOpenings(t *testing.T) {
	g := playing()
	prev := g.nets[0].gap
	for range 2000 {
		var n net
		g.lay(&n, 0, prev)
		if n.gap < gapMin || n.gap > gapMax || n.gap+gapH > sea-18 {
			t.Fatalf("opening at %d", n.gap)
		}
		if d := n.gap - prev; d > reach || d < -reach {
			t.Fatalf("opening %d after %d", n.gap, prev)
		}
		prev = n.gap
	}
}

// Without a press the buri drops into the sea; a net in its way catches it;
// through the opening it scores.
func TestRunEnds(t *testing.T) {
	g := playing()
	for i := range g.nets {
		g.nets[i].x = 1e6
	}
	ticks := 0
	for !g.step(false) {
		ticks++
	}
	if g.y+boxH <= sea || ticks > 3*tps {
		t.Fatalf("dropped to %.0f in %d ticks", g.y, ticks)
	}

	g = playing()
	g.nets[0] = net{x: g.scroll + buriX, gap: gapMin}
	g.y, g.vy = gapMin+gapH+20, 0 // below the opening
	if !g.step(false) || !g.hit() {
		t.Fatal("a net did not catch the buri")
	}

	g = playing()
	g.nets[0] = net{x: g.scroll + buriX + boxW + 2, gap: 80}
	for i := 1; i < nets; i++ {
		g.nets[i].x = 1e6
	}
	for range 60 {
		// Hold the buri in the middle of the opening.
		g.y, g.vy = 80+gapH/2-boxH/2, 0
		if g.step(false) {
			t.Fatal("caught in the opening")
		}
	}
	if g.score != 1 {
		t.Fatalf("score %d", g.score)
	}
}

// A shrimp in the opening is caught on the way through.
func TestShrimp(t *testing.T) {
	g := playing()
	g.nets[0] = net{x: g.scroll + buriX + boxW + 2, gap: 80, shrimp: true, shrimpY: 80 + gapH/2 - shrimpSize/2}
	for range 60 {
		g.y, g.vy = 80+gapH/2-boxH/2, 0
		g.step(false)
	}
	if g.shrimp != 1 || g.nets[0].shrimp {
		t.Fatalf("shrimp %d", g.shrimp)
	}
}

// The game speeds up every 10 nets, up to speedMax.
func TestSpeed(t *testing.T) {
	g := playing()
	for range 200 {
		for i := range g.nets {
			g.nets[i].gap = gapMin
		}
		g.y, g.vy = gapMin+gapH/2-boxH/2, 0
		if g.step(false) {
			t.Fatalf("caught after %d nets", g.score)
		}
	}
	for g.score < 100 {
		for i := range g.nets {
			g.nets[i].gap = gapMin
		}
		g.y, g.vy = gapMin+gapH/2-boxH/2, 0
		g.step(false)
	}
	if g.speed != speedMax {
		t.Fatalf("speed %.2f after %d nets", g.speed, g.score)
	}
}

// The autopilot behind the title gets through many nets, and the best
// score is the player's only.
func TestTitleDemo(t *testing.T) {
	g := NewGame()
	most := 0
	for range 60 * tps {
		g.Update()
		most = max(most, g.score)
	}
	if g.mode != modeTitle || most < 10 || g.best != 0 {
		t.Fatalf("mode %d, the demo passed %d nets, best %d", g.mode, most, g.best)
	}
}

// A run's score becomes the best, and a press after the result goes back to
// the title.
func TestBest(t *testing.T) {
	g := playing()
	g.score = 7
	g.y = sea
	g.Update()
	if g.mode != modeOver || g.best != 7 || !g.newBest || g.caught {
		t.Fatalf("mode %d best %d new %v caught %v", g.mode, g.best, g.newBest, g.caught)
	}
}

// keyBuri leaps with A through RunGame, in the engine's input path.
type keyBuri struct {
	*Game
	n int
}

func (k *keyBuri) Update() error {
	k.n++
	ebiten.SetKeyState(ebiten.KeyZ, k.n%20 == 1)
	if err := k.Game.Update(); err != nil {
		return err
	}
	if k.n > 30 {
		return ebiten.Termination
	}
	return nil
}

func TestKeys(t *testing.T) {
	ebiten.SetTPS(1000)
	defer ebiten.SetTPS(60)
	ebiten.SetHardware(&hardware.Headless{Width: 240, Height: 240})
	k := &keyBuri{Game: NewGame()}
	if err := ebiten.RunGame(k); err != nil {
		t.Fatal(err)
	}
	ebiten.SetKeyState(ebiten.KeyZ, false)
	if k.mode != modePlay || k.y > 100 {
		t.Fatalf("mode %d, y %.0f", k.mode, k.y)
	}
}

// Drawing a frame allocates nothing, in each mode.
func TestDrawAllocs(t *testing.T) {
	screen := ebiten.NewImage(ScreenWidth, ScreenHeight)
	g := playing()
	g.nets[0].shrimp = true
	for _, m := range []mode{modePlay, modeTitle, modeOver} {
		for _, caught := range []bool{false, true} {
			g.mode, g.caught, g.modeTicks = m, caught, 50
			g.Draw(screen)
			if n := testing.AllocsPerRun(5, func() { g.ticks++; g.Draw(screen) }); n != 0 {
				t.Errorf("mode %d: %v allocations", m, n)
			}
		}
	}
}

// The pictures are BURI JUMP's, the sizes the game draws them at.
func TestAssetSizes(t *testing.T) {
	a := newSprites()
	for i := range a.buri {
		if b := a.buri[i].Bounds(); b.Dx() != cellW || b.Dy() != cellH {
			t.Fatalf("pose %d is %v; run go generate", i, b)
		}
	}
	if b := a.far.Bounds(); b.Dx() != stripWidth || b.Dy() != farH {
		t.Fatalf("far strip is %v; run go generate", b)
	}
	if b := a.near.Bounds(); b.Dx() != stripWidth || b.Dy() != nearH || nearY+nearH != ScreenHeight {
		t.Fatalf("near strip is %v", b)
	}
}

// The far strip has the sky baked in behind the range, so the gradient
// drawn above it must be shifted to meet it; the near strip has the sea
// far out at its top.
func TestBackdropColors(t *testing.T) {
	a := newSprites()
	same := func(what string, got color.Color, want color.RGBA) {
		t.Helper()
		r, g, b, _ := got.RGBA()
		if r>>11 != uint32(want.R)>>3 || g>>10 != uint32(want.G)>>2 || b>>11 != uint32(want.B)>>3 {
			t.Errorf("%s is %v, want %v", what, got, want)
		}
	}
	for _, y := range []int{0, farH / 4} {
		same("far strip's corner", a.far.At(0, y), skyGradient.at(farY+y-skyShift))
	}
	same("near strip's top", a.near.At(0, 0), seaFar)
}
