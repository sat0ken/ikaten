// Package burinet is a game of set-net fishing for buri in Toyama Bay, off
// Himi, seen from above. Schools of buri come in along the shore; the
// leader net turns them up through the playground into the box net. Steer
// the boat to drive them in, for they flee it, and press A beside the box
// to haul it before the fish find the way out. Dolphins scatter the
// schools, and a jellyfish in the box halves the catch. The morning ends at
// dawn. It uses only the Ebitengine API, so it also builds with Ebitengine.
//
// The buri on the title is © BuriKaigi 実行委員会, from the BuriKaigi 2027
// press kit, and is not under ikaten's licenses: see
// ../buri/assets/src/README.md. The rest is drawn in code.
package burinet

import (
	ebiten "github.com/sat0ken/ikaten"
	"github.com/sat0ken/ikaten/inpututil"
)

const (
	ScreenWidth  = 240
	ScreenHeight = 240
	boardH       = 16
	tps          = 60

	roundTicks = 150 * tps // the morning, until dawn
	readyTicks = 90
	overTicks  = 60 // before a press leaves the result

	haulTicks  = 150
	drawnTicks = 120 // the box is drawn in over these
	haulReach  = 14  // how near the box the boat must be to haul

	boatR     = 5
	boatAccel = 0.09
	boatDrag  = 0.94
	boatTop   = 1.6

	maxJellies = 3
	jellyLife  = 40 * tps // then it sinks
	jellyR     = 4
	dolphinR   = 6
	maxPopups  = 3
)

type mode uint8

const (
	modeTitle mode = iota // the demo fishes behind the title
	modePlay
	modeOver
)

type boat struct {
	mover
	facing uint8 // 0 is right, then clockwise in eighths
}

type dolphin struct {
	mover
	alive bool
	baseY float32
	ticks int
}

type jelly struct {
	mover
	alive bool
	ticks int
}

// A popup is a few words floating up from where something happened.
type popup struct {
	x, y  float32
	ticks int
	kg    int // 0 for none
	text  string
}

// A wake is foam left behind the boat.
type wake struct {
	x, y float32
	age  int
}

type Game struct {
	art  *sprites
	view *view

	mode             mode
	ticks, modeTicks int

	boat     boat
	fish     [maxFish]fish
	schools  [maxSchools]school
	schools0 int // schools sent in this morning
	lastSent int
	dolphin  dolphin
	jellies  [maxJellies]jelly
	box      box
	hauling  int // ticks into a haul, 0 for none
	netBuf   [len(fixedNets) + 6]seg
	popups   [maxPopups]popup
	wakes    [10]wake
	rng      uint32

	caught  [kindCount]int
	kg      int
	hauls   int
	best    int
	newBest bool
}

func NewGame() *Game {
	// Draw paints only the tiles that change.
	ebiten.SetScreenClearedEveryFrame(false)
	g := &Game{art: newSprites(), view: &view{}, rng: 2463534242}
	g.view.layout()
	g.toTitle()
	return g
}

func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	return ScreenWidth, ScreenHeight
}

func (g *Game) setMode(m mode) { g.mode, g.modeTicks = m, 0 }

// reset clears the bay for a new morning.
func (g *Game) reset() {
	g.boat = boat{mover: mover{x: 40, y: 170}}
	g.fish = [maxFish]fish{}
	g.schools = [maxSchools]school{}
	g.schools0, g.lastSent = 0, 0
	g.dolphin = dolphin{}
	g.jellies = [maxJellies]jelly{}
	g.box = fullBox()
	g.hauling = 0
	g.popups = [maxPopups]popup{}
	g.wakes = [10]wake{}
	g.caught = [kindCount]int{}
	g.kg, g.hauls = 0, 0
}

func (g *Game) toTitle() {
	g.reset()
	g.setMode(modeTitle)
}

func (g *Game) start() {
	g.reset()
	g.newBest = false
	g.setMode(modePlay)
}

// elapsed is the ticks of the morning gone, and left the ticks to dawn.
func (g *Game) elapsed() int {
	if g.mode == modePlay {
		return max(0, g.modeTicks-readyTicks)
	}
	return g.modeTicks % (roundTicks + 4*tps)
}

func (g *Game) left() int { return max(0, roundTicks-g.elapsed()) }

