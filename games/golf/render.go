package golf

import (
	"image/color"

	ebiten "github.com/sat0ken/ikaten"
	"github.com/sat0ken/ikaten/games/pixtext"
)

var (
	textWhite  = color.RGBA{250, 250, 250, 255}
	textYellow = color.RGBA{255, 220, 60, 255}
	textRed    = color.RGBA{255, 96, 80, 255}
	textGray   = color.RGBA{170, 190, 176, 255}
	textShadow = color.RGBA{14, 34, 20, 255}
	boardColor = color.RGBA{26, 62, 36, 255}
	boardLine  = color.RGBA{12, 34, 18, 255}
	boxColor   = color.RGBA{18, 44, 26, 255}
	boxEdge    = color.RGBA{198, 140, 82, 255}
	boxLight   = color.RGBA{236, 186, 118, 255}
	aimDot     = color.RGBA{255, 255, 255, 255}
	aimFar     = color.RGBA{255, 220, 60, 255}
	meterBack  = color.RGBA{8, 22, 12, 255}
	splash     = color.RGBA{220, 240, 255, 255}
)

var line pixtext.Line

// view keeps what is on the screen. The screen is not cleared between
// frames: a frame paints again only the tiles the ball, the aim, the flag
// and the gate were on, and then draws them where they are now.
type view struct {
	tiles
	dirty  [rows][cols]bool
	frame  int // the water's frame on the screen
	full   bool
	screen *ebiten.Image
	panel  panel
	gate   *ebiten.Image
}

// layout paints a hole's course, and has the next frame paint it all.
func (v *view) layout(c *course, i int) {
	v.paint(c, i)
	v.gate = nil
	if c.hasGate() {
		v.gate = gateImage(&c.h.gate)
	}
	v.full = true
}

// mark marks the tiles under a rectangle of the screen to be painted again
// on the next frame.
func (v *view) mark(x, y, w, h int) {
	y -= courseY
	x0, y0 := max(x/tileSize, 0), max(y/tileSize, 0)
	x1, y1 := min((x+w-1)/tileSize, cols-1), min((y+h-1)/tileSize, rows-1)
	if x+w <= 0 || y+h <= 0 {
		return
	}
	for ty := y0; ty <= y1; ty++ {
		for tx := x0; tx <= x1; tx++ {
			v.dirty[ty][tx] = true
		}
	}
}

func (v *view) drawTile(screen *ebiten.Image, tx, ty int) {
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(tx*tileSize), float64(courseY+ty*tileSize))
	screen.DrawImage(v.img[v.idx[v.frame][ty][tx]], &op)
}

// What is shown over the course.
type panel uint8

const (
	panelNone panel = iota
	panelTitle
	panelIntro
	panelDone
	panelCard
)

func (g *Game) panel() panel {
	switch {
	case g.mode == modeCard:
		return panelCard
	case g.mode == modeTitle:
		return panelTitle
	case g.phase == phaseIntro:
		return panelIntro
	case g.phase == phaseDone && g.phaseTicks > 30:
		return panelDone
	}
	return panelNone
}

func (g *Game) Draw(screen *ebiten.Image) {
	v := g.view
	mark(0)
	p := g.panel()
	frame := g.ticks / 32 % 2
	if v.full || screen != v.screen || p != v.panel {
		v.full, v.screen, v.panel, v.frame = false, screen, p, frame
		for ty := range rows {
			for tx := range cols {
				v.drawTile(screen, tx, ty)
				v.dirty[ty][tx] = false
			}
		}
	} else {
		for ty := range rows {
			for tx := range cols {
				if v.dirty[ty][tx] {
					v.drawTile(screen, tx, ty)
					v.dirty[ty][tx] = false
				}
			}
		}
		if frame != v.frame {
			v.frame = frame
			for _, i := range v.water {
				v.drawTile(screen, int(i)%cols, int(i)/cols)
			}
		}
	}
	mark(1)
	g.drawThings(screen)
	mark(2)
	g.drawBoard(screen)
	mark(3)
	g.drawPanel(screen, p)
	mark(4)
}

// drawAt draws an image with its top left at x, y on the course, and marks
// the tiles under it.
func (g *Game) drawAt(screen, img *ebiten.Image, x, y int) {
	b := img.Bounds()
	y += courseY
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(img, &op)
	g.view.mark(x, y, b.Dx(), b.Dy())
}

// fillAt fills a rectangle on the course, and marks the tiles under it.
func (g *Game) fillAt(screen *ebiten.Image, c color.RGBA, x, y, w, h int) {
	g.art.paints.fill(screen, c, x, y+courseY, w, h)
	g.view.mark(x, y+courseY, w, h)
}

