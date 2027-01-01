// Package golf is a game of mini golf: nine holes round rails, ponds,
// sand, slopes, bumpers and a sliding gate, seen from above on a 240 by
// 240 screen. Turn with left and right, press A to start the swing and A
// again to hit at the power the meter shows. It uses only the Ebitengine
// API, so it also builds with Ebitengine.
package golf

import (
	ebiten "github.com/sat0ken/ikaten"
	"github.com/sat0ken/ikaten/inpututil"
)

const (
	ScreenWidth  = 240
	ScreenHeight = 240

	maxStrokes = 10 // then the ball is picked up
	powerStep  = 2  // the meter's speed, out of 100 a tick
)

type mode uint8

const (
	modeTitle mode = iota // the demo plays behind the title
	modePlay
	modeCard // the score card, after the ninth hole
)

// The steps of playing a hole.
type phase uint8

const (
	phaseIntro  phase = iota // the hole's number and par
	phaseAim                 // turning
	phaseSwing               // the power meter runs
	phaseRoll                // the ball rolls
	phaseSplash              // into the water
	phaseDone                // in the cup, or picked up
)

var holeNames = [holeCount]string{
	"STRAIGHT ON", "THE CORNER", "THE POND", "DOWNHILL", "BUMPERS",
	"THE GATE", "THE SNAKE", "THE ISLAND", "LAST HOLE",
}

type Game struct {
	art  *sprites
	view *view

	mode              mode
	phase             phase
	ticks, modeTicks  int
	phaseTicks, shots int // shots: hit on this hole, without penalties

	hole    int
	c       course
	b       ball
	r       roller
	from    [2]int32 // where the ball was hit from
	angle   int
	power   int
	falling bool // the meter is going down

	strokes [holeCount]int
	best    int // the best round, 0 for none
	newBest bool
}

func NewGame() *Game {
	// Draw paints only the tiles that change.
	ebiten.SetScreenClearedEveryFrame(false)
	g := &Game{art: newSprites(), view: &view{}}
	g.toTitle()
	return g
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) setMode(m mode)   { g.mode, g.modeTicks = m, 0 }
func (g *Game) setPhase(p phase) { g.phase, g.phaseTicks = p, 0 }

func (g *Game) toTitle() {
	g.setMode(modeTitle)
	g.load(0)
	g.aim()
}

// load lays out a hole and puts the ball on the tee.
func (g *Game) load(i int) {
	g.hole = i
	g.c.load(&holes[i])
	g.b = ball{x: g.c.tee[0], y: g.c.tee[1]}
	g.from = g.c.tee
	g.shots = 0
	g.strokes[i] = 0
	g.view.layout(&g.c, i)
	g.setPhase(phaseIntro)
}

// aim gets ready for the next shot, pointing at the cup.
func (g *Game) aim() {
	g.angle = angleTo(g.c.cup[0]-g.b.x, g.c.cup[1]-g.b.y)
	g.setPhase(phaseAim)
}

func (g *Game) start() {
	g.setMode(modePlay)
	g.newBest = false
	g.strokes = [holeCount]int{} // the demo's
	g.load(0)
}

// input is what the player, or the demo, does on a tick.
type input struct {
	turn          int // steps of the angle, clockwise
	swing, cancel bool
}

func pressed(k ebiten.Key) bool { return inpututil.IsKeyJustPressed(k) }

func swingPressed() bool {
	return pressed(ebiten.KeyZ) || pressed(ebiten.KeySpace) || pressed(ebiten.KeyEnter)
}

// turnSteps turns once for a tap, then faster the longer a key is held.
func turnSteps(held int) int {
	switch {
	case held == 1:
		return 1
	case held < 12:
		return 0
	case held < 40:
		return 2
	}
	return 6
}

func readInput() input {
	in := input{swing: swingPressed(), cancel: pressed(ebiten.KeyX)}
	in.turn = turnSteps(inpututil.KeyPressDuration(ebiten.KeyArrowRight)) - turnSteps(inpututil.KeyPressDuration(ebiten.KeyArrowLeft))
	// Up and down turn a step at a time, for the last touch.
	if d := inpututil.KeyPressDuration(ebiten.KeyArrowDown); d == 1 || d > 20 && d%4 == 0 {
		in.turn++
	}
	if d := inpututil.KeyPressDuration(ebiten.KeyArrowUp); d == 1 || d > 20 && d%4 == 0 {
		in.turn--
	}
	return in
}

