package golf

import (
	"testing"

	ebiten "github.com/sat0ken/ikaten"
	"github.com/sat0ken/ikaten/hardware"
)

// Every hole is 30 tiles across, with one tee and one cup, and its green
// is closed in by rails: no flood from the tee reaches the outside.
func TestHoles(t *testing.T) {
	for h := range holes {
		var c course
		c.load(&holes[h])
		tees, cups := 0, 0
		for y, row := range holes[h].rows {
			if len(row) != cols {
				t.Fatalf("hole %d row %d is %d wide", h+1, y, len(row))
			}
			for x := range len(row) {
				switch row[x] {
				case 'T':
					tees++
				case 'O':
					cups++
				}
			}
		}
		if tees != 1 || cups != 1 {
			t.Fatalf("hole %d has %d tees and %d cups", h+1, tees, cups)
		}
		seen := map[[2]int]bool{}
		stack := [][2]int{{int(c.tee[0]>>8) / tileSize, int(c.tee[1]>>8) / tileSize}}
		for len(stack) > 0 {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if seen[p] {
				continue
			}
			seen[p] = true
			for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				x, y := p[0]+d[0], p[1]+d[1]
				switch holes[h].rows[y][x] {
				case ' ':
					t.Fatalf("hole %d: the green reaches the outside at %d, %d", h+1, x, y)
				case '#':
				default:
					stack = append(stack, [2]int{x, y})
				}
			}
		}
		cup := [2]int{int(c.cup[0]>>8) / tileSize, int(c.cup[1]>>8) / tileSize}
		if !seen[cup] {
			t.Fatalf("hole %d: the cup cannot be reached", h+1)
		}
	}
}

// open is a course with nothing on it but green, closed in far away.
func open() *course {
	h := &hole{par: 3}
	for y := range rows {
		r := []byte("##############################")
		if y > 0 && y < rows-1 {
			for x := 1; x < cols-1; x++ {
				r[x] = '.'
			}
		}
		h.rows[y] = string(r)
	}
	h.rows[1] = "#T..........................O#"
	var c course
	c.load(h)
	return &c
}

// rollOut rolls a ball until it stops, and returns how far it went.
func rollOut(c *course, b *ball) int {
	x0 := b.x
	var r roller
	for range 10000 {
		if e := c.roll(b, &r); e != rolling {
			break
		}
	}
	return int(b.x-x0) >> 8
}

// A full shot runs about 350 pixels on the green, the length of the
// longest holes and more; sand stops it in under 60.
func TestShotLength(t *testing.T) {
	c := open()
	b := ball{x: 20 * one, y: 100 * one}
	hit(&b, 0, 100)
	// The open course is only 224 across, so roll it to and fro.
	full := 0
	var r roller
	for range 10000 {
		x := b.x
		if c.roll(&b, &r) != rolling {
			break
		}
		full += abs(int(b.x-x) >> 8)
	}
	t.Logf("a full shot runs %d pixels", full)
	if full < 300 || full > 420 {
		t.Fatalf("a full shot runs %d pixels", full)
	}

	h := *c.h
	for y := 2; y < rows-1; y++ {
		h.rows[y] = "#ssssssssssssssssssssssssssss#"
	}
	c.load(&h)
	b = ball{x: 20 * one, y: 100 * one}
	hit(&b, 0, 100)
	if d := rollOut(c, &b); d < 20 || d > 60 {
		t.Fatalf("a full shot runs %d pixels in sand", d)
	}
}

// However it is hit, the ball stays on the green: it bounces off the rails
// and the corners and is never inside one.
func TestRails(t *testing.T) {
	seed := uint32(12345)
	random := func(n int) int {
		seed ^= seed << 13
		seed ^= seed >> 17
		seed ^= seed << 5
		return int(seed % uint32(n))
	}
	for h := range holes {
		var c course
		c.load(&holes[h])
		b := ball{x: c.tee[0], y: c.tee[1]}
		for shot := range 60 {
			hit(&b, random(angles), 20+random(81))
			var r roller
			for tick := 0; ; tick++ {
				c.moveGate(&b)
				e := c.roll(&b, &r)
				if c.rail(int(b.x>>8), int(b.y>>8)) {
					t.Fatalf("hole %d shot %d: the ball is in a rail at %d, %d", h+1, shot, b.x>>8, b.y>>8)
				}
				if e == splashed || e == sunk {
					b = ball{x: c.tee[0], y: c.tee[1]}
				}
				if e != rolling {
					break
				}
				if tick > 3000 {
					t.Fatalf("hole %d shot %d: the ball never stops", h+1, shot)
				}
			}
		}
	}
}

