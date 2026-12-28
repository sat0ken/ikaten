package burinet

// Buri go by other names as they grow: in Toyama, fukuragi, then gando,
// then buri. Schools come in along the shore in all three sizes.
type kind uint8

const (
	fukuragi kind = iota
	gando
	buri
	kindCount
)

var kinds = [kindCount]struct {
	name  string
	kg    int
	speed float32 // how fast it swims, against the others
}{
	{"FUKURAGI", 1, 0.9},
	{"GANDO", 4, 1},
	{"BURI", 8, 1.12},
}

const (
	maxFish    = 40
	maxSchools = 2

	cruise    = 0.62 // pixels a tick
	slowest   = 0.3
	fastest   = 0.85
	fleeSpeed = 1.45

	fishR      = 2.5 // how near a fish comes to a net
	nearFlock  = 28  // fish this near in a school swim together
	tooNear    = 7
	scareBoat  = 40
	scareDolph = 60
	netWary    = 10
)

type fish struct {
	mover
	kind   kind
	school int8
	alive  bool
	inBox  bool
	state  state
	dir    uint8 // which of the 16 pictures, from its heading
	scared int   // ticks it swims fast
	wait   int   // ticks before it may turn at the leader again
	climb  int   // ticks it has been climbing
	wx, wy float32
}

// What a fish is doing.
type state uint8

const (
	passing  state = iota // along the shore, with its school
	climbing              // up the leader and the playground, to the box
	penned                // milling in the box
	leaving               // making for the mouth, and out
)

const (
	turnNear  = 12   // how near the leader a fish turns up it
	leaveRate = 2400 // one fish in this many leaves the box each tick
)

// A school swims along the shore, from one side of the bay to the other,
// rising a little as it goes: the leader turns it up into the playground.
type school struct {
	alive bool
	dir   float32 // +1 to the right, -1 to the left
}

// random returns a number from 0 to n-1 (xorshift, which allocates nothing).
func (g *Game) random(n int) int {
	g.rng ^= g.rng << 13
	g.rng ^= g.rng >> 17
	g.rng ^= g.rng << 5
	return int(g.rng % uint32(n))
}

// frandom returns a number from -1 to 1.
func (g *Game) frandom() float32 { return float32(g.random(2001)-1000) / 1000 }

// spawnSchool sends a new school in from one side, if there is room.
func (g *Game) spawnSchool() {
	si := -1
	for i := range g.schools {
		if !g.schools[i].alive {
			si = i
			break
		}
	}
	if si < 0 {
		return
	}
	dir := float32(1)
	if g.random(2) == 0 {
		dir = -1
	}
	s := &g.schools[si]
	*s = school{alive: true, dir: dir}
	// Most come close in along the shore and meet the leader; some pass
	// further out, and must be driven down to it.
	lane := float32(140 + g.random(46))
	if g.random(3) == 0 {
		lane = float32(40 + g.random(60))
	}
	x0 := float32(-14)
	if dir < 0 {
		x0 = seaW + 14
	}
	// Bigger schools as the morning goes on, and more buri among them.
	n := min(8+g.schools0*2, 16) + g.random(4)
	t := float32(g.elapsed()) / roundTicks
	g.schools0++
	for i := range g.fish {
		if n == 0 {
			break
		}
		f := &g.fish[i]
		if f.alive {
			continue
		}
		k := fukuragi
		switch r := float32(g.random(1000)) / 1000; {
		case r < 0.15+0.35*t:
			k = buri
		case r < 0.55+0.2*t:
			k = gando
		}
		*f = fish{
			mover:  mover{x: x0 - dir*float32(g.random(36)), y: lane + 14*g.frandom(), vx: dir * cruise},
			kind:   k,
			school: int8(si),
			alive:  true,
		}
		n--
	}
}

// fishIn counts the live fish in the box and out of it.
func (g *Game) fishIn() (in, out int) {
	for i := range g.fish {
		f := &g.fish[i]
		switch {
		case !f.alive:
		case f.inBox:
			in++
		default:
			out++
		}
	}
	return
}

