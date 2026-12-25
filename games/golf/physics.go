package golf

import "math"

// The ball rolls in fixed point, so that a shot ends in the same place on
// every machine: the demo's shots, found on a PC, sink on the badge too.
// Positions are in 1/256 pixels of the course, speeds in 1/256 pixels a
// tick, and sines and normals in 1/4096.
const (
	one     = 256
	unit    = 4096
	angles  = 1024 // a turn
	ballR   = 640  // 2.5 pixels
	maxShot = 6 * one

	railBounce = 12 // of 16: the speed a rail gives back
	cupR       = 896
	cupSpeed   = 3 * one // faster than this, the ball runs over the cup
	pullR      = 6 * one // near the cup a slow ball is drawn in
	bumperR    = 5 * one
	bumperKick = 150

	slopePull = 10 // 1/256 pixels a tick, a tick
	stopSpeed = 8
)

// quarter holds sin for the first quarter turn, in 1/4096.
var quarter [angles/4 + 1]int16

func init() {
	for i := range quarter {
		quarter[i] = int16(math.Round(math.Sin(float64(i)*2*math.Pi/angles) * unit))
	}
}

func sin(a int) int32 {
	a &= angles - 1
	switch {
	case a <= angles/4:
		return int32(quarter[a])
	case a <= angles/2:
		return int32(quarter[angles/2-a])
	case a <= angles*3/4:
		return -int32(quarter[a-angles/2])
	}
	return -int32(quarter[angles-a])
}

func cos(a int) int32 { return sin(a + angles/4) }

// isqrt is the integer square root.
func isqrt(n int32) int32 {
	if n <= 0 {
		return 0
	}
	x := int32(1) << ((bitsLen(uint32(n)) + 1) / 2)
	for {
		y := (x + n/x) / 2
		if y >= x {
			return x
		}
		x = y
	}
}

func bitsLen(n uint32) int {
	l := 0
	for n != 0 {
		n >>= 1
		l++
	}
	return l
}

// angleTo returns the angle closest to the direction dx, dy.
func angleTo(dx, dy int32) int {
	l := isqrt(dx*(dx/one) + dy*(dy/one))
	if l == 0 {
		return 0
	}
	dx, dy = dx*64/l, dy*64/l // out of 1024
	best, bestDot := 0, int32(math.MinInt32)
	for a := range angles {
		if d := dx*cos(a) + dy*sin(a); d > bestDot {
			best, bestDot = a, d
		}
	}
	return best
}

// The eight points round the ball that are looked at for a rail.
var around = [8][2]int32{{4096, 0}, {2896, 2896}, {0, 4096}, {-2896, 2896}, {-4096, 0}, {-2896, -2896}, {0, -4096}, {2896, -2896}}

type ball struct {
	x, y, vx, vy int32
}

func (b *ball) speed() int32 { return isqrt(b.vx*b.vx + b.vy*b.vy) }

// course is the hole being played: its map, and where the gate is.
type course struct {
	h       *hole
	tee     [2]int32
	cup     [2]int32
	bumpers [8][2]int32
	nb      int

	gatePhase int
	gx, gy    int // the gate's top left now
}

func (c *course) load(h *hole) {
	*c = course{h: h}
	for ty := range rows {
		for tx := range cols {
			center := [2]int32{int32(tx*tileSize+tileSize/2) * one, int32(ty*tileSize+tileSize/2) * one}
			switch h.rows[ty][tx] {
			case 'T':
				c.tee = center
			case 'O':
				c.cup = center
			case 'o':
				if c.nb < len(c.bumpers) {
					c.bumpers[c.nb] = center
					c.nb++
				}
			}
		}
	}
	c.gx, c.gy = h.gate.x, h.gate.y
}

func (c *course) at(px, py int) byte {
	if px < 0 || py < 0 || px >= cols*tileSize || py >= rows*tileSize {
		return ' '
	}
	return c.h.rows[py/tileSize][px/tileSize]
}

// rail reports whether a pixel is outside the green: a rail, the half of a
// tile a corner rail takes, or beyond.
func (c *course) rail(px, py int) bool {
	lx, ly := px&(tileSize-1), py&(tileSize-1)
	switch c.at(px, py) {
	case ' ', '#':
		return true
	case '7':
		return lx+ly < tileSize-1
	case '9':
		return ly < lx
	case '1':
		return lx < ly
	case '3':
		return lx+ly > tileSize-1
	}
	return false
}

func (c *course) hasGate() bool { return c.h.gate.period > 0 }

// solid reports whether the ball cannot be at a pixel: a rail or the gate.
func (c *course) solid(px, py int) bool {
	if c.rail(px, py) {
		return true
	}
	g := &c.h.gate
	return g.period > 0 && px >= c.gx && px < c.gx+g.w && py >= c.gy && py < c.gy+g.h
}

// touching reports whether the ball at x, y touches something solid, and
// which way it is pushed back, unnormalized.
func (c *course) touching(x, y int32) (hit bool, nx, ny int32) {
	for _, d := range around {
		if c.solid(int((x+d[0]*ballR/unit)>>8), int((y+d[1]*ballR/unit)>>8)) {
			hit = true
			nx -= d[0]
			ny -= d[1]
		}
	}
	return
}

// gateAt is where the gate is at a phase: there and back, at an even speed.
func (c *course) gateAt(phase int) (int, int) {
	g := &c.h.gate
	t := phase % g.period
	if t > g.period/2 {
		t = g.period - t
	}
	return g.x + g.dx*2*t/g.period, g.y + g.dy*2*t/g.period
}