func pressed(k ebiten.Key) bool { return inpututil.IsKeyJustPressed(k) }

func aPressed() bool {
	return pressed(ebiten.KeyZ) || pressed(ebiten.KeySpace) || pressed(ebiten.KeyEnter)
}

func axis(neg, pos ebiten.Key) float32 {
	var v float32
	if ebiten.IsKeyPressed(neg) {
		v--
	}
	if ebiten.IsKeyPressed(pos) {
		v++
	}
	return v
}

func (g *Game) Update() error {
	g.ticks++
	g.modeTicks++
	switch g.mode {
	case modeTitle:
		if g.elapsed() == 0 {
			g.reset() // the demo starts a new morning
		}
		dx, dy, haul := g.autopilot()
		g.fishTick(dx, dy, haul)
		if g.modeTicks > 20 && aPressed() {
			g.start()
		}
	case modePlay:
		if g.modeTicks <= readyTicks {
			break
		}
		g.fishTick(axis(ebiten.KeyArrowLeft, ebiten.KeyArrowRight), axis(ebiten.KeyArrowUp, ebiten.KeyArrowDown), aPressed())
		if g.left() == 0 && g.hauling == 0 {
			if g.kg > g.best {
				g.best, g.newBest = g.kg, true
			}
			g.setMode(modeOver)
		}
	case modeOver:
		g.tickPopups()
		if g.modeTicks > overTicks && aPressed() {
			g.toTitle()
		}
	}
	return nil
}

// fishTick plays a tick of the morning, with the boat steered by dx, dy
// and A pressed if haul.
func (g *Game) fishTick(dx, dy float32, haul bool) {
	el := g.elapsed()
	if g.left() > 0 {
		// A new school when the bay is empty, or a while after the last.
		alive := 0
		for i := range g.schools {
			if g.schools[i].alive {
				alive++
			}
		}
		if alive == 0 && el-g.lastSent > tps || alive < maxSchools && el-g.lastSent > 22*tps {
			g.spawnSchool()
			g.lastSent = el
		}
		if el > 50*tps && el%(32*tps) == 0 {
			g.sendDolphin()
		}
		if el > 25*tps && el%(21*tps) == 0 {
			g.sendJelly()
		}
	}
	nets := g.nets()
	g.steer(dx, dy, nets)
	if haul && g.hauling == 0 && g.left() > 0 && g.nearBox() {
		g.hauling = 1
	}
	g.haul()
	nets = g.nets()
	g.swim(nets)
	g.moveDolphin(nets)
	g.drift(nets)
	g.tickPopups()
}

// steer moves the boat: it speeds up the way the stick points and slows
// when let go.
func (g *Game) steer(dx, dy float32, nets []seg) {
	b := &g.boat
	if dx != 0 && dy != 0 {
		dx, dy = dx*0.7071, dy*0.7071
	}
	b.vx = (b.vx + dx*boatAccel) * boatDrag
	b.vy = (b.vy + dy*boatAccel) * boatDrag
	if s := sqrt(b.vx*b.vx + b.vy*b.vy); s > boatTop {
		b.vx, b.vy = b.vx/s*boatTop, b.vy/s*boatTop
	}
	b.x += b.vx
	b.y += b.vy
	b.keepOff(nets, boatR)
	b.x = max(boatR, min(seaW-boatR, b.x))
	b.y = max(boatR, min(shoreY-boatR, b.y))
	if dx != 0 || dy != 0 {
		b.facing = heading(dx, dy) / 2
	}
	// Foam behind it while it moves.
	if g.ticks%4 == 0 && b.vx*b.vx+b.vy*b.vy > 0.25 {
		w := &g.wakes[g.ticks/4%len(g.wakes)]
		*w = wake{x: b.x - b.vx*5, y: b.y - b.vy*5}
	}
	for i := range g.wakes {
		g.wakes[i].age++
	}
}

// nearBox reports whether the boat is beside the box, outside it, near
// enough to haul.
func (g *Game) nearBox() bool {
	b := &g.boat
	bx := g.box
	if bx.inside(b.x, b.y) {
		return false
	}
	dx := max(bx.x0-b.x, b.x-bx.x1, 0)
	dy := max(bx.y0-b.y, b.y-bx.y1, 0)
	return dx*dx+dy*dy < haulReach*haulReach
}