// headings are the 16 directions the fish are drawn in.
var headings [16][2]float32

func heading(vx, vy float32) uint8 {
	best, bestDot := 0, float32(-10)
	for i := range headings {
		if d := vx*headings[i][0] + vy*headings[i][1]; d > bestDot {
			best, bestDot = i, d
		}
	}
	return uint8(best)
}

// swim moves the fish by a tick: each keeps near its school and swims with
// it, toward where the school is going or, in the box, round the box; it
// flees the boat and the dolphin and keeps off the nets.
func (g *Game) swim(nets []seg) {
	for i := range g.fish {
		f := &g.fish[i]
		if !f.alive {
			continue
		}
		var ax, ay, cx, cy, avx, avy float32
		n := 0
		for j := range g.fish {
			o := &g.fish[j]
			if j == i || !o.alive {
				continue
			}
			dx, dy := o.x-f.x, o.y-f.y
			if dx > nearFlock || dx < -nearFlock || dy > nearFlock || dy < -nearFlock {
				continue
			}
			d2 := dx*dx + dy*dy
			if d2 < tooNear*tooNear && d2 > 0.01 {
				d := sqrt(d2)
				s := (tooNear - d) / d * 0.05
				ax -= dx * s
				ay -= dy * s
			}
			if o.school == f.school && o.state == f.state && d2 < nearFlock*nearFlock {
				cx += o.x
				cy += o.y
				avx += o.vx
				avy += o.vy
				n++
			}
		}
		if n > 0 {
			fn := float32(n)
			ax += (cx/fn - f.x) * 0.003
			ay += (cy/fn - f.y) * 0.003
			ax += (avx/fn - f.vx) * 0.04
			ay += (avy/fn - f.vy) * 0.04
		}

		// Where it is going.
		gx, gy := g.goal(f)
		if dx, dy := gx-f.x, gy-f.y; dx != 0 || dy != 0 {
			d := sqrt(dx*dx + dy*dy)
			// Making for the mouth takes more turning than milling about.
			steer := float32(0.05)
			if f.state == penned || f.state == passing {
				steer = 0.02
			}
			ax += (dx/d*cruise - f.vx) * steer
			ay += (dy/d*cruise - f.vy) * steer
		}

		// What it runs from.
		if g.flee(f, g.boat.x, g.boat.y, scareBoat, 0.13, &ax, &ay) {
			f.scared = 30
		}
		if g.dolphin.alive && g.flee(f, g.dolphin.x, g.dolphin.y, scareDolph, 0.2, &ax, &ay) {
			f.scared = 50
		}
		for k := range nets {
			px, py, d2 := nets[k].closest(f.x, f.y)
			if d2 < netWary*netWary && d2 > 0.01 {
				d := sqrt(d2)
				s := 0.05 * (netWary - d) / netWary / d
				ax += (f.x - px) * s
				ay += (f.y - py) * s
			}
		}
		if f.y > fishFloor-10 {
			ay -= 0.04
		}
		ax += g.frandom() * 0.012
		ay += g.frandom() * 0.012

		f.vx += ax
		f.vy += ay
		top := float32(fastest)
		if f.scared > 0 {
			f.scared--
			top = fleeSpeed
		}
		if f.state == penned && f.scared == 0 {
			top = cruise
		}
		top *= kinds[f.kind].speed
		if s := sqrt(f.vx*f.vx + f.vy*f.vy); s > top {
			f.vx, f.vy = f.vx/s*top, f.vy/s*top
		} else if s < slowest && s > 0 {
			f.vx, f.vy = f.vx/s*slowest, f.vy/s*slowest
		}
		f.x += f.vx
		f.y += f.vy
		f.keepOff(nets, fishR)
		f.y = min(f.y, fishFloor)
		if g.hauling > 0 && f.inBox {
			// The net drawn in keeps those in it.
			f.x = max(g.box.x0+fishR, min(g.box.x1-fishR, f.x))
			f.y = max(g.box.y0+fishR, min(g.box.y1-fishR, f.y))
		}
		f.inBox = g.box.inside(f.x, f.y)
		f.dir = heading(f.vx, f.vy)
		if f.x < -40 || f.x > seaW+40 || f.y < -30 {
			f.alive = false // gone out to sea
		}
	}
	for i := range g.schools {
		g.schools[i].alive = false
	}
	for i := range g.fish {
		if g.fish[i].alive {
			g.schools[g.fish[i].school].alive = true
		}
	}
}

