package burinet

import (
	"math"
	"testing"

	ebiten "github.com/sat0ken/ikaten"
	"github.com/sat0ken/ikaten/hardware"
)

// newPlay returns a game in play, past the ready panel, with the bay empty
// and no schools due for a while.
func newPlay() *Game {
	g := NewGame()
	g.start()
	g.modeTicks = readyTicks + 1
	g.lastSent = 1 << 20
	return g
}

// The nets make a funnel: the leader's top is in the playground between
// the wings, and the wings end at the box's mouth.
func TestNets(t *testing.T) {
	l, r := &fixedNets[0], &fixedNets[1]
	if l.x0 != mouthX0 || r.x0 != mouthX1 || l.y0 != boxY1 || r.y0 != boxY1 {
		t.Fatal("the wings do not start at the mouth")
	}
	// Where each wing is at the leader's top.
	at := func(s *seg, y float32) float32 { return s.x0 + (s.x1-s.x0)*(y-s.y0)/(s.y1-s.y0) }
	if lx, rx := at(l, leaderTop), at(r, leaderTop); leaderX <= lx || leaderX >= rx {
		t.Fatalf("the leader's top %d is not between the wings, %.0f to %.0f", leaderX, lx, rx)
	}
	if fixedNets[2].y1 != shoreY {
		t.Fatal("the leader does not reach the shore")
	}
}

// Nothing passes through a net: fish thrown at the nets from every side at
// full speed end up on the side they started, except through the mouth.
func TestNetsHold(t *testing.T) {
	g := newPlay()
	nets := g.nets()
	for i := range 4000 {
		m := mover{x: float32(g.random(seaW)), y: float32(g.random(fishFloor))}
		var bx box = fullBox()
		bx.closed = i%2 == 0
		var sides [6]seg
		ns := append(append([]seg{}, fixedNets[:]...), bx.sides(&sides)...)
		_ = nets
		skip := false
		for k := range ns {
			if _, _, d2 := ns[k].closest(m.x, m.y); d2 < fishR*fishR {
				skip = true
			}
		}
		if skip {
			continue
		}
		a := g.frandom() * 3.2
		m.vx, m.vy = fleeSpeed*cos32(a), fleeSpeed*sin32(a)
		in := bx.inside(m.x, m.y)
		for range 200 {
			px, py := m.x, m.y
			m.x += m.vx
			m.y += m.vy
			m.keepOff(ns, fishR)
			for k := range ns {
				if ns[k].crosses(px, py, m.x, m.y) {
					t.Fatalf("crossed net %d from %.1f,%.1f to %.1f,%.1f", k, px, py, m.x, m.y)
				}
			}
		}
		if bx.closed && bx.inside(m.x, m.y) != in {
			t.Fatalf("got through the shut box: in %v, now at %.1f,%.1f", in, m.x, m.y)
		}
	}
}

func cos32(a float32) float32 { return sin32(a + 1.5707964) }

func sin32(a float32) float32 {
	// Good enough for directions: a parabola for each half turn.
	for a > 3.1415927 {
		a -= 6.2831855
	}
	for a < -3.1415927 {
		a += 6.2831855
	}
	return 1.2732395*a - 0.40528473*a*abs32(a)
}

func abs32(x float32) float32 {
	if x < 0 {
		return -x
	}
	return x
}

// A school coming along the shore meets the leader, turns up it, and finds
// its way into the box without the boat's help.
func TestLeader(t *testing.T) {
	g := newPlay()
	g.boat.x, g.boat.y = 20, 20
	g.spawnSchool()
	for i := range g.fish {
		if g.fish[i].alive {
			g.fish[i].y = 170
		}
	}
	for range 30 * tps {
		g.fishTick(0, 0, false)
	}
	if in, _ := g.fishIn(); in < 4 {
		t.Fatalf("%d fish in the box", in)
	}
}

