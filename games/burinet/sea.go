package burinet

// The bay, in sea pixels: the screen below the board. The set net stands
// out from the shore at the bottom, as at Himi: the leader (垣網) runs from
// the beach up into the playground (運動場), a funnel whose two wings lead
// to the mouth of the box net (箱網), where the catch is hauled.
const (
	seaW, seaH = ScreenWidth, ScreenHeight - boardH
	shoreY     = 202 // the beach starts here
	fishFloor  = 194 // fish keep above this

	boxX0, boxY0 = 88, 26
	boxX1, boxY1 = 168, 82
	mouthX0      = 118 // the box's mouth, in its bottom side
	mouthX1      = 138
	wingX0       = 78 // the wings' outer ends
	wingX1       = 178
	wingY        = 128
	leaderX      = 128
	leaderTop    = 116
)

// A seg is a stretch of net, a line of floats on the surface.
type seg struct{ x0, y0, x1, y1 float32 }

// The nets that never move: the wings and the leader.
var fixedNets = [...]seg{
	{mouthX0, boxY1, wingX0, wingY},
	{mouthX1, boxY1, wingX1, wingY},
	{leaderX, leaderTop, leaderX, shoreY},
}

// box is the box net as it stands: full size, or drawn in while hauling.
type box struct {
	x0, y0, x1, y1 float32
	closed         bool // the mouth is shut
}

func fullBox() box { return box{x0: boxX0, y0: boxY0, x1: boxX1, y1: boxY1} }

// shrunk is the box drawn in to a part s of its size, about its middle,
// the mouth shut.
func shrunk(s float32) box {
	cx, cy := float32(boxX0+boxX1)/2, float32(boxY0+boxY1)/2
	hw, hh := float32(boxX1-boxX0)/2*s, float32(boxY1-boxY0)/2*s
	return box{x0: cx - hw, y0: cy - hh, x1: cx + hw, y1: cy + hh, closed: true}
}

func (b *box) inside(x, y float32) bool {
	return x > b.x0 && x < b.x1 && y > b.y0 && y < b.y1
}

// sides returns the box's sides as nets: the mouth is left open unless it
// is shut, and it is shut whenever the box is drawn in.
func (b *box) sides(dst *[6]seg) []seg {
	dst[0] = seg{b.x0, b.y0, b.x1, b.y0}
	dst[1] = seg{b.x0, b.y0, b.x0, b.y1}
	dst[2] = seg{b.x1, b.y0, b.x1, b.y1}
	if b.closed {
		dst[3] = seg{b.x0, b.y1, b.x1, b.y1}
		return dst[:4]
	}
	dst[3] = seg{b.x0, b.y1, mouthX0, b.y1}
	dst[4] = seg{mouthX1, b.y1, b.x1, b.y1}
	return dst[:5]
}

// closest returns the point of s closest to x, y, and the square of the
// distance to it.
func (s *seg) closest(x, y float32) (cx, cy, d2 float32) {
	dx, dy := s.x1-s.x0, s.y1-s.y0
	t := ((x-s.x0)*dx + (y-s.y0)*dy) / (dx*dx + dy*dy)
	t = max(0, min(1, t))
	cx, cy = s.x0+t*dx, s.y0+t*dy
	return cx, cy, (x-cx)*(x-cx) + (y-cy)*(y-cy)
}

// crosses reports whether the line from a to b crosses s.
func (s *seg) crosses(ax, ay, bx, by float32) bool {
	side := func(px, py, qx, qy, rx, ry float32) float32 { return (qx-px)*(ry-py) - (qy-py)*(rx-px) }
	d1 := side(s.x0, s.y0, s.x1, s.y1, ax, ay)
	d2 := side(s.x0, s.y0, s.x1, s.y1, bx, by)
	d3 := side(ax, ay, bx, by, s.x0, s.y0)
	d4 := side(ax, ay, bx, by, s.x1, s.y1)
	return (d1 > 0) != (d2 > 0) && (d3 > 0) != (d4 > 0)
}

func sqrt(x float32) float32 {
	if x <= 0 {
		return 0
	}
	// Newton's method from a guess by halving the exponent: no math
	// package, and float32 throughout.
	g := x
	if g > 1 {
		g = x / 2
	}
	for range 8 {
		g = (g + x/g) / 2
	}
	return g
}

// mover is anything that swims or floats and cannot pass a net: a fish,
// the boat, a dolphin, a jellyfish.
type mover struct {
	x, y, vx, vy float32
}

// keepOff pushes m out of the nets to r from them, and takes away its speed
// into them.
func (m *mover) keepOff(nets []seg, r float32) {
	for i := range nets {
		cx, cy, d2 := nets[i].closest(m.x, m.y)
		if d2 >= r*r {
			continue
		}
		d := sqrt(d2)
		var nx, ny float32
		if d < 0.01 {
			nx, ny = -m.vx, -m.vy // right on the line: back the way it came
			if l := sqrt(nx*nx + ny*ny); l > 0 {
				nx, ny = nx/l, ny/l
			} else {
				nx, ny = 0, -1
			}
		} else {
			nx, ny = (m.x-cx)/d, (m.y-cy)/d
		}
		m.x, m.y = cx+nx*r, cy+ny*r
		if v := m.vx*nx + m.vy*ny; v < 0 {
			m.vx -= v * nx
			m.vy -= v * ny
		}
	}
}

// netsNear gathers the nets as they stand now.
func (g *Game) nets() []seg {
	n := copy(g.netBuf[:], fixedNets[:])
	var sides [6]seg
	n += copy(g.netBuf[n:], g.box.sides(&sides))
	return g.netBuf[:n]
}