// haul draws the box in, shuts its mouth, and at the end lands the fish in
// it: their weight, halved if a jellyfish came up with them.
func (g *Game) haul() {
	if g.hauling == 0 {
		return
	}
	g.hauling++
	g.box = shrunk(1 - 0.55*float32(min(g.hauling, drawnTicks))/drawnTicks)
	if g.hauling < haulTicks {
		return
	}
	kg, n := 0, 0
	for i := range g.fish {
		f := &g.fish[i]
		if f.alive && g.box.inside(f.x, f.y) {
			kg += kinds[f.kind].kg
			g.caught[f.kind]++
			n++
			f.alive = false
		}
	}
	jellies := false
	for i := range g.jellies {
		j := &g.jellies[i]
		if j.alive && g.box.inside(j.x, j.y) {
			jellies = true
			j.alive = false
		}
	}
	cx, cy := float32(boxX0+boxX1)/2, float32(boxY0+boxY1)/2
	switch {
	case n == 0:
		g.pop(cx, cy, 0, "EMPTY")
	case jellies:
		kg /= 2
		g.pop(cx, cy, kg, "JELLYFISH! ")
	default:
		g.pop(cx, cy, kg, "")
	}
	g.kg += kg
	g.hauls++
	g.box = fullBox()
	g.hauling = 0
}

func (g *Game) pop(x, y float32, kg int, text string) {
	p := &g.popups[0] // the one with least time left
	for i := range g.popups {
		if g.popups[i].ticks < p.ticks {
			p = &g.popups[i]
		}
	}
	*p = popup{x: x, y: y, ticks: 100, kg: kg, text: text}
}

func (g *Game) tickPopups() {
	for i := range g.popups {
		p := &g.popups[i]
		if p.ticks > 0 {
			p.ticks--
			if p.ticks%3 == 0 {
				p.y -= 1
			}
		}
	}
}

// sendDolphin sends a dolphin across the bay, rising and falling.
func (g *Game) sendDolphin() {
	if g.dolphin.alive {
		return
	}
	dir := float32(1)
	x := float32(-12)
	if g.random(2) == 0 {
		dir, x = -1, seaW+12
	}
	y := float32(40 + g.random(140))
	g.dolphin = dolphin{mover: mover{x: x, y: y, vx: dir * 1.5}, alive: true, baseY: y}
}

func (g *Game) moveDolphin(nets []seg) {
	d := &g.dolphin
	if !d.alive {
		return
	}
	d.ticks++
	// Weaving: a triangle wave on its way across.
	t := d.ticks % 120
	if t > 60 {
		t = 120 - t
	}
	d.vy = (float32(t) - 30) / 60
	if d.y > d.baseY+30 {
		d.vy = -0.5
	} else if d.y < d.baseY-30 {
		d.vy = 0.5
	}
	// The boat heads it off: it turns back the way it came.
	if dx, dy := g.boat.x-d.x, g.boat.y-d.y; dx*d.vx > 0 && dx*dx+dy*dy < 22*22 {
		d.vx = -d.vx
		g.pop(d.x, d.y-12, 0, "SHOO!")
	}
	d.x += d.vx
	d.y += d.vy
	vx := d.vx
	d.keepOff(nets, dolphinR)
	d.vx = vx // it slides along a net, and swims on past it
	d.y = max(dolphinR, min(fishFloor, d.y))
	if d.x < -30 || d.x > seaW+30 || d.ticks > 8*tps { // or it dives, caught on a net
		d.alive = false
	}
}

// sendJelly lets a jellyfish drift in from a side or from out at sea.
func (g *Game) sendJelly() {
	for i := range g.jellies {
		j := &g.jellies[i]
		if j.alive {
			continue
		}
		var x, y float32
		switch g.random(3) {
		case 0:
			x, y = -6, float32(30+g.random(150))
		case 1:
			x, y = seaW+6, float32(30+g.random(150))
		default:
			x, y = float32(20+g.random(200)), -6
		}
		tx, ty := float32(60+g.random(120)), float32(40+g.random(120))
		dx, dy := tx-x, ty-y
		d := sqrt(dx*dx + dy*dy)
		*j = jelly{mover: mover{x: x, y: y, vx: dx / d * 0.16, vy: dy / d * 0.16}, alive: true}
		return
	}
}

