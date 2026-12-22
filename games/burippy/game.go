// Package burippy is a flappy game with the buri from the BuriKaigi 2027
// press kit: each press of A sends the buri leaping up out of the waves off
// Himi, and it has to slip through the gaps in the set nets strung across
// its way, catching the white shrimp that drift in some of them. Touching a
// net, or dropping back into the sea, ends the run. It uses only the
// Ebitengine API, so it also builds with Ebitengine.
//
// The buri and the waves are © BuriKaigi 実行委員会, from the BuriKaigi 2027
// press kit, and are not under ikaten's licenses: see
// ../buri/assets/src/README.md.
package burippy

import (
	ebiten "github.com/sat0ken/ikaten"
	"github.com/sat0ken/ikaten/inpututil"
)

const (
	ScreenWidth  = 240
	ScreenHeight = 240
	tps          = 60

	// The buri's box, in screen pixels, around the middle of its pose:
	// smaller than the picture, so that a fin brushing a net is let off.
	boxW, boxH = 16, 12
	buriX      = 64 // where the buri's box starts across the screen

	gravity  = 0.15 // pixels per tick per tick
	leap     = -3.3 // the speed a press gives, upward
	maxFall  = 4.0
	sea      = 222 // the buri's box under this has dropped into the sea
	sky      = -24 // above this the buri is out of sight; it falls back
	netW     = 32
	gapH     = 74 // the opening in a net
	spacing  = 124
	firstNet = 300 // how far ahead the first net stands
	nets     = 3   // as many as can be on the screen at once
	gapMin   = 36  // the top of a gap, from the top of the screen
	gapMax   = sea - 18 - gapH
	reach    = 64 // how far an opening is from the one before, at most

	speed0, speedMax = 1.3, 2.1 // pixels per tick: faster every 10 nets
	overTicks        = 40       // ticks before a press leaves the result
)

type mode uint8

const (
	modeTitle mode = iota
	modePlay
	modeOver
)

// A net is strung across the buri's way, with an opening from gap to
// gap+gapH. Some openings have a shrimp drifting in them.
type net struct {
	x       float32 // in the world, which scrolls left
	gap     int
	passed  bool
	shrimp  bool
	shrimpY int
}

type Game struct {
	art  *sprites
	back *backdrop

	mode             mode
	ticks, modeTicks int

	// The buri: the top of its box, its speed, and how far the world has
	// scrolled under it.
	y, vy  float32
	scroll float32
	speed  float32

	nets    [nets]net
	score   int // nets passed
	shrimp  int // shrimp caught in this run
	best    int
	newBest bool
	caught  bool // the run ended in a net rather than the sea
	rng     uint32

	// The screen the whole of which has been filled, so that it is opaque.
	filled *ebiten.Image
}

func NewGame() *Game {
	// Draw covers the whole screen anyway.
	ebiten.SetScreenClearedEveryFrame(false)
	g := &Game{art: newSprites(), rng: 2463534242}
	g.back = newBackdrop(g.art)
	g.reset()
	return g
}

func (g *Game) setMode(m mode) { g.mode, g.modeTicks = m, 0 }

// reset puts the buri back in the middle, lays new nets ahead, and shows
// the title.
func (g *Game) reset() {
	g.y, g.vy = 100, 0
	g.score, g.shrimp, g.newBest, g.caught = 0, 0, false, false
	g.speed = speed0
	prev := int(g.y)
	for i := range g.nets {
		g.lay(&g.nets[i], g.scroll+firstNet+float32(i*spacing), prev)
		prev = g.nets[i].gap
	}
	g.setMode(modeTitle)
}

// random returns a number from 0 to n-1 (xorshift, which allocates nothing).
func (g *Game) random(n int) int {
	g.rng ^= g.rng << 13
	g.rng ^= g.rng >> 17
	g.rng ^= g.rng << 5
	return int(g.rng % uint32(n))
}

