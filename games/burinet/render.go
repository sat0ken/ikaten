package burinet

import (
	"image/color"

	ebiten "github.com/sat0ken/ikaten"
	"github.com/sat0ken/ikaten/games/pixtext"
)

var (
	textWhite  = color.RGBA{250, 250, 250, 255}
	textYellow = color.RGBA{255, 220, 60, 255}
	textRed    = color.RGBA{255, 110, 90, 255}
	textGray   = color.RGBA{170, 196, 214, 255}
	textShadow = color.RGBA{8, 24, 48, 255}
	boardColor = color.RGBA{14, 40, 80, 255}
	boardLine  = color.RGBA{6, 20, 44, 255}
	boxColor   = color.RGBA{10, 32, 66, 255}
	boxEdge    = color.RGBA{226, 206, 154, 255}
	boxLight   = color.RGBA{255, 244, 210, 255}
	splashDot  = color.RGBA{236, 248, 255, 255}
)

var line pixtext.Line

// A rect is where something was drawn, to be painted over next frame.
type rect struct{ x, y, w, h int16 }

// view keeps what is on the screen. The screen is not cleared between
// frames: a frame paints again only the tiles that something was drawn on
// the frame before, and then draws everything where it is now.
type view struct {
	tiles
	dirty  [rows][cols]bool
	drawn  [160]rect
	nDrawn int
	full   bool
	screen *ebiten.Image
	panel  panel
}

func (v *view) layout() {
	v.paint()
	v.full = true
}

// mark marks the tiles under a rectangle of the screen to be painted again
// on the next frame.
func (v *view) mark(x, y, w, h int) {
	y -= boardH
	if x+w <= 0 || y+h <= 0 || w <= 0 || h <= 0 {
		return
	}
	x0, y0 := max(x/tileSize, 0), max(y/tileSize, 0)
	x1, y1 := min((x+w-1)/tileSize, cols-1), min((y+h-1)/tileSize, rows-1)
	for ty := y0; ty <= y1; ty++ {
		for tx := x0; tx <= x1; tx++ {
			v.dirty[ty][tx] = true
		}
	}
}

// drew records that something was drawn over a rectangle of the screen.
func (v *view) drew(x, y, w, h int) {
	if v.nDrawn == len(v.drawn) {
		v.mark(x, y, w, h)
		return
	}
	v.drawn[v.nDrawn] = rect{int16(x), int16(y), int16(w), int16(h)}
	v.nDrawn++
}

func (v *view) drawTile(screen *ebiten.Image, tx, ty int) {
	var op ebiten.DrawImageOptions
	op.GeoM.Translate(float64(tx*tileSize), float64(boardH+ty*tileSize))
	screen.DrawImage(v.img[v.idx[ty][tx]], &op)
}

// What is shown over the bay.
type panel uint8

const (
	panelNone panel = iota
	panelTitle
	panelReady
	panelOver
)

func (g *Game) panel() panel {
	switch {
	case g.mode == modeTitle:
		return panelTitle
	case g.mode == modePlay && g.modeTicks <= readyTicks:
		return panelReady
	case g.mode == modeOver:
		return panelOver
	}
	return panelNone
}

func (g *Game) Draw(screen *ebiten.Image) {
	v := g.view
	mark(0)
	p := g.panel()
	if v.full || v.screen != screen || v.panel != p {
		v.full, v.screen, v.panel = false, screen, p
		for ty := range rows {
			for tx := range cols {
				v.drawTile(screen, tx, ty)
				v.dirty[ty][tx] = false
			}
		}
	} else {
		for i := range v.nDrawn {
			r := &v.drawn[i]
			v.mark(int(r.x), int(r.y), int(r.w), int(r.h))
		}
		for ty := range rows {
			for tx := range cols {
				if v.dirty[ty][tx] {
					v.drawTile(screen, tx, ty)
					v.dirty[ty][tx] = false
				}
			}
		}
	}
	v.nDrawn = 0
	mark(1)
	g.drawThings(screen)
	mark(2)
	g.drawBoard(screen)
	mark(3)
	g.drawPanel(screen, p)
	mark(4)
}

// drawAt draws img with its middle at x, y of the sea, and records it.
func (g *Game) drawAt(screen, img *ebiten.Image, x, y float32) {
	g.drawFlipped(screen, img, false, x, y)
}

// drawTurned draws a turning at heading k with its middle at x, y.
func (g *Game) drawTurned(screen *ebiten.Image, t *turning, k int, x, y float32) {
	img, flip := t.at(k)
	g.drawFlipped(screen, img, flip, x, y)
}

func (g *Game) drawFlipped(screen, img *ebiten.Image, flip bool, x, y float32) {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	sx, sy := int(x+0.5)-w/2, boardH+int(y+0.5)-h/2
	var op ebiten.DrawImageOptions
	if flip {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(float64(w), 0)
	}
	op.GeoM.Translate(float64(sx), float64(sy))
	screen.DrawImage(img, &op)
	g.view.drew(sx, sy, w, h)
}

