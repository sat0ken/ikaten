package buri

import (
	"image"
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
	poleLight  = color.RGBA{240, 240, 248, 255}
	poleShade  = color.RGBA{170, 170, 190, 255}
	knobColor  = color.RGBA{255, 210, 60, 255}
	knobShade  = color.RGBA{200, 140, 30, 255}
	flagRed    = color.RGBA{230, 70, 60, 255}
	flagGreen  = color.RGBA{60, 200, 90, 255}
	flagDark   = color.RGBA{30, 140, 60, 255}
	dashLine   = color.RGBA{255, 255, 255, 255}
)

var line pixtext.Line

// T is a tile's size on the screen.
const T = tile * zoom

func (g *Game) Draw(screen *ebiten.Image) {
	lk := &looks[g.stage]
	cam := int(g.camera * zoom)
	mark(0)
	g.drawBackground(screen, lk, cam)
	mark(1)
	g.drawTiles(screen, cam)
	mark(2)
	g.drawEnemies(screen, cam)
	mark(3)
	g.drawBuri(screen, cam) // behind the title too, where it runs on its own
	mark(4)
	g.drawHUD(screen)
	mark(5)
	g.drawOverlay(screen)
	mark(6)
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

// backdrop holds what is drawn for the stage being played: its far and near
// strips copied out of flash, and its tiles. It belongs to a Game, made in
// NewGame, and is dropped with it: in the launcher it would otherwise take
// some 65 KB of RAM while other games run.
type backdrop struct {
	// far and near have room for the tallest strip of any stage; farCut and
	// nearCut are the parts the stage's strips fill.
	far, near       *ebiten.Image
	farCut, nearCut *ebiten.Image
	tiles           tiles // the stage's tiles
}

// tiles are a stage's tiles, in its colors.
type tiles struct {
	groundTop, block, crate *ebiten.Image
	ground                  [2]*ebiten.Image
}

func newBackdrop() *backdrop {
	farH, nearH := 0, 0
	for i := range looks {
		farH, nearH = max(farH, looks[i].far.h), max(nearH, looks[i].near.h)
	}
	return &backdrop{far: ebiten.NewImage(stripWidth, farH), near: ebiten.NewImage(stripWidth, nearH)}
}

// load copies a stage's strips out of flash, where drawn every frame they
// would take several times as long, and draws its tiles. startStage calls it.
func (b *backdrop) load(art *sprites, stage int) {
	lk := &looks[stage]
	b.tiles = tiles{
		groundTop: tileSprite(groundTopArt, groundLetters, lk.ground[:]),
		ground: [2]*ebiten.Image{
			tileSprite(groundArt[0], groundLetters, lk.ground[:]),
			tileSprite(groundArt[1], groundLetters, lk.ground[:]),
		},
		block: tileSprite(blockArt, blockLetters, lk.block[:]),
		crate: tileSprite(crateArt, crateLetters, lk.crate[:]),
	}
	b.far.Fill(color.RGBA{0, 0, 0, 255}) // opaque: see solidArt
	drawAt(b.far, art.far[stage], 0, 0)
	b.farCut = b.far.SubImage(image.Rect(0, 0, stripWidth, lk.far.h)).(*ebiten.Image)
	b.nearCut = nil
	if lk.near.h > 0 {
		b.near.Fill(color.RGBA{0, 0, 0, 255})
		drawAt(b.near, art.near[stage], 0, 0)
		b.nearCut = b.near.SubImage(image.Rect(0, 0, stripWidth, lk.near.h)).(*ebiten.Image)
	}
}

// scrolled draws a strip side by side across the screen, scrolled by offset.
func scrolled(screen, img *ebiten.Image, offset, y int) {
	for x := -(offset % stripWidth); x < ScreenWidth; x += stripWidth {
		drawAt(screen, img, x, y)
	}
}

// bands fills rows y0 to y1 with the gradient, a band of one color at a
// time.
func (ps *paints) bands(screen *ebiten.Image, gr *gradient, y0, y1 int) {
	for y := y0; y < y1; {
		next := min((y/gr.band+1)*gr.band, y1)
		if y >= gr.height {
			next = y1 // the last band goes on down
		}
		ps.fill(screen, gr.at(y), 0, y, ScreenWidth, next-y)
		y = next
	}
}

// drawBackground draws the sky or the water, clouds or bubbles, and the far
// and near strips, which scroll slower than the ground: the Tateyama range
// and the waves at the beach, rocks and kelp in the deep bay, and the great
// wave and the waves on the stormy sea.
func (g *Game) drawBackground(screen *ebiten.Image, lk *look, cam int) {
	if g.filled != screen {
		// Filling the whole screen marks it opaque, after which drawing on
		// it need not mark what it covers. The backdrop covers all of it in
		// any case, so it is done once.
		screen.Fill(lk.sky.top)
		g.filled = screen
	}
	b := g.back
	g.art.paints.bands(screen, &lk.sky, 0, lk.far.y)
	if lk.clouds {
		for i := range 4 {
			x := (i*180+97*i%60-cam/16)%cloudSpan - 40
			if x < -40 {
				x += cloudSpan
			}
			drawAt(screen, g.art.farCloud, x, 8+i*23%50)
		}
	}
	scrolled(screen, b.farCut, cam/lk.far.div, lk.far.y)
	below := lk.far.y + lk.far.h
	if b.nearCut == nil {
		g.art.paints.bands(screen, &lk.sky, below, ScreenHeight)
	} else {
		g.art.paints.fill(screen, lk.mid, 0, below, ScreenWidth, lk.near.y-below)
		scrolled(screen, b.nearCut, cam/lk.near.div, lk.near.y)
		below = lk.near.y + lk.near.h
		g.art.paints.fill(screen, lk.low, 0, below, ScreenWidth, ScreenHeight-below)
	}
	if lk.bubbles {
		for i := range 6 {
			// Each rises from the floor to the roof, wobbling, and comes
			// round again.
			y := ScreenHeight - (g.ticks/2+i*53)%(ScreenHeight+8)
			x := (i*71+tri(g.ticks+i*40, 64)/16-cam/3)%(ScreenWidth+12) - 6
			if x < -6 {
				x += ScreenWidth + 12
			}
			drawAt(screen, g.art.bubble, x, y)
		}
	}
}

// cloudSpan is how far apart the clouds far behind come round again.
const cloudSpan = 4 * 180

// ground reports whether a tile is ground, for the edges and the grass.
// Off the map counts as ground.
func (g *Game) ground(c, r int) bool {
	if c < 0 || c >= g.width || r < 0 || r >= rows {
		return true // nothing to edge off the map
	}
	return solid(g.level[r][c])
}

// drawTiles draws the map in view: ground with its top where it meets the
// water or the air and an edge on its open sides, blocks, crates, foam, urchins,
// shrimp and flags.
func (g *Game) drawTiles(screen *ebiten.Image, cam int) {
	s := g.stage
	edge := looks[s].ground[3]
	ts := &g.back.tiles
	c0, c1 := cam/T, min((cam+ScreenWidth)/T+1, g.width)
	for c := c0; c < c1; c++ {
		x := c*T - cam
		for r := 0; r < rows; r++ { // a run of ground moves r on
			y := r * T
			switch t := g.level[r][c]; t {
			case '#':
				run := r
				for run < rows && g.level[run][c] == '#' {
					run++
				}
				top := !g.ground(c, r-1)
				for rr := r; rr < run; rr++ {
					img := ts.ground[(c+rr)%2]
					if rr == r && top {
						img = ts.groundTop
					}
					drawAt(screen, img, x, rr*T)
				}
				g.drawEdges(screen, edge, c, r, run, top, x)
				r = run - 1
			case '=':
				drawAt(screen, ts.block, x, y)
			case 'd':
				drawAt(screen, ts.crate, x, y)
			case '-':
				drawAt(screen, g.art.foam, x, y)
			case '^':
				drawAt(screen, g.art.urchin, x, y)
			case 'o':
				// The shrimp bob, each a little after the last.
				drawAt(screen, g.art.shrimp[(g.ticks/12+c)%2], x+2, y+2+tri(g.ticks*2+c*16, 128)/32)
			case 'C', 'c':
				g.art.paints.fill(screen, poleShade, x+3, y-12, 2, T+12)
				g.art.paints.fill(screen, poleLight, x+3, y-12, 1, T+12)
				flag := flagRed
				if t == 'c' {
					flag = flagGreen
				}
				for i := range 8 {
					g.art.paints.fill(screen, flag, x+5, y-12+i, 10-abs(i-4)*2, 1)
				}
			case 'G':
				g.art.paints.fill(screen, poleShade, x+6, y, 4, T)
				g.art.paints.fill(screen, poleLight, x+6, y, 2, T)
				if r == 0 || g.level[r-1][c] != 'G' {
					g.drawPass(screen, x, y)
				}
			}
		}
	}
}

// drawEdges draws the edge of a run of ground in column c, rows r to run,
// where its sides or its bottom meet the air: a stretch at a time.
func (g *Game) drawEdges(screen *ebiten.Image, edge color.RGBA, c, r, run int, top bool, x int) {
	for side := -1; side <= 1; side += 2 {
		from := -1
		for rr := r; rr <= run; rr++ {
			open := rr < run && !g.ground(c+side, rr)
			if open && from < 0 {
				from = rr
			}
			if !open && from >= 0 {
				y0 := from * T
				if from == r && top {
					y0 += 4 // under the top
				}
				ex := x
				if side > 0 {
					ex = x + T - 2
				}
				g.art.paints.fill(screen, edge, ex, y0, 2, rr*T-y0)
				from = -1
			}
		}
	}
	if !g.ground(c, run) {
		g.art.paints.fill(screen, edge, x, run*T-2, T, 2)
	}
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// drawPass draws the PASS flag waving on top of the goal's pole.
func (g *Game) drawPass(screen *ebiten.Image, x, y int) {
	for i := range 40 {
		wave := tri(i*4+g.ticks*3, 128) / 16
		h := 18
		if i == 39 {
			h = 16
		}
		g.art.paints.fill(screen, flagGreen, x+10+i, y-2+wave, 1, h)
		g.art.paints.fill(screen, flagDark, x+10+i, y+15+wave, 1, 1)
	}
	line.Reset().Str("PASS").Shade(flagDark).Draw(screen, x+19, y+3+tri(g.ticks*3+40, 128)/16, 1, textWhite)
	g.art.paints.fill(screen, knobShade, x+5, y-6, 6, 6)
	g.art.paints.fill(screen, knobColor, x+5, y-6, 4, 4)
}

func (g *Game) drawEnemies(screen *ebiten.Image, cam int) {
	frame := g.ticks / 10 % 2
	for i := range g.enemies {
		e := &g.enemies[i]
		if !e.alive {
			continue
		}
		x, y := int(e.x*zoom)-cam, int(e.y*zoom)
		if x < -T || x > ScreenWidth {
			continue
		}
		var img *ebiten.Image
		switch {
		case e.squashed > 0:
			img = g.art.squash
		case e.kind == squid:
			img = g.art.squid[frame]
		case e.kind == hermit:
			img = g.art.hermit[frame]
		default:
			img = g.art.crab[frame]
		}
		var op ebiten.DrawImageOptions
		if e.vx < 0 {
			op.GeoM.Scale(-1, 1)
			op.GeoM.Translate(T, 0)
		}
		op.GeoM.Translate(float64(x), float64(y+T-img.Bounds().Dy()))
		screen.DrawImage(img, &op)
	}
}

// drawBuri draws the buri in its pose, standing centered on its box.
func (g *Game) drawBuri(screen *ebiten.Image, cam int) {
	if g.mode == modePlay && g.hurt > 0 && g.hurt%6 < 3 {
		return
	}
	pose := poseStand
	switch {
	case g.dash > 0:
		pose = poseDash
	case !g.onGround && g.vy < 0:
		pose = poseRise
	case !g.onGround:
		pose = poseFall
	case g.vx > 0.1 || g.vx < -0.1:
		pose = poseStep + g.ticks/6%2
	}
	x := int((g.x+boxW/2)*zoom) - cam - cellW/2
	y := int((g.y+boxH)*zoom) - cellH
	if g.mode == modeDead {
		// Up and away.
		y -= g.modeTicks * 6 / 5
	}
	if g.dash > 0 {
		// Speed lines behind.
		for i := range 3 {
			l := 6 + (g.dash+i*3)%5*2
			lx := x + 4 - l
			if g.facing < 0 {
				lx = x + cellW - 4
			}
			g.art.paints.fill(screen, dashLine, lx, y+cellH-18+i*5, l, 1)
		}
	}
	var op ebiten.DrawImageOptions
	if g.facing < 0 {
		op.GeoM.Scale(-1, 1)
		op.GeoM.Translate(cellW, 0)
	}
	op.GeoM.Translate(float64(x), float64(y))
	screen.DrawImage(g.art.buri[pose], &op)
}

func (g *Game) drawHUD(screen *ebiten.Image) {
	if g.mode == modeTitle {
		return
	}
	for i := range hearts {
		img := g.art.heart[0]
		if i >= g.heartsLeft {
			img = g.art.heart[1]
		}
		drawAt(screen, img, 4+i*16, 4)
	}
	drawAt(screen, g.art.shrimp[0], 54, 4)
	line.Reset().Str("x").Num(g.shrimp).Shade(textShadow).Draw(screen, 68, 7, 1, textWhite)
	line.Reset().Str("BURI x").Num(g.livesLeft).Shade(textShadow).Draw(screen, 108, 7, 1, textWhite)
	line.Reset().Num(g.score).Shade(textShadow).Right(screen, ScreenWidth-4, 7, 1, textWhite)
}

func (g *Game) drawOverlay(screen *ebiten.Image) {
	const mid = ScreenWidth / 2
	switch g.mode {
	case modeTitle:
		g.art.paints.box(screen, 16, 20, 208, 200)
		line.Reset().Str("BURI JUMP").Shade(boxEdge).Center(screen, mid, 30, 3, textYellow)
		// The press kit's buri, leaping.
		tw, th := g.art.title.Bounds().Dx(), g.art.title.Bounds().Dy()
		drawAt(screen, g.art.title, mid-tw/2, 56+tri(g.modeTicks*2, 128)/16)
		line.Reset().Str("A: JUMP   B: DASH").Center(screen, mid, 64+th, 1, textWhite)
		line.Reset().Str("DASH BREAKS CRATES").Center(screen, mid, 78+th, 1, textGray)
		if g.modeTicks/30%2 == 0 {
			line.Reset().Str("PRESS A").Center(screen, mid, 94+th, 2, textYellow)
		}
		line.Reset().Str("BURI ART (C) BURIKAIGI").Center(screen, mid, 120+th, 1, textGray)
	case modeIntro:
		g.art.paints.box(screen, 48, 88, 144, 56)
		line.Reset().Str("STAGE ").Num(g.stage+1).Center(screen, mid, 96, 1, textGray)
		line.Reset().Str(stages[g.stage].name).Center(screen, mid, 114, 2, textWhite)
	case modeDead:
		if g.modeTicks > 30 {
			g.art.paints.box(screen, 60, 100, 120, 32)
			line.Reset().Str("BURI x").Num(g.livesLeft).Center(screen, mid, 112, 1, textWhite)
		}
	case modeClear:
		g.art.paints.box(screen, 48, 88, 144, 56)
		line.Reset().Str("PASS!").Center(screen, mid, 98, 2, flagGreen)
		line.Reset().Str("SCORE ").Num(g.score).Center(screen, mid, 124, 1, textWhite)
	case modeOver:
		g.art.paints.box(screen, 40, 88, 160, 64)
		line.Reset().Str("GAME OVER").Center(screen, mid, 100, 2, textRed)
		line.Reset().Str("SCORE ").Num(g.score).Center(screen, mid, 132, 1, textWhite)
	case modeEnd:
		g.art.paints.box(screen, 28, 52, 184, 140)
		line.Reset().Str("ALL PASS!").Center(screen, mid, 62, 2, flagGreen)
		drawAt(screen, g.art.title, mid-g.art.title.Bounds().Dx()/2, 88+tri(g.modeTicks*3, 128)/16)
		line.Reset().Str("SCORE ").Num(g.score).Center(screen, mid, 174, 1, textYellow)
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
	slot [48]struct {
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