// Fish run from the boat.
func TestFlee(t *testing.T) {
	g := newPlay()
	g.fish[0] = fish{mover: mover{x: 40, y: 60, vx: cruise}, alive: true}
	g.boat.x, g.boat.y = 30, 60
	for range 20 {
		g.fishTick(0, 0, false)
	}
	if f := &g.fish[0]; f.x < 50 || f.scared == 0 {
		t.Fatalf("the fish is at %.0f, scared %d", f.x, f.scared)
	}
}

// pen puts fish in the box and the boat beside it.
func pen(g *Game, kinds ...kind) {
	for i, k := range kinds {
		g.fish[i] = fish{mover: mover{x: boxX0 + 10 + float32(i%6)*10, y: boxY0 + 10 + float32(i/6)*10}, kind: k, alive: true, inBox: true, state: penned}
	}
	g.boat.x, g.boat.y = (boxX0+boxX1)/2, boxY0-8
}

func haulOut(g *Game) {
	g.fishTick(0, 0, true)
	for g.hauling > 0 {
		g.fishTick(0, 0, false)
	}
}

func TestHaul(t *testing.T) {
	g := newPlay()
	pen(g, buri, buri, gando, fukuragi, fukuragi, gando, buri)
	if !g.nearBox() {
		t.Fatal("the boat is not beside the box")
	}
	haulOut(g)
	if g.kg != 8*3+4*2+2 || g.hauls != 1 || g.caught != [kindCount]int{2, 2, 3} {
		t.Fatalf("caught %v, %d kg in %d hauls", g.caught, g.kg, g.hauls)
	}
	if in, _ := g.fishIn(); in != 0 || g.box != fullBox() {
		t.Fatalf("%d fish left in the box, box %+v", in, g.box)
	}

	// A jellyfish in the net halves the catch.
	g = newPlay()
	pen(g, buri, buri, buri, buri)
	g.jellies[0] = jelly{mover: mover{x: boxX1 - 10, y: boxY1 - 10}, alive: true}
	haulOut(g)
	if g.kg != 16 || g.jellies[0].alive {
		t.Fatalf("%d kg with a jellyfish", g.kg)
	}

	// No hauling from far off, nor from inside the box.
	for _, at := range [][2]float32{{30, 170}, {(boxX0 + boxX1) / 2, (boxY0 + boxY1) / 2}} {
		g = newPlay()
		pen(g, buri)
		g.boat.x, g.boat.y = at[0], at[1]
		g.fishTick(0, 0, true)
		if g.hauling != 0 {
			t.Fatalf("hauled from %v", at)
		}
	}
}

// While the net is hauled, the fish in it cannot get out.
func TestHaulHolds(t *testing.T) {
	g := newPlay()
	pen(g, buri, buri, buri, gando, gando, gando, fukuragi, fukuragi, fukuragi, fukuragi, buri, buri)
	g.fishTick(0, 0, true)
	for g.hauling > 0 && g.hauling < haulTicks-1 {
		g.fishTick(0, 0, false)
		for i := range 12 {
			if f := &g.fish[i]; !f.alive || !g.box.inside(f.x, f.y) {
				t.Fatalf("fish %d got out at %.1f,%.1f, box %+v", i, f.x, f.y, g.box)
			}
		}
	}
}

// Penned fish find their way out in the end, if the box is not hauled.
func TestLeave(t *testing.T) {
	g := newPlay()
	pen(g, buri, buri, buri, buri, buri, buri)
	g.boat.x, g.boat.y = 20, 20
	for range 60 * tps {
		g.fishTick(0, 0, false)
	}
	if in, _ := g.fishIn(); in > 3 {
		t.Fatalf("%d of 6 fish still in the box after a minute", in)
	}
}

// The boat cannot cross a net.
func TestBoat(t *testing.T) {
	g := newPlay()
	g.boat.x, g.boat.y = leaderX-20, 170
	for range 4 * tps {
		g.fishTick(1, 0, false)
	}
	if g.boat.x > leaderX {
		t.Fatalf("the boat crossed the leader to %.0f", g.boat.x)
	}
	if g.boat.facing != 0 {
		t.Fatalf("facing %d", g.boat.facing)
	}
}

