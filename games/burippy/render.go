package burippy

import (
	"image/color"

	ebiten "github.com/sat0ken/ikaten"
	"github.com/sat0ken/ikaten/games/pixtext"
)

var (
	textWhite  = color.RGBA{250, 250, 250, 255}
	textYellow = color.RGBA{255, 220, 60, 255}
	textRed    = color.RGBA{255, 90, 70, 255}
	textGray   = color.RGBA{170, 180, 200, 255}
	textShadow = color.RGBA{20, 24, 40, 255}
	boxColor   = color.RGBA{20, 24, 40, 255}
	boxEdge    = color.RGBA{110, 130, 190, 255}
	boxLight   = color.RGBA{170, 186, 230, 255}
	splash     = color.RGBA{255, 255, 255, 255}
)

var line pixtext.Line

func (g *Game) Draw(screen *ebiten.Image) {
	mark(0)
	g.drawBackground(screen)
	mark(1)
	g.drawNets(screen) // behind the title too, where the buri plays on its own
	mark(2)
	g.drawBuri(screen)
	mark(3)
	g.drawHUD(screen)
	mark(4)
	g.drawOverlay(screen)
	mark(5)
}

// tri is a triangle wave of period p, from 0 to 64, in integers.
func tri(x, p int) int {
	x %= p
	if x < 0 {
		x += p
	}
	if x < p/2 {
		return x * 128 / p
	}
	return (p - x) * 128 / p
}

// backdrop holds the strips copied out of flash, where drawn every frame
// they would take several times as long. It belongs to a Game and is
// dropped with it.
type backdrop struct {
	far, near *ebiten.Image
}

func newBackdrop(art *sprites) *backdrop {
	b := &backdrop{far: ebiten.NewImage(stripWidth, farH), near: ebiten.NewImage(stripWidth, nearH)}
	// Filled first, the copies are opaque, and opaque images are copied
	// without looking at a mask.
	b.far.Fill(color.RGBA{0, 0, 0, 255})
	drawAt(b.far, art.far, 0, 0)
	b.near.Fill(color.RGBA{0, 0, 0, 255})
	drawAt(b.near, art.near, 0, 0)
	return b
}

// scrolled draws a strip side by side across the screen, scrolled by offset.
func scrolled(screen, img *ebiten.Image, offset, y int) {
	for x := -(offset % stripWidth); x < ScreenWidth; x += stripWidth {
		drawAt(screen, img, x, y)
	}
}

// drawBackground draws the sky, the clouds, the Tateyama range, the sea and
// the waves, each scrolling slower the farther away it is.
func (g *Game) drawBackground(screen *ebiten.Image) {
	if g.filled != screen {
		// Filling the whole screen marks it opaque, after which drawing on
		// it need not mark what it covers. The backdrop covers all of it in
		// any case, so it is done once.
		screen.Fill(skyGradient.top)
		g.filled = screen
	}
	cam := int(g.scroll)
	ps := g.art.paints
	for y := 0; y < farY; {
		// A band of the gradient at a time.
		gy := y - skyShift
		next := farY
		if gy >= 0 && gy < skyGradient.height {
			next = min(y+skyGradient.band-gy%skyGradient.band, farY)
		} else if gy < 0 {
			next = skyShift
		}
		ps.fill(screen, skyGradient.at(gy), 0, y, ScreenWidth, next-y)
		y = next
	}
	for i := range 3 {
		x := (i*200+57*i%40-cam/12)%cloudSpan - 40
		if x < -40 {
			x += cloudSpan
		}
		drawAt(screen, g.art.cloud, x, 14+i*29%70)
	}
	scrolled(screen, g.back.far, cam/8, farY)
	ps.fill(screen, seaFar, 0, farY+farH, ScreenWidth, nearY-farY-farH)
	scrolled(screen, g.back.near, cam*3/4, nearY)
}

// cloudSpan is how far apart the clouds come round again.
const cloudSpan = 3 * 200

// drawNets draws each net on the screen, its top part hanging down to the
// opening and its bottom part standing up out of the sea, with the floats
// along the opening, and the shrimp in it.
func (g *Game) drawNets(screen *ebiten.Image) {
	for i := range g.nets {
		n := &g.nets[i]
		x := int(n.x - g.scroll)
		if x <= -netW || x >= ScreenWidth {
			continue
		}
		// Down from above the screen, so that the mesh lines up with the
		// floats at the opening.
		top := n.gap - capH
		for y := top - meshH; y > -meshH; y -= meshH {
			drawAt(screen, g.art.mesh, x, y)
		}
		drawAt(screen, g.art.floats, x, top)
		bottom := n.gap + gapH
		drawAt(screen, g.art.floats, x, bottom)
		for y := bottom + capH; y < ScreenHeight; y += meshH {
			drawAt(screen, g.art.mesh, x, y)
		}
		if n.shrimp {
			bob := tri(g.ticks+i*20, 60) / 16
			drawAt(screen, g.art.shrimp[g.ticks/12%2], x+netW/2-shrimpSize/2, n.shrimpY+bob-2)
		}
	}
}

// drawBuri draws the buri centered on its box, nosing up or down with its
// speed, with a splash when it has dropped into the sea.
func (g *Game) drawBuri(screen *ebiten.Image) {
	v := g.vy
	if g.mode == modeOver && g.caught {
		v = maxFall // caught: it hangs nose down and drops
	}
	i := int((v - leap) / (maxFall - leap) * poseCount)
	pose := tilt[min(max(i, 0), poseCount-1)]
	x := buriX + boxW/2 - cellW/2
	y := int(g.y) + boxH/2 - cellH/2
	drawAt(screen, g.art.buri[pose], x, y)
	if g.mode == modeOver && !g.caught && g.modeTicks < 24 {
		// Drops of the splash, flying up and falling back.
		for k := range 5 {
			t := g.modeTicks
			dx := (k - 2) * (3 + t/3)
			dy := t*t/12 - t*(6+k%3)/2
			g.art.paints.fill(screen, splash, x+cellW/2+dx, sea+dy, 2, 2)
		}
	}
}