// drift moves the jellyfish with the tide; the boat pushes them aside.
func (g *Game) drift(nets []seg) {
	b := &g.boat
	for i := range g.jellies {
		j := &g.jellies[i]
		if !j.alive {
			continue
		}
		x, y := j.x+j.vx, j.y+j.vy
		if dx, dy := x-b.x, y-b.y; dx*dx+dy*dy < (boatR+jellyR)*(boatR+jellyR) {
			d := sqrt(dx*dx + dy*dy)
			if d < 0.01 {
				dx, dy, d = 1, 0, 1
			}
			x, y = b.x+dx/d*(boatR+jellyR), b.y+dy/d*(boatR+jellyR)
		}
		ox, oy := j.vx, j.vy
		j.x, j.y = x, y
		j.keepOff(nets, jellyR)
		j.vx, j.vy = ox, oy // the tide carries on
		j.y = min(j.y, fishFloor)
		j.ticks++
		if j.x < -12 || j.x > seaW+12 || j.y < -12 || j.ticks > jellyLife {
			j.alive = false
		}
	}
}

// autopilot fishes for the demo: it comes round behind the fish outside
// the box, so that they flee toward the playground, and hauls once enough
// are in.
func (g *Game) autopilot() (dx, dy float32, haul bool) {
	in, out := g.fishIn()
	b := &g.boat
	var tx, ty float32
	if g.hauling > 0 {
		return 0, 0, false
	}
	if in >= 6 && (out < 4 || in >= 14) || in > 0 && g.left() < 8*tps {
		// To the top of the box, and haul.
		tx, ty = float32(boxX0+boxX1)/2, boxY0-9
		if g.nearBox() {
			return 0, 0, true
		}
	} else if out > 0 {
		var cx, cy float32
		for i := range g.fish {
			f := &g.fish[i]
			if f.alive && !f.inBox {
				cx += f.x
				cy += f.y
			}
		}
		cx, cy = cx/float32(out), cy/float32(out)
		// Behind them, as seen from the mouth of the playground.
		mx, my := float32(leaderX), float32(wingY+8)
		ddx, ddy := cx-mx, cy-my
		d := sqrt(ddx*ddx + ddy*ddy)
		if d < 1 {
			d = 1
		}
		tx, ty = cx+ddx/d*34, cy+ddy/d*34
	} else {
		tx, ty = 60, 170
	}
	tx, ty = g.waypoint(tx, ty)
	if ddx := tx - b.x; ddx > 3 {
		dx = 1
	} else if ddx < -3 {
		dx = -1
	}
	if ddy := ty - b.y; ddy > 3 {
		dy = 1
	} else if ddy < -3 {
		dy = -1
	}
	return dx, dy, false
}

// waypoint returns where to head for to reach x, y: straight there, or by
// a point round the nets when they are in the way.
func (g *Game) waypoint(x, y float32) (float32, float32) {
	b := &g.boat
	nets := g.nets()
	clear := func(ax, ay, bx, by float32) bool {
		for i := range nets {
			if nets[i].crosses(ax, ay, bx, by) {
				return false
			}
		}
		return true
	}
	if clear(b.x, b.y, x, y) {
		return x, y
	}
	ways := [...][2]float32{{boxX0 - 12, boxY0 - 12}, {boxX1 + 12, boxY0 - 12}, {boxX0 - 14, boxY1 + 10}, {boxX1 + 14, boxY1 + 10}, {wingX0 - 12, wingY + 12}, {wingX1 + 12, wingY + 12}}
	best, bestD := -1, float32(1e9)
	for i, w := range ways {
		if !clear(b.x, b.y, w[0], w[1]) {
			continue
		}
		d := sqrt((w[0]-b.x)*(w[0]-b.x)+(w[1]-b.y)*(w[1]-b.y)) + sqrt((w[0]-x)*(w[0]-x)+(w[1]-y)*(w[1]-y))
		if !clear(w[0], w[1], x, y) {
			d += 200 // a second turn on the way
		}
		if d < bestD {
			best, bestD = i, d
		}
	}
	if best < 0 {
		return x, y
	}
	return ways[best][0], ways[best][1]
}