// moveGate moves the gate on a tick, unless the ball is in its way.
func (c *course) moveGate(b *ball) {
	if !c.hasGate() {
		return
	}
	x, y := c.gateAt(c.gatePhase + 1)
	g := &c.h.gate
	bx, by := int(b.x>>8), int(b.y>>8)
	const m = 4 // the ball's radius, and a little
	if bx > x-m && bx < x+g.w+m && by > y-m && by < y+g.h+m {
		return
	}
	c.gatePhase++
	c.gx, c.gy = x, y
}

// bounce turns v away from a surface whose normal is n, unnormalized,
// keeping restitution/16 of the speed into it. It reports whether v was
// heading into the surface.
func bounce(vx, vy *int32, nx, ny, restitution int32) bool {
	l := isqrt(nx*nx + ny*ny)
	if l == 0 {
		return false
	}
	nx, ny = nx*unit/l, ny*unit/l
	dot := (*vx*nx + *vy*ny) / unit
	if dot >= 0 {
		return false
	}
	*vx -= dot * nx / unit * (16 + restitution) / 16
	*vy -= dot * ny / unit * (16 + restitution) / 16
	return true
}

// What happened to the ball on a tick.
type event uint8

const (
	rolling event = iota
	stopped
	sunk
	splashed
)

// roller rolls the ball: it keeps where the ball was a while ago, to stop
// it when it is stuck against a rail on a slope.
type roller struct {
	ticks  int
	mark   [2]int32
	splash [2]int32 // where the ball went into the water
}

// roll moves the ball by a tick.
func (c *course) roll(b *ball, r *roller) event {
	r.ticks++
	n := b.speed()/(one/2) + 1 // no more than half a pixel at a time
	for range n {
		x, y := b.x+b.vx/n, b.y+b.vy/n
		if hit, nx, ny := c.touching(x, y); hit {
			if !bounce(&b.vx, &b.vy, nx, ny, railBounce) {
				// Wedged, or the normal is no help: back the way it came.
				b.vx, b.vy = -b.vx*railBounce/16, -b.vy*railBounce/16
			}
			continue
		}
		b.x, b.y = x, y
		c.bump(b)
		if c.at(int(b.x>>8), int(b.y>>8)) == 'w' {
			r.splash = [2]int32{b.x, b.y}
			return splashed
		}
		if dx, dy := b.x-c.cup[0], b.y-c.cup[1]; near(dx, dy, cupR) && dx*dx+dy*dy < cupR*cupR && b.speed() < cupSpeed {
			b.x, b.y, b.vx, b.vy = c.cup[0], c.cup[1], 0, 0
			return sunk
		}
	}

	// The ground slows the ball, and a slope rolls it on.
	var drag, rate, ax, ay int32 = 6, 8, 0, 0
	switch c.at(int(b.x>>8), int(b.y>>8)) {
	case 's':
		drag, rate = 40, 60
	case '<':
		ax = -slopePull
	case '>':
		ax = slopePull
	case '^':
		ay = -slopePull
	case 'v':
		ay = slopePull
	}
	s := b.speed()
	if d := drag + s*rate/1024; d >= s {
		b.vx, b.vy = 0, 0
	} else {
		b.vx = b.vx * (s - d) / s
		b.vy = b.vy * (s - d) / s
	}
	b.vx += ax
	b.vy += ay
	if dx, dy := c.cup[0]-b.x, c.cup[1]-b.y; near(dx, dy, pullR) && s < one*3/2 {
		// The lip of the cup draws a slow ball in.
		if l := isqrt(dx*dx + dy*dy); l > 0 && l < pullR {
			b.vx += dx * 12 / l
			b.vy += dy * 12 / l
		}
	}

	if ax == 0 && ay == 0 && b.speed() < stopSpeed {
		b.vx, b.vy = 0, 0
		return stopped
	}
	if r.ticks%32 == 0 {
		// Stuck against a rail on a slope: stop it there.
		dx, dy := b.x-r.mark[0], b.y-r.mark[1]
		if near(dx, dy, one/2) && dx*dx+dy*dy < (one/2)*(one/2) || r.ticks > 60*30 {
			b.vx, b.vy = 0, 0
			return stopped
		}
		r.mark = [2]int32{b.x, b.y}
	}
	return rolling
}

// bump kicks the ball off any bumper it touches.
func (c *course) bump(b *ball) {
	const reach = bumperR + ballR
	for i := range c.nb {
		p := &c.bumpers[i]
		dx, dy := b.x-p[0], b.y-p[1]
		if !near(dx, dy, reach) {
			continue
		}
		d := isqrt(dx*dx + dy*dy)
		if d >= reach {
			continue
		}
		if d == 0 {
			dx, d = 1, 1
		}
		nx, ny := dx*unit/d, dy*unit/d
		if bounce(&b.vx, &b.vy, nx, ny, 16) {
			b.vx += nx * bumperKick / unit
			b.vy += ny * bumperKick / unit
		}
		b.x, b.y = p[0]+nx*reach/unit, p[1]+ny*reach/unit
	}
}

// near reports whether dx and dy are both within r, which keeps their
// squares from overflowing.
func near(dx, dy, r int32) bool { return dx > -r && dx < r && dy > -r && dy < r }

// hit sends the ball off at an angle with power out of 100.
func hit(b *ball, angle, power int) {
	s := int32(maxShot * power / 100)
	b.vx, b.vy = s*cos(angle)/unit, s*sin(angle)/unit
}