func (g *Game) Update() error {
	g.ticks++
	g.modeTicks++
	g.phaseTicks++
	switch g.mode {
	case modeTitle:
		g.play(g.autopilot())
		if g.modeTicks > 20 && swingPressed() {
			g.start()
		}
	case modePlay:
		g.play(readInput())
	case modeCard:
		if g.modeTicks > 40 && swingPressed() {
			g.toTitle()
		}
	}
	return nil
}

// play plays a tick of the hole.
func (g *Game) play(in input) {
	g.c.moveGate(&g.b)
	switch g.phase {
	case phaseIntro:
		if g.phaseTicks > 100 || g.phaseTicks > 10 && in.swing {
			g.aim()
		}
	case phaseAim:
		g.angle = (g.angle + in.turn) & (angles - 1)
		if in.swing {
			g.power, g.falling = 0, false
			g.setPhase(phaseSwing)
		}
	case phaseSwing:
		if in.cancel {
			g.setPhase(phaseAim)
			break
		}
		if in.swing {
			g.swing()
			break
		}
		if g.falling {
			g.power -= powerStep
			if g.power <= 0 {
				g.power, g.falling = 0, false
			}
		} else {
			g.power += powerStep
			if g.power >= 100 {
				g.power, g.falling = 100, true
			}
		}
	case phaseRoll:
		switch g.c.roll(&g.b, &g.r) {
		case stopped:
			g.next()
		case sunk:
			g.finish()
		case splashed:
			g.strokes[g.hole]++ // a stroke for the water
			g.setPhase(phaseSplash)
		}
	case phaseSplash:
		if g.phaseTicks > 50 {
			g.b = ball{x: g.from[0], y: g.from[1]}
			g.next()
		}
	case phaseDone:
		if g.phaseTicks > 140 || g.phaseTicks > 40 && in.swing {
			g.nextHole()
		}
	}
}

// swing hits the ball at the power on the meter.
func (g *Game) swing() {
	g.from = [2]int32{g.b.x, g.b.y}
	hit(&g.b, g.angle, max(g.power, powerStep))
	g.strokes[g.hole]++
	g.shots++
	g.r = roller{mark: g.from}
	g.setPhase(phaseRoll)
}

// next gets ready for the next shot, or picks the ball up after too many.
func (g *Game) next() {
	if g.strokes[g.hole] >= maxStrokes {
		g.strokes[g.hole] = maxStrokes
		g.finish()
		return
	}
	g.aim()
}

func (g *Game) finish() { g.setPhase(phaseDone) }

// sunk reports whether the ball is in the cup.
func (g *Game) sunk() bool { return g.b.x == g.c.cup[0] && g.b.y == g.c.cup[1] }

func (g *Game) nextHole() {
	if g.mode == modeTitle {
		// The demo goes round the holes for ever, without the cards.
		g.load((g.hole + 1) % holeCount)
		g.aim()
		return
	}
	if g.hole+1 < holeCount {
		g.load(g.hole + 1)
		return
	}
	if t := g.total(); g.best == 0 || t < g.best {
		g.best, g.newBest = t, true
	}
	g.setMode(modeCard)
}

// total is the strokes so far, and par is the par of those holes.
func (g *Game) total() int {
	t := 0
	for i := range holeCount {
		t += g.strokes[i]
	}
	return t
}

func (g *Game) parSoFar() int {
	p := 0
	for i := range min(g.hole+1, holeCount) {
		p += holes[i].par
	}
	return p
}

func totalPar() int {
	p := 0
	for i := range holes {
		p += holes[i].par
	}
	return p
}

// autopilot plays the demo: it turns to the shot in the demo's list, and
// lets the meter run up to the power.
func (g *Game) autopilot() input {
	var in input
	angle, power := g.demoShot()
	switch g.phase {
	case phaseAim:
		d := (angle-g.angle+angles/2)&(angles-1) - angles/2
		in.turn = max(-8, min(8, d))
		in.swing = d == 0 && g.phaseTicks > 40
	case phaseSwing:
		in.swing = !g.falling && g.power >= power
	case phaseDone:
		in.swing = g.phaseTicks > 60
	}
	return in
}

// demoShot is the next shot the demo plays: from the list for the hole,
// or, past its end, at the cup with a power for how far it is.
func (g *Game) demoShot() (angle, power int) {
	if s := demoShots[g.hole]; g.shots < len(s) {
		return s[g.shots][0], s[g.shots][1]
	}
	dx, dy := g.c.cup[0]-g.b.x, g.c.cup[1]-g.b.y
	d := isqrt(dx/one*dx/one + dy/one*dy/one)
	return angleTo(dx, dy), max(10, min(100, int(d)*2/7+10)) &^ 1
}