// fillAt fills a rectangle of the sea, and records it.
func (g *Game) fillAt(screen *ebiten.Image, c color.RGBA, x, y, w, h int) {
	y += boardH
	if x < 0 {
		w += x
		x = 0
	}
	if y < boardH {
		h -= boardH - y
		y = boardH
	}
	w, h = min(w, ScreenWidth-x), min(h, ScreenHeight-y)
	if w <= 0 || h <= 0 {
		return
	}
	g.art.paints.fill(screen, c, x, y, w, h)
	g.view.drew(x, y, w, h)
}

func (g *Game) drawThings(screen *ebiten.Image) {
	a := g.art
	g.drawBox(screen)
	for i := range g.wakes {
		w := &g.wakes[i]
		if w.age < 36 && (w.x != 0 || w.y != 0) {
			s := 3 - w.age/12
			g.fillAt(screen, foam, int(w.x)-s/2, int(w.y)-s/2, s, s)
		}
	}
	for i := range g.fish {
		f := &g.fish[i]
		if f.alive {
			g.drawTurned(screen, &a.fish[f.kind], int(f.dir), f.x, f.y)
		}
	}
	for i := range g.jellies {
		j := &g.jellies[i]
		if j.alive {
			g.drawAt(screen, a.jelly[(g.ticks/40+i)%2], j.x, j.y)
		}
	}
	if d := &g.dolphin; d.alive {
		g.drawTurned(screen, &a.dolphin, int(heading(d.vx, d.vy)/2), d.x, d.y)
	}
	b := &g.boat
	g.drawTurned(screen, &a.boat, int(b.facing), b.x, b.y)
	if g.mode == modePlay && g.hauling == 0 && g.left() > 0 && g.nearBox() && g.ticks/16%2 == 0 {
		line.Reset().Str("A:HAUL")
		w := line.Width(1)
		x := max(1, min(ScreenWidth-w-1, int(b.x)-w/2))
		// Below the boat, unless that is on the box or the beach.
		y := boardH + int(b.y) + 9
		if b.y < g.box.y0 || b.y > 180 {
			y = max(boardH+1, boardH+int(b.y)-17)
		}
		line.Shade(textShadow).Draw(screen, x, y, 1, textYellow)
		g.view.drew(x, y, w+1, pixtext.Height+1)
	}
	for i := range g.popups {
		p := &g.popups[i]
		if p.ticks == 0 {
			continue
		}
		line.Reset().Str(p.text)
		if p.kg > 0 {
			line.Str("+").Num(p.kg).Str("KG")
		}
		c := textYellow
		if p.text != "" {
			c = textRed
		}
		w := line.Width(1)
		x := max(1, min(ScreenWidth-w-1, int(p.x)-w/2))
		y := boardH + int(p.y)
		line.Shade(textShadow).Draw(screen, x, y, 1, c)
		g.view.drew(x, y, w+1, pixtext.Height+1)
	}
}

// drawBox draws the box net: its rope, and a float every 9 pixels. While
// it is hauled, the fish in it splash.
func (g *Game) drawBox(screen *ebiten.Image) {
	bx := &g.box
	x0, y0, x1, y1 := int(bx.x0+0.5), int(bx.y0+0.5), int(bx.x1+0.5), int(bx.y1+0.5)
	g.fillAt(screen, rope, x0, y0, x1-x0+1, 1)
	g.fillAt(screen, rope, x0, y0, 1, y1-y0+1)
	g.fillAt(screen, rope, x1, y0, 1, y1-y0+1)
	if bx.closed {
		g.fillAt(screen, rope, x0, y1, x1-x0+1, 1)
	} else {
		g.fillAt(screen, rope, x0, y1, mouthX0-x0+1, 1)
		g.fillAt(screen, rope, mouthX1, y1, x1-mouthX1+1, 1)
	}
	f := g.art.float
	for x := x0; x <= x1; x += 9 {
		g.drawAt(screen, f, float32(x), float32(y0))
		if bx.closed || x <= mouthX0 || x >= mouthX1 {
			g.drawAt(screen, f, float32(x), float32(y1))
		}
	}
	for y := y0 + 9; y < y1; y += 9 {
		g.drawAt(screen, f, float32(x0), float32(y))
		g.drawAt(screen, f, float32(x1), float32(y))
	}
	if g.hauling > 0 {
		n := 0
		for i := range g.fish {
			if fi := &g.fish[i]; fi.alive && bx.inside(fi.x, fi.y) {
				n++
			}
		}
		n = min(n, 12)
		for i := range n {
			h := hash(g.hauling/6, i)
			x := x0 + 2 + int(h%uint32(max(1, x1-x0-4)))
			y := y0 + 2 + int(h/4096%uint32(max(1, y1-y0-4)))
			g.fillAt(screen, splashDot, x, y, 2, 2)
			g.fillAt(screen, splashDot, x+2+int(h>>28%3), y-1, 1, 1)
		}
	}
}