// lay puts a net at x with a new opening, no more than reach above or
// below prev, the opening before it.
func (g *Game) lay(n *net, x float32, prev int) {
	lo, hi := max(gapMin, prev-reach), min(gapMax, prev+reach)
	gap := lo + g.random(hi-lo+1)
	*n = net{x: x, gap: gap, shrimp: g.random(3) == 0}
	n.shrimpY = gap + gapH/2 - shrimpSize/2
}

func pressed(k ebiten.Key) bool { return inpututil.IsKeyJustPressed(k) }

// leapPressed reports a press of A, B, up, space or enter.
func leapPressed() bool {
	return pressed(ebiten.KeyZ) || pressed(ebiten.KeyX) || pressed(ebiten.KeyArrowUp) ||
		pressed(ebiten.KeySpace) || pressed(ebiten.KeyEnter)
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) Update() error {
	g.ticks++
	g.modeTicks++
	switch g.mode {
	case modeTitle:
		// Behind the title the buri plays on its own.
		if g.step(g.autopilot()) {
			t := g.modeTicks
			g.reset()
			g.modeTicks = t // the title's blinking goes on
		}
		if leapPressed() {
			g.start()
			g.vy = leap
		}
	case modePlay:
		if g.step(leapPressed()) {
			g.caught = g.y+boxH <= sea
			if g.score > g.best {
				g.best, g.newBest = g.score, true
			}
			g.vy = min(g.vy, 0)
			g.setMode(modeOver)
		}
	case modeOver:
		// The buri drops into the sea.
		if g.y < ScreenHeight {
			g.vy = min(g.vy+gravity, maxFall)
			g.y += g.vy
		}
		if g.modeTicks > overTicks && leapPressed() {
			g.reset()
		}
	}
	return nil
}

// start begins a run.
func (g *Game) start() {
	g.reset()
	g.setMode(modePlay)
}

// autopilot leaps when the buri has dropped a little below the middle of
// the next opening, as a player might: for the title and the benchmark. A
// leap rises about half the opening, so it tops out above the middle.
func (g *Game) autopilot() bool {
	next := &g.nets[0]
	for i := range g.nets {
		n := &g.nets[i]
		if n.x-g.scroll+netW >= buriX && (next.x-g.scroll+netW < buriX || n.x < next.x) {
			next = n
		}
	}
	target := float32(next.gap + gapH/2 + 10)
	return g.y+boxH/2 > target && g.vy > 0.6
}

// step moves the buri and the nets by one tick, and reports whether the run
// ended in a net or the sea.
func (g *Game) step(leaping bool) bool {
	if leaping {
		g.vy = leap
	}
	g.vy = min(g.vy+gravity, maxFall)
	g.y += g.vy
	if g.y < sky {
		g.y, g.vy = sky, 0
	}
	g.scroll += g.speed
	for i := range g.nets {
		n := &g.nets[i]
		x := int(n.x - g.scroll)
		if !n.passed && x+netW < buriX {
			n.passed = true
			g.score++
			if g.score%10 == 0 {
				g.speed = min(g.speed+0.1, speedMax)
			}
		}
		if n.shrimp && overlaps(buriX, int(g.y), boxW, boxH, x+netW/2-shrimpSize/2, n.shrimpY, shrimpSize, shrimpSize) {
			n.shrimp = false
			g.shrimp++
		}
		if x+netW < 0 {
			// Gone off the left: lay it again after the last one.
			last := &g.nets[0]
			for j := range g.nets {
				if g.nets[j].x > last.x {
					last = &g.nets[j]
				}
			}
			g.lay(n, last.x+spacing, last.gap)
		}
	}
	return g.hit() || g.y+boxH > sea
}

// hit reports whether the buri's box touches a net.
func (g *Game) hit() bool {
	y := int(g.y)
	for i := range g.nets {
		n := &g.nets[i]
		x := int(n.x - g.scroll)
		if buriX+boxW <= x || buriX >= x+netW {
			continue
		}
		if y < n.gap || y+boxH > n.gap+gapH {
			return true
		}
	}
	return false
}

func overlaps(ax, ay, aw, ah, bx, by, bw, bh int) bool {
	return ax < bx+bw && bx < ax+aw && ay < by+bh && by < ay+ah
}