// goal returns where a fish is making for, and moves it from one state to
// the next.
func (g *Game) goal(f *fish) (float32, float32) {
	if f.wait > 0 {
		f.wait--
	}
	if f.state != climbing {
		f.climb = 0
	}
	mouthX, mouthY := float32(mouthX0+mouthX1)/2, float32(boxY1)
	switch {
	case f.inBox && f.state != leaving:
		f.state = penned
	case !f.inBox && f.state == penned:
		f.state = climbing // pushed out of the mouth, or the box hauled
	}
	switch f.state {
	case passing:
		if f.wait == 0 && (f.y > leaderTop-4 && f.x > leaderX-turnNear && f.x < leaderX+turnNear || inFunnel(f.x, f.y)) {
			f.state = climbing
		}
	case climbing:
		f.climb++
		if f.climb > 25*tps {
			f.state, f.wait = passing, 10*tps // gave up
			break
		}
		switch {
		case inFunnel(f.x, f.y) && f.y > mouthY+3:
			return mouthX, mouthY - 6 // up the playground
		case inFunnel(f.x, f.y) || f.y <= mouthY+3 && f.x > mouthX0 && f.x < mouthX1:
			return mouthX, mouthY - 20 // in at the mouth
		case f.y < wingY+4:
			// Outside a wing: down round its end.
			if f.x < leaderX {
				return wingX0 - 8, wingY + 14
			}
			return wingX1 + 8, wingY + 14
		}
		return leaderX + 6*sign(f.x-leaderX), leaderTop - 12 // up the leader
	case penned:
		if g.hauling == 0 && g.random(leaveRate) == 0 {
			f.state = leaving
			break
		}
		if f.wx == 0 || g.random(90) == 0 || g.hauling > 0 {
			f.wx = g.box.x0 + (g.box.x1-g.box.x0)*(0.2+0.6*float32(g.random(1000))/1000)
			f.wy = g.box.y0 + (g.box.y1-g.box.y0)*(0.2+0.6*float32(g.random(1000))/1000)
		}
		return f.wx, f.wy
	case leaving:
		if f.inBox {
			return mouthX, mouthY + 10
		}
		if f.y < wingY+16 || f.x > leaderX-30 && f.x < leaderX+30 {
			// Down the playground, and away round the leader's top.
			return mouthX + 70*sign(f.x-mouthX), wingY + 30
		}
		f.state, f.wait = passing, 12*tps
	}
	dir := g.schools[f.school].dir
	if f.wait > 0 {
		dir = sign(f.x - leaderX) // away from the net it got out of
	}
	return seaW/2 + dir*(seaW/2+90), f.y - 0.2*(f.y-120)
}

// inFunnel reports whether a point is in the playground, between the wings.
func inFunnel(x, y float32) bool {
	if y <= boxY1 || y >= wingY {
		return false
	}
	t := (y - boxY1) / (wingY - boxY1)
	return x > mouthX0+(wingX0-mouthX0)*t && x < mouthX1+(wingX1-mouthX1)*t
}

func sign(x float32) float32 {
	if x < 0 {
		return -1
	}
	return 1
}

// flee turns a fish away from something within r, harder the nearer it is.
func (g *Game) flee(f *fish, x, y, r, strength float32, ax, ay *float32) bool {
	dx, dy := f.x-x, f.y-y
	if dx > r || dx < -r || dy > r || dy < -r {
		return false
	}
	d2 := dx*dx + dy*dy
	if d2 >= r*r || d2 < 0.01 {
		return false
	}
	d := sqrt(d2)
	s := strength * (r - d) / r / d
	*ax += dx * s
	*ay += dy * s
	return true
}