// drawBoard draws the bar at the top: the catch, the fish in the net and
// the time left.
func (g *Game) drawBoard(screen *ebiten.Image) {
	ps := g.art.paints
	ps.fill(screen, boardColor, 0, 0, ScreenWidth, boardH-1)
	ps.fill(screen, boardLine, 0, boardH-1, ScreenWidth, 1)
	y := (boardH - 1 - pixtext.Height) / 2
	if g.mode == modeTitle {
		line.Reset().Str("BEST ").Num(g.best).Str("KG").Draw(screen, 4, y, 1, textGray)
		line.Reset().Str("DEMO").Right(screen, ScreenWidth-4, y, 1, textGray)
		return
	}
	line.Reset().Str("CATCH ").Num(g.kg).Str("KG").Draw(screen, 4, y, 1, textWhite)
	in, _ := g.fishIn()
	line.Reset().Str("NET ").Num(in).Center(screen, 136, y, 1, textYellow)
	s := (g.left() + tps - 1) / tps
	c := textWhite
	if s <= 10 && g.ticks/15%2 == 0 {
		c = textRed
	}
	line.Reset().Num(s/60).Str(":").Pad(s%60, 2).Right(screen, ScreenWidth-4, y, 1, c)
}

func (g *Game) drawPanel(screen *ebiten.Image, p panel) {
	ps := g.art.paints
	switch p {
	case panelTitle:
		// Low on the screen, so that the demo's nets show above it.
		ps.box(screen, 18, 124, 204, 104)
		var op ebiten.DrawImageOptions
		op.GeoM.Translate(28, 130)
		screen.DrawImage(g.art.title, &op)
		line.Reset().Str("BURI").Shade(textShadow).Center(screen, 160, 132, 3, textWhite)
		line.Reset().Str("NET").Shade(textShadow).Center(screen, 160, 156, 3, textYellow)
		line.Reset().Str("SET-NET FISHING").Center(screen, 160, 182, 1, textGray)
		line.Reset().Str("IN TOYAMA BAY").Center(screen, 160, 192, 1, textGray)
		if g.ticks/30%2 == 0 {
			line.Reset().Str("PRESS A").Shade(textShadow).Center(screen, 160, 204, 1, textYellow)
		}
		line.Reset().Str("BURI ART (C) BURIKAIGI").Center(screen, ScreenWidth/2, 216, 1, textGray)
	case panelReady:
		ps.box(screen, 16, 128, 208, 72)
		line.Reset().Str("DRIVE THE BURI").Center(screen, ScreenWidth/2, 136, 1, textWhite)
		line.Reset().Str("INTO THE BOX NET").Center(screen, ScreenWidth/2, 146, 1, textWhite)
		line.Reset().Str("BESIDE THE NET, A TO HAUL").Center(screen, ScreenWidth/2, 160, 1, textYellow)
		line.Reset().Str("MIND DOLPHINS AND JELLYFISH").Center(screen, ScreenWidth/2, 170, 1, textGray)
		if g.modeTicks/15%2 == 0 {
			line.Reset().Str("READY").Shade(textShadow).Center(screen, ScreenWidth/2, 182, 1, textYellow)
		}
	case panelOver:
		ps.box(screen, 32, 36, 176, 150)
		line.Reset().Str("DAWN").Shade(textShadow).Center(screen, ScreenWidth/2, 44, 2, textYellow)
		y := 68
		for k := range kindCount {
			line.Reset().Str(kinds[k].name).Draw(screen, 46, y, 1, textWhite)
			line.Reset().Num(g.caught[k]).Str("x").Num(kinds[k].kg).Right(screen, 150, y, 1, textGray)
			line.Reset().Num(g.caught[k]*kinds[k].kg).Str("KG").Right(screen, 194, y, 1, textWhite)
			y += 14
		}
		ps.fill(screen, boxEdge, 46, y, 148, 1)
		y += 6
		line.Reset().Str("CATCH").Draw(screen, 46, y, 1, textYellow)
		line.Reset().Num(g.kg).Str("KG").Right(screen, 194, y, 1, textYellow)
		y += 14
		line.Reset().Str("HAULS").Draw(screen, 46, y, 1, textGray)
		line.Reset().Num(g.hauls).Right(screen, 194, y, 1, textGray)
		y += 14
		if g.newBest && g.ticks/20%2 == 0 {
			line.Reset().Str("NEW BEST!").Shade(textShadow).Center(screen, ScreenWidth/2, y, 1, textRed)
		} else if !g.newBest {
			line.Reset().Str("BEST ").Num(g.best).Str("KG").Center(screen, ScreenWidth/2, y, 1, textGray)
		}
		if g.modeTicks > overTicks {
			line.Reset().Str("PRESS A").Center(screen, ScreenWidth/2, 172, 1, textWhite)
		}
	}
}

// box draws a panel with a frame.
func (ps *paints) box(screen *ebiten.Image, x, y, w, h int) {
	ps.fill(screen, boxEdge, x, y, w, h)
	ps.fill(screen, boxLight, x+1, y+1, w-2, 1)
	ps.fill(screen, boxColor, x+2, y+2, w-4, h-4)
}

// paints holds one-pixel images of the colors drawn as rectangles, the
// ones drawn least lately given over to new colors.
type paints struct {
	slot [16]struct {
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