// The demo, with no one at the keys, goes round all nine holes and sinks
// each in par or better with its shots, then starts again.
func TestDemo(t *testing.T) {
	g := NewGame()
	hole, strokes := 0, 0
	for range 60 * 60 * 10 {
		if g.phase == phaseDone && g.phaseTicks == 1 {
			if !g.sunk() || g.strokes[hole] > holes[hole].par {
				t.Fatalf("hole %d: %d strokes, sunk %v", hole+1, g.strokes[hole], g.sunk())
			}
			strokes += g.strokes[hole]
			hole = (hole + 1) % holeCount
			if hole == 0 {
				t.Logf("the demo goes round in %d", strokes)
				return
			}
		}
		g.Update()
		if g.mode != modeTitle {
			t.Fatalf("mode %d", g.mode)
		}
	}
	t.Fatalf("the demo is stuck on hole %d", g.hole+1)
}

// A round: the shots are the demo's, made through the play path, and the
// score card follows the ninth hole with the best kept. The demo's strokes
// before it do not count.
func TestRound(t *testing.T) {
	g := NewGame()
	for range 60 * 30 {
		g.Update()
	}
	g.start()
	if g.total() != 0 {
		t.Fatalf("a round starts with %d strokes", g.total())
	}
	for tick := 0; g.mode == modePlay; tick++ {
		g.ticks++
		g.phaseTicks++
		g.play(g.autopilot())
		if tick > 60*60*10 {
			t.Fatalf("stuck on hole %d", g.hole+1)
		}
	}
	if g.mode != modeCard || g.best != g.total() || !g.newBest || g.total() > totalPar() {
		t.Fatalf("mode %d, best %d, total %d", g.mode, g.best, g.total())
	}
	g.modeTicks = 50
	g.toTitle()
	if g.mode != modeTitle || g.best == 0 {
		t.Fatalf("mode %d best %d", g.mode, g.best)
	}
}

// Into the water: the ball goes back where it was hit from, a stroke more.
func TestWater(t *testing.T) {
	g := NewGame()
	g.start()
	g.load(2) // the pond
	g.aim()
	g.b = ball{x: 8 * tileSize * one, y: 17 * tileSize * one}
	g.angle, g.power = angles*3/4, 40 // straight up into the pond
	g.swing()
	from := g.from
	for range 400 {
		g.phaseTicks++
		g.play(input{})
		if g.phase == phaseAim {
			break
		}
	}
	if g.phase != phaseAim || g.b.x != from[0] || g.b.y != from[1] || g.strokes[2] != 2 {
		t.Fatalf("phase %d, ball at %d, %d, strokes %d", g.phase, g.b.x>>8, g.b.y>>8, g.strokes[2])
	}
}

// On a slope the ball rolls down by itself, and stops against a rail.
func TestSlope(t *testing.T) {
	var c course
	c.load(&holes[3])
	b := ball{x: (24*tileSize + 4) * one, y: (10 * tileSize) * one}
	if rollOut(&c, &b); b.y>>8 < 20*tileSize {
		t.Fatalf("the ball stopped at %d, %d", b.x>>8, b.y>>8)
	}
}

// The gate waits rather than run into a ball in its way.
func TestGate(t *testing.T) {
	var c course
	c.load(&holes[5])
	g := &c.h.gate
	b := ball{x: int32(g.x+g.w/2) * one, y: int32(g.y+g.dy+g.h/2) * one}
	moved := false
	for range g.period * 2 {
		c.moveGate(&b)
		if hit, _, _ := c.touching(b.x, b.y); hit {
			t.Fatalf("the gate runs into the ball at phase %d", c.gatePhase)
		}
		moved = moved || c.gatePhase > 0
	}
	if !moved || c.gatePhase >= g.period {
		t.Fatalf("the gate moved to phase %d", c.gatePhase)
	}
}

// After ten strokes the ball is picked up.
func TestPickUp(t *testing.T) {
	g := NewGame()
	g.start()
	g.aim()
	for range maxStrokes {
		g.angle, g.power = 0, 4
		g.swing()
		for g.phase == phaseRoll {
			g.play(input{})
		}
	}
	if g.phase != phaseDone || g.sunk() || g.strokes[0] != maxStrokes {
		t.Fatalf("phase %d, strokes %d", g.phase, g.strokes[0])
	}
}