// drawThings draws what moves on the course: the gate, the flag, the aim,
// the ball, and the splash.
func (g *Game) drawThings(screen *ebiten.Image) {
	if g.view.gate != nil {
		g.drawAt(screen, g.view.gate, g.c.gx, g.c.gy)
	}
	cx, cy := int(g.c.cup[0]>>8), int(g.c.cup[1]>>8)
	g.drawAt(screen, g.art.flag[g.ticks/24%2], cx, cy-flagH+1)

	bx, by := int(g.b.x>>8), int(g.b.y>>8)
	switch g.phase {
	case phaseAim, phaseSwing:
		g.drawAim(screen, bx, by)
	}
	switch {
	case g.phase == phaseSplash:
		// Rings spreading on the water where the ball went in.
		sx, sy := int(g.r.splash[0]>>8), int(g.r.splash[1]>>8)
		r := 2 + g.phaseTicks/4
		if g.phaseTicks < 36 {
			for k := range 8 {
				dx, dy := int(cos(k*angles/8))*r/unit, int(sin(k*angles/8))*r/unit
				g.fillAt(screen, splash, sx+dx-1, sy+dy-1, 2, 2)
			}
		}
	case g.phase == phaseDone && g.sunk():
		// Into the cup.
		switch t := g.phaseTicks; {
		case t < 6:
			g.drawAt(screen, g.art.ball, bx-ballSize/2, by-ballSize/2)
		case t < 12:
			g.drawAt(screen, g.art.small[0], bx-1, by-1)
		case t < 18:
			g.drawAt(screen, g.art.small[1], bx, by)
		}
	default:
		g.drawAt(screen, g.art.ball, bx-ballSize/2, by-ballSize/2)
	}
}

// drawAim draws dots from the ball the way it will go, as far as the
// first rail. While the meter runs they reach out with the power.
func (g *Game) drawAim(screen *ebiten.Image, bx, by int) {
	n := 7
	if g.phase == phaseSwing {
		n = 2 + g.power/8
	}
	c, s := int(cos(g.angle)), int(sin(g.angle))
	for k := 1; k <= n; k++ {
		d := 4 + k*6
		x, y := bx+c*d/unit, by+s*d/unit
		if g.c.solid(x, y) {
			break
		}
		col := aimDot
		if g.phase == phaseSwing && k > n-2 {
			col = aimFar
		}
		g.fillAt(screen, col, x-1, y-1, 2, 2)
	}
}

// drawBoard draws the board along the top: the hole, its par, the strokes
// on it, and the round against par, or the power meter while it runs.
func (g *Game) drawBoard(screen *ebiten.Image) {
	ps := g.art.paints
	ps.fill(screen, boardColor, 0, 0, ScreenWidth, courseY-1)
	ps.fill(screen, boardLine, 0, courseY-1, ScreenWidth, 1)
	const y = 4
	line.Reset().Str("HOLE ").Num(g.hole+1).Shade(textShadow).Draw(screen, 4, y, 1, textWhite)
	line.Reset().Str("PAR ").Num(holes[g.hole].par).Shade(textShadow).Draw(screen, 50, y, 1, textGray)
	line.Reset().Str("SHOT ").Num(g.strokes[g.hole]).Shade(textShadow).Draw(screen, 90, y, 1, textWhite)
	if g.phase == phaseSwing {
		const x, w = 148, 88
		ps.fill(screen, textGray, x-1, 3, w+2, 9)
		ps.fill(screen, meterBack, x, 4, w, 7)
		fill := g.power * w / 100
		c := color.RGBA{uint8(80 + g.power*17/10), uint8(220 - g.power), 60, 255}
		ps.fill(screen, c, x, 4, fill, 7)
		return
	}
	if g.mode == modeTitle {
		line.Reset().Str("DEMO").Shade(textShadow).Right(screen, ScreenWidth-4, y, 1, textYellow)
		return
	}
	line.Reset().Str("TOTAL ")
	score(&line, g.total()-g.parSoFarPlayed())
	line.Shade(textShadow).Right(screen, ScreenWidth-4, y, 1, textYellow)
}

// parSoFarPlayed is the par of the holes finished, and of this one once
// the ball is in, so that the total reads against them.
func (g *Game) parSoFarPlayed() int {
	p := g.parSoFar()
	if g.phase != phaseDone && g.mode != modeCard {
		p -= holes[g.hole].par
	}
	return p
}

// score adds a score against par: E for even, else with its sign.
func score(l *pixtext.Line, d int) {
	switch {
	case d == 0:
		l.Str("E")
	case d > 0:
		l.Str("+").Num(d)
	default:
		l.Num(d)
	}
}