// The demo fishes a morning and lands a fair catch, the same each time.
func TestDemo(t *testing.T) {
	run := func() int {
		g := NewGame()
		for range roundTicks + 3*tps {
			g.Update()
		}
		if g.mode != modeTitle || g.left() > 0 {
			t.Fatalf("mode %d, %d ticks left", g.mode, g.left())
		}
		return g.kg
	}
	kg := run()
	if kg < 80 {
		t.Fatalf("the demo caught %d kg", kg)
	}
	if again := run(); again != kg {
		t.Fatalf("the demo caught %d kg, then %d", kg, again)
	}
}

// A morning ends at dawn with the catch on the card, and the best kept.
func TestRound(t *testing.T) {
	g := NewGame()
	for range 30 * tps {
		g.Update() // the demo's catch must not count
	}
	g.start()
	if g.kg != 0 || g.hauls != 0 {
		t.Fatalf("started with %d kg", g.kg)
	}
	for g.mode == modePlay {
		if g.modeTicks > readyTicks {
			dx, dy, haul := g.autopilot()
			g.fishTick(dx, dy, haul)
			g.modeTicks++
			g.ticks++
			if g.left() == 0 && g.hauling == 0 {
				g.Update()
			}
			continue
		}
		g.Update()
	}
	if g.mode != modeOver || g.kg == 0 || g.best != g.kg || !g.newBest {
		t.Fatalf("mode %d, %d kg, best %d, new %v", g.mode, g.kg, g.best, g.newBest)
	}
	best := g.best
	g.start()
	g.modeTicks = readyTicks + roundTicks
	g.Update()
	if g.mode != modeOver || g.best != best || g.newBest {
		t.Fatalf("an empty morning: mode %d, best %d, new %v", g.mode, g.best, g.newBest)
	}
}

// keyNet presses A on the title through RunGame, in the engine's input
// path, then steers right once the morning starts.
type keyNet struct {
	*Game
	n  int
	x0 float32
}

func (k *keyNet) Update() error {
	k.n++
	ebiten.SetKeyState(ebiten.KeyZ, k.n == 30)
	ebiten.SetKeyState(ebiten.KeyArrowRight, k.n > 140 && k.n <= 200)
	if err := k.Game.Update(); err != nil {
		return err
	}
	if k.n == 140 {
		k.x0 = k.boat.x
	}
	if k.n > 200 {
		return ebiten.Termination
	}
	return nil
}

func TestKeys(t *testing.T) {
	ebiten.SetTPS(1000)
	defer ebiten.SetTPS(60)
	ebiten.SetHardware(&hardware.Headless{Width: 240, Height: 240})
	k := &keyNet{Game: NewGame()}
	if err := ebiten.RunGame(k); err != nil {
		t.Fatal(err)
	}
	ebiten.SetKeyState(ebiten.KeyArrowRight, false)
	if k.mode != modePlay || k.boat.x < k.x0+40 {
		t.Fatalf("mode %d, the boat went from %.0f to %.0f", k.mode, k.x0, k.boat.x)
	}
}

// Drawing a frame allocates nothing, in each mode.
func TestDrawAllocs(t *testing.T) {
	screen := ebiten.NewImage(ScreenWidth, ScreenHeight)
	g := NewGame()
	for range 40 * tps {
		g.Update()
	}
	check := func(what string) {
		t.Helper()
		g.Draw(screen)
		if n := testing.AllocsPerRun(5, func() { g.ticks++; g.Draw(screen) }); n != 0 {
			t.Errorf("%s: %v allocations", what, n)
		}
	}
	check("title")
	g.start()
	check("ready")
	g.modeTicks = readyTicks + 1
	pen(g, buri, gando, fukuragi)
	g.pop(100, 100, 12, "JELLYFISH! ")
	check("play")
	g.fishTick(0, 0, true)
	check("hauling")
	g.setMode(modeOver)
	g.modeTicks = overTicks + 1
	check("over")
}