// The meter runs up to 100 and back down, and B stops the swing.
func TestMeter(t *testing.T) {
	g := NewGame()
	g.start()
	g.aim()
	g.play(input{swing: true})
	top := 0
	for range 100 {
		g.play(input{})
		top = max(top, g.power)
	}
	if top != 100 || g.power != 0 || g.phase != phaseSwing {
		t.Fatalf("top %d, power %d, phase %d", top, g.power, g.phase)
	}
	g.play(input{cancel: true})
	if g.phase != phaseAim {
		t.Fatalf("phase %d", g.phase)
	}
	a := g.angle
	g.play(input{turn: -3})
	if g.angle != (a-3)&(angles-1) {
		t.Fatalf("angle %d after %d", g.angle, a)
	}
}

// keyGolf presses A on the title through RunGame, in the engine's input
// path, then turns with the right key.
type keyGolf struct {
	*Game
	n      int
	start0 int
}

func (k *keyGolf) Update() error {
	k.n++
	ebiten.SetKeyState(ebiten.KeyZ, k.n == 30)
	ebiten.SetKeyState(ebiten.KeyArrowRight, k.n >= 200 && k.n < 260)
	ebiten.SetKeyState(ebiten.KeyEnter, k.n == 120)
	if err := k.Game.Update(); err != nil {
		return err
	}
	if k.n == 199 {
		k.start0 = k.angle
	}
	if k.n > 270 {
		return ebiten.Termination
	}
	return nil
}

func TestKeys(t *testing.T) {
	ebiten.SetTPS(1000)
	defer ebiten.SetTPS(60)
	ebiten.SetHardware(&hardware.Headless{Width: 240, Height: 240})
	k := &keyGolf{Game: NewGame()}
	if err := ebiten.RunGame(k); err != nil {
		t.Fatal(err)
	}
	ebiten.SetKeyState(ebiten.KeyArrowRight, false)
	turned := (k.angle - k.start0) & (angles - 1)
	if k.mode != modePlay || k.phase != phaseAim || turned < 100 || turned > 200 {
		t.Fatalf("mode %d, phase %d, turned %d", k.mode, k.phase, turned)
	}
}

// Drawing a frame allocates nothing, in each mode and phase.
func TestDrawAllocs(t *testing.T) {
	screen := ebiten.NewImage(ScreenWidth, ScreenHeight)
	g := NewGame()
	check := func(what string) {
		t.Helper()
		g.Draw(screen)
		if n := testing.AllocsPerRun(5, func() { g.ticks++; g.Draw(screen) }); n != 0 {
			t.Errorf("%s: %v allocations", what, n)
		}
	}
	check("title")
	g.start()
	check("intro")
	g.load(2)
	g.aim()
	check("aim")
	g.setPhase(phaseSwing)
	g.power = 60
	check("swing")
	g.setPhase(phaseSplash)
	check("splash")
	g.b.x, g.b.y = g.c.cup[0], g.c.cup[1]
	g.setPhase(phaseDone)
	g.phaseTicks = 40
	check("done")
	g.setMode(modeCard)
	check("card")
}

// Painting only the tiles that change leaves the screen as painting all
// of it would: the demo is drawn frame by frame, and each frame is checked
// against a fresh screen drawn whole.
func TestDrawChanges(t *testing.T) {
	screen := ebiten.NewImage(ScreenWidth, ScreenHeight)
	fresh := ebiten.NewImage(ScreenWidth, ScreenHeight)
	a := make([]byte, 4*ScreenWidth*ScreenHeight)
	b := make([]byte, 4*ScreenWidth*ScreenHeight)
	g := NewGame()
	for tick := range 60 * 40 {
		g.Update()
		if g.mode == modeTitle && tick == 60*20 {
			g.start()
		}
		if g.mode == modePlay && g.phase == phaseAim && g.phaseTicks == 50 {
			g.play(input{swing: true})
		}
		if g.mode == modePlay && g.phase == phaseSwing && g.power >= 70 {
			g.play(input{swing: true})
		}
		g.Draw(screen)
		if tick%7 != 0 {
			continue
		}
		v := g.view
		saved := *v
		v.full = true
		g.Draw(fresh)
		*v = saved
		screen.ReadPixels(a)
		fresh.ReadPixels(b)
		for i := range a {
			if a[i] != b[i] {
				p := i / 4
				t.Fatalf("tick %d (hole %d, mode %d, phase %d): pixel %d, %d differs", tick, g.hole+1, g.mode, g.phase, p%ScreenWidth, p/ScreenWidth)
			}
		}
	}
}

// A hole keeps few tiles: the most is well under the 255 a byte could
// count, a few dozen KB of RAM at most.
func TestTiles(t *testing.T) {
	var v view
	most := 0
	for h := range holes {
		var c course
		c.load(&holes[h])
		v.layout(&c, h)
		most = max(most, len(v.img))
	}
	t.Logf("at most %d tiles", most)
	if most > 200 {
		t.Fatalf("%d tiles", most)
	}
}