// resultName is what a hole's score is called.
func resultName(strokes, par int) string {
	if strokes == 1 {
		return "HOLE IN ONE!"
	}
	switch strokes - par {
	case -3:
		return "ALBATROSS!"
	case -2:
		return "EAGLE!"
	case -1:
		return "BIRDIE!"
	case 0:
		return "PAR"
	case 1:
		return "BOGEY"
	case 2:
		return "DOUBLE BOGEY"
	}
	return "OVER PAR"
}

func (g *Game) drawPanel(screen *ebiten.Image, p panel) {
	const mid = ScreenWidth / 2
	ps := g.art.paints
	switch p {
	case panelTitle:
		ps.box(screen, 28, 26, 184, 76)
		line.Reset().Str("MINI GOLF").Shade(boxEdge).Center(screen, mid, 34, 3, textYellow)
		line.Reset().Str("9 HOLES  PAR ").Num(totalPar()).Center(screen, mid, 62, 1, textWhite)
		if g.modeTicks/30%2 == 0 {
			line.Reset().Str("PRESS A").Center(screen, mid, 76, 1, textYellow)
		}
		if g.best > 0 {
			line.Reset().Str("BEST ").Num(g.best).Center(screen, mid, 90, 1, textGray)
		} else {
			line.Reset().Str("<> AIM  A: SWING").Center(screen, mid, 90, 1, textGray)
		}
	case panelIntro:
		ps.box(screen, 56, 84, 128, 64)
		line.Reset().Str("HOLE ").Num(g.hole+1).Shade(boxEdge).Center(screen, mid, 92, 2, textYellow)
		line.Reset().Str(holeNames[g.hole]).Center(screen, mid, 114, 1, textWhite)
		line.Reset().Str("PAR ").Num(holes[g.hole].par).Center(screen, mid, 130, 1, textGray)
	case panelDone:
		ps.box(screen, 40, 92, 160, 48)
		s := g.strokes[g.hole]
		if g.sunk() {
			c := textWhite
			if s < holes[g.hole].par {
				c = textYellow
			}
			line.Reset().Str(resultName(s, holes[g.hole].par)).Shade(boxEdge).Center(screen, mid, 100, 2, c)
		} else {
			line.Reset().Str("PICKED UP").Shade(boxEdge).Center(screen, mid, 100, 2, textRed)
		}
		line.Reset().Num(s)
		if s == 1 {
			line.Str(" STROKE")
		} else {
			line.Str(" STROKES")
		}
		line.Center(screen, mid, 124, 1, textWhite)
	case panelCard:
		g.drawCard(screen)
	}
}

// drawCard draws the score card of the round.
func (g *Game) drawCard(screen *ebiten.Image) {
	const mid = ScreenWidth / 2
	g.art.paints.box(screen, 10, 34, 220, 172)
	line.Reset().Str("SCORE CARD").Shade(boxEdge).Center(screen, mid, 42, 2, textYellow)
	const label, col0, colW, totalX = 16, 60, 17, 216
	const y0 = 70
	line.Reset().Str("HOLE").Draw(screen, label, y0, 1, textGray)
	line.Reset().Str("PAR").Draw(screen, label, y0+16, 1, textGray)
	line.Reset().Str("YOU").Draw(screen, label, y0+32, 1, textGray)
	for i := range holeCount {
		x := col0 + i*colW
		line.Reset().Num(i+1).Center(screen, x, y0, 1, textGray)
		line.Reset().Num(holes[i].par).Center(screen, x, y0+16, 1, textWhite)
		s, c := g.strokes[i], textWhite
		switch {
		case s < holes[i].par:
			c = textYellow
		case s > holes[i].par:
			c = textGray
		}
		line.Reset().Num(s).Center(screen, x, y0+32, 1, c)
	}
	line.Reset().Str("ALL").Center(screen, totalX, y0, 1, textGray)
	line.Reset().Num(totalPar()).Center(screen, totalX, y0+16, 1, textWhite)
	line.Reset().Num(g.total()).Center(screen, totalX, y0+32, 1, textYellow)
	line.Reset().Num(g.total()).Str(" (")
	score(&line, g.total()-totalPar())
	line.Str(")").Shade(boxEdge).Center(screen, mid, 128, 2, textWhite)
	if g.newBest {
		line.Reset().Str("NEW BEST!").Center(screen, mid, 154, 1, textYellow)
	} else {
		line.Reset().Str("BEST ").Num(g.best).Center(screen, mid, 154, 1, textGray)
	}
	if g.modeTicks > 40 && g.modeTicks/30%2 == 0 {
		line.Reset().Str("PRESS A").Center(screen, mid, 178, 1, textYellow)
	}
}

// box is a dark panel with a wooden frame, drawn side by side rather than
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
// game.
type paints struct {
	slot [24]struct {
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