// Painting only what changed leaves the screen as painting it all would.
func TestDrawChanges(t *testing.T) {
	screen := ebiten.NewImage(ScreenWidth, ScreenHeight)
	fresh := ebiten.NewImage(ScreenWidth, ScreenHeight)
	a := make([]byte, 4*ScreenWidth*ScreenHeight)
	b := make([]byte, 4*ScreenWidth*ScreenHeight)
	g := NewGame()
	for tick := range 90 * tps {
		if tick == 20*tps {
			g.start()
		}
		if g.mode == modePlay && g.modeTicks > readyTicks {
			dx, dy, haul := g.autopilot()
			g.fishTick(dx, dy, haul)
			g.ticks++
			g.modeTicks++
		} else {
			g.Update()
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
				t.Fatalf("tick %d (mode %d): pixel %d, %d differs", tick, g.mode, p%ScreenWidth, p/ScreenWidth)
			}
		}
	}
}

// seaAt leaves a net out of pixels that are not near it: none of those is on
// its rope or floats.
func TestNearSeg(t *testing.T) {
	for i := range fixedNets {
		s := &fixedNets[i]
		near := 0
		for py := range seaH {
			for px := range seaW {
				if nearSeg(s, px, py) {
					near++
					continue
				}
				x, y := float32(px)+0.5, float32(py)+0.5
				if on, _, _ := floatOn(s, x, y); on {
					t.Fatalf("net %d: %d,%d is on a float, but not near", i, px, py)
				}
				if _, _, d2 := s.closest(x, y); d2 < 0.5 {
					t.Fatalf("net %d: %d,%d is on the rope, but not near", i, px, py)
				}
			}
		}
		if near > seaW*seaH/10 {
			t.Errorf("net %d: %d pixels are near, too many to save much", i, near)
		}
	}
}

// The bay cuts into few enough tiles to keep, and each tile on the screen
// is the bay as painted there: no two tiles that differ were taken for one.
func TestTiles(t *testing.T) {
	g := NewGame()
	v := g.view
	if n := len(v.img); n > 160 {
		t.Fatalf("%d tiles", n)
	}
	for ty := range rows {
		for tx := range cols {
			img := v.img[v.idx[ty][tx]]
			b := img.Bounds()
			for y := range tileSize {
				for x := range tileSize {
					want := seaAt(tx*tileSize+x, ty*tileSize+y)
					r, gr, bl, _ := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
					if r>>11 != uint32(want.R)>>3 || gr>>10 != uint32(want.G)>>2 || bl>>11 != uint32(want.B)>>3 {
						t.Fatalf("tile %d, %d: pixel %d, %d", tx, ty, x, y)
					}
				}
			}
		}
	}
}

// A turning drawn mirrored looks as it would drawn at that heading.
func TestTurned(t *testing.T) {
	s := fishShape(16, 6.4)
	const n, size = 16, 18
	tr := turned(s, n, size)
	for k := range n {
		img, flip := tr.at(k)
		a := float64(k) * 2 * math.Pi / n
		for y := range size {
			for x := range size {
				sx := x
				if flip {
					sx = size - 1 - x
				}
				got := img.At(img.Bounds().Min.X+sx, y)
				ca, sa := math.Cos(a), math.Sin(a)
				px, py := float64(x)+0.5-size/2, float64(y)+0.5-size/2
				c, ok := s(px*ca+py*sa, -px*sa+py*ca)
				gr, gg, gb, ga := got.RGBA()
				if ok != (ga != 0) {
					t.Fatalf("heading %d: pixel %d,%d drawn %v, want %v", k, x, y, ga != 0, ok)
				}
				if ok && (gr>>11 != uint32(c.R)>>3 || gg>>10 != uint32(c.G)>>2 || gb>>11 != uint32(c.B)>>3) {
					t.Fatalf("heading %d: pixel %d,%d is %v, want %v", k, x, y, got, c)
				}
			}
		}
	}
}