func (g *Game) drawHUD(screen *ebiten.Image) {
	if g.mode == modeTitle {
		return
	}
	line.Reset().Num(g.score).Shade(textShadow).Center(screen, ScreenWidth/2, 10, 3, textWhite)
	drawAt(screen, g.art.shrimp[0], 6, 6)
	line.Reset().Str("x").Num(g.shrimp).Shade(textShadow).Draw(screen, 20, 9, 1, textWhite)
	line.Reset().Str("BEST ").Num(g.best).Shade(textShadow).Right(screen, ScreenWidth-6, 9, 1, textWhite)
}

func (g *Game) drawOverlay(screen *ebiten.Image) {
	const mid = ScreenWidth / 2
	ps := g.art.paints
	switch g.mode {
	case modeTitle:
		ps.box(screen, 24, 20, 192, 196)
		line.Reset().Str("BURIPPY").Shade(boxEdge).Center(screen, mid, 30, 3, textYellow)
		// The press kit's buri, leaping.
		tw, th := g.art.title.Bounds().Dx(), g.art.title.Bounds().Dy()
		drawAt(screen, g.art.title, mid-tw/2, 56+tri(g.modeTicks*2, 128)/16)
		line.Reset().Str("A: LEAP").Center(screen, mid, 64+th, 1, textWhite)
		line.Reset().Str("SLIP THROUGH THE NETS").Center(screen, mid, 78+th, 1, textGray)
		if g.modeTicks/30%2 == 0 {
			line.Reset().Str("PRESS A").Center(screen, mid, 94+th, 2, textYellow)
		}
		if g.best > 0 {
			line.Reset().Str("BEST ").Num(g.best).Center(screen, mid, 114+th, 1, textWhite)
		}
		line.Reset().Str("BURI ART (C) BURIKAIGI").Center(screen, mid, 128+th, 1, textGray)
	case modeOver:
		if g.modeTicks < 20 {
			return
		}
		ps.box(screen, 40, 70, 160, 92)
		if g.caught {
			line.Reset().Str("CAUGHT!").Center(screen, mid, 80, 2, textRed)
		} else {
			line.Reset().Str("SPLASH!").Center(screen, mid, 80, 2, textRed)
		}
		line.Reset().Str("NETS ").Num(g.score).Center(screen, mid, 104, 1, textWhite)
		line.Reset().Str("SHRIMP ").Num(g.shrimp).Center(screen, mid, 116, 1, textWhite)
		if g.newBest {
			line.Reset().Str("NEW BEST!").Center(screen, mid, 130, 1, textYellow)
		} else {
			line.Reset().Str("BEST ").Num(g.best).Center(screen, mid, 130, 1, textGray)
		}
		if g.modeTicks > overTicks && g.modeTicks/30%2 == 0 {
			line.Reset().Str("PRESS A").Center(screen, mid, 146, 1, textYellow)
		}
	}
}

// box is a dark panel with a two-tone frame, drawn side by side rather than
// one over another.
func (ps *paints) box(screen *ebiten.Image, x, y, w, h int) {
	ps.fill(screen, boxLight, x-2, y-2, w+3, 1)
	ps.fill(screen, boxEdge, x+w+1, y-2, 1, 1)
	ps.fill(screen, boxEdge, x-2, y-1, w+4, 1)
	ps.fill(screen, boxEdge, x-2, y, 2, h)
	ps.fill(screen, boxEdge, x+w, y, 2, h)
	ps.fill(screen, boxEdge, x-2, y+h, w+4, 2)
	ps.fill(screen, boxColor, x, y, w, h)
}

// paints holds one-pixel images of the colors in use: a pixel of the right
// color is copied, where a tinted white pixel would be shaded pixel by pixel.
// It belongs to a Game's sprites, so that the launcher drops it with the
// game; made at start up, its images would stay in RAM all the time.
type paints struct {
	slot [40]struct {
		img  *ebiten.Image
		c    color.RGBA
		used int
	}
	tick int
}

func newPaints() *paints {
	p := &paints{}
	for i := range p.slot {
		p.slot[i].img = ebiten.NewImage(1, 1)
	}
	return p
}

// paint returns a one-pixel image of c.
func (ps *paints) paint(c color.RGBA) *ebiten.Image {
	ps.tick++
	h := (int(c.R)*31 + int(c.G)*7 + int(c.B)) % len(ps.slot)
	oldest := h
	for i := range 8 {
		p := &ps.slot[(h+i)%len(ps.slot)]
		if p.used > 0 && p.c == c {
			p.used = ps.tick
			return p.img
		}
		if p.used < ps.slot[oldest].used {
			oldest = (h + i) % len(ps.slot)
		}
	}
	p := &ps.slot[oldest]
	p.c, p.used = c, ps.tick
	p.img.Fill(c) // Fill marks the image opaque, which draws faster than Set
	return p.img
}

// fill draws a rectangle of c.
func (ps *paints) fill(screen *ebiten.Image, c color.RGBA, x, y, w, h int) {
	if w <= 0 || h <= 0 {
		return
	}
	var op ebiten.DrawImageOptions
	op.GeoM.Scale(float64(w), float64(h))
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(ps.paint(c), &op)
}

func drawAt(screen, img *ebiten.Image, x, y int) {
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(img, &op)
}
