package golf

import (
	"image"
	"image/color"

	ebiten "github.com/sat0ken/ikaten"
)

// The course is painted a pixel at a time when a hole is laid out, light
// coming from the top left, and cut into tiles. Most tiles look like
// others, so only the different ones are kept: a hole takes a few hundred
// tiles of 128 bytes, not a screen's 107 KB.
var (
	grassBase  = color.RGBA{52, 122, 58, 255}
	grassLight = color.RGBA{76, 150, 72, 255}
	grassDark  = color.RGBA{38, 98, 46, 255}
	flowerEye  = color.RGBA{250, 214, 70, 255}
	petalWhite = color.RGBA{246, 246, 236, 255}
	petalPink  = color.RGBA{240, 130, 170, 255}

	leafDark  = color.RGBA{18, 66, 32, 255}
	leaf      = color.RGBA{34, 102, 46, 255}
	leafMid   = color.RGBA{54, 132, 58, 255}
	leafLight = color.RGBA{96, 172, 82, 255}

	railEdge  = color.RGBA{72, 42, 26, 255}
	railLight = color.RGBA{236, 186, 118, 255}
	railWood  = color.RGBA{198, 140, 82, 255}
	railGrain = color.RGBA{172, 114, 64, 255}
	railDark  = color.RGBA{146, 94, 54, 255}

	greenLight = color.RGBA{104, 194, 86, 255}
	greenDark  = color.RGBA{90, 178, 76, 255}
	slopeLight = color.RGBA{132, 190, 74, 255}
	slopeDark  = color.RGBA{120, 176, 66, 255}
	slopeArrow = color.RGBA{170, 220, 110, 255}
	matColor   = color.RGBA{150, 216, 124, 255}
	matEdge    = color.RGBA{112, 184, 94, 255}
	sandColor  = color.RGBA{230, 204, 146, 255}
	sandDot    = color.RGBA{204, 172, 112, 255}
	sandRim    = color.RGBA{214, 184, 124, 255}
	waterColor = color.RGBA{50, 118, 210, 255}
	waterLight = color.RGBA{120, 182, 242, 255}
	waterFoam  = color.RGBA{196, 228, 250, 255}

	cupDeep   = color.RGBA{14, 26, 14, 255}
	cupSide   = color.RGBA{44, 70, 40, 255}
	cupRim    = color.RGBA{226, 240, 214, 255}
	bumperRim = color.RGBA{122, 22, 34, 255}
	bumperRed = color.RGBA{228, 66, 58, 255}
	bumperLit = color.RGBA{255, 214, 200, 255}
)

const (
	outsideClass = iota
	railClass
	greenClass
)

const maxTrees = 24

// painter paints a hole's course.
type painter struct {
	c     *course
	trees [maxTrees][2]int // centers, in pixels, on tile corners
	nt    int
}

func (p *painter) class(px, py int) int {
	switch {
	case p.c.at(px, py) == ' ':
		return outsideClass
	case p.c.rail(px, py):
		return railClass
	}
	return greenClass
}

// hash mixes a tile's place into a number that picks how it looks.
func hash(x, y, salt int) uint32 {
	h := uint32(x)*73856093 ^ uint32(y)*19349663 ^ uint32(salt)*83492791
	h ^= h >> 13
	h *= 0x5bd1e995
	return h ^ h>>15
}

// plantTrees puts trees on tile corners well away from the course and from
// one another.
func (p *painter) plantTrees(salt int) {
	p.nt = 0
	for ty := 2; ty < rows-1; ty++ {
		for tx := 2; tx < cols-1; tx++ {
			if hash(tx, ty, salt)%3 != 0 || p.nt == maxTrees {
				continue
			}
			clearArea := true
			for y := ty - 2; y <= ty+1 && clearArea; y++ {
				for x := tx - 2; x <= tx+1; x++ {
					if p.c.at(x*tileSize, y*tileSize) != ' ' {
						clearArea = false
						break
					}
				}
			}
			for i := range p.nt {
				t := p.trees[i]
				if abs(t[0]/tileSize-tx) < 4 && abs(t[1]/tileSize-ty) < 4 {
					clearArea = false
				}
			}
			if clearArea {
				p.trees[p.nt] = [2]int{tx * tileSize, ty * tileSize}
				p.nt++
			}
		}
	}
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

func shade(c color.RGBA) color.RGBA {
	return color.RGBA{c.R / 4 * 3, c.G / 4 * 3, c.B / 4 * 3, 255}
}

// at returns the color of a pixel of the course, with the water as it is
// in one of its two frames.
func (p *painter) at(px, py, frame int) color.RGBA {
	switch p.class(px, py) {
	case outsideClass:
		return p.grass(px, py)
	case railClass:
		return p.rail(px, py)
	}
	c := p.c
	ch := c.at(px, py)
	lx, ly := px&(tileSize-1), py&(tileSize-1)

	// Bumpers, which stand above their shadows.
	for i := range c.nb {
		b := c.bumpers[i]
		dx, dy := 2*px+1-int(b[0]>>7), 2*py+1-int(b[1]>>7) // in half pixels
		if d := dx*dx + dy*dy; d < 20*20 {
			switch {
			case d >= 16*16:
				return bumperRim
			case (dx+6)*(dx+6)+(dy+6)*(dy+6) < 5*5:
				return bumperLit
			}
			return bumperRed
		}
	}

	var col color.RGBA
	stripe := (px+py)/16%2 == 0
	switch ch {
	case 's':
		col = sandColor
		if p.class(px-1, py) == greenClass && c.at(px-1, py) != 's' || p.class(px+1, py) == greenClass && c.at(px+1, py) != 's' ||
			p.class(px, py-1) == greenClass && c.at(px, py-1) != 's' || p.class(px, py+1) == greenClass && c.at(px, py+1) != 's' {
			col = sandRim
		} else if (lx*5+ly*3+lx*ly)%7 == 0 {
			col = sandDot
		}
	case 'w':
		col = waterColor
		if p.class(px-1, py) == greenClass && c.at(px-1, py) != 'w' || p.class(px+1, py) == greenClass && c.at(px+1, py) != 'w' ||
			p.class(px, py-1) == greenClass && c.at(px, py-1) != 'w' || p.class(px, py+1) == greenClass && c.at(px, py+1) != 'w' {
			col = waterFoam
		} else if ly%4 == 1 && (lx+frame*3+ly/4*4)%8 < 3 {
			col = waterLight
		}
	case '<', '>', '^', 'v':
		col = slopeDark
		if stripe {
			col = slopeLight
		}
		x, y := lx, ly
		switch ch {
		case '<':
			x = tileSize - 1 - lx
		case 'v':
			x, y = ly, lx
		case '^':
			x, y = tileSize-1-ly, lx
		}
		if (px/tileSize+py/tileSize)%2 == 0 && x == 2+(3-abs(2*y-7)/2) {
			col = slopeArrow
		}
	default:
		col = greenDark
		if stripe {
			col = greenLight
		}
	}
	if ch == 'T' && lx >= 1 && lx <= 6 && ly >= 1 && ly <= 6 {
		col = matColor
		if lx == 1 || lx == 6 || ly == 1 || ly == 6 {
			col = matEdge
		}
	}
	if ch == 'O' {
		dx, dy := 2*px+1-int(c.cup[0]>>7), 2*py+1-int(c.cup[1]>>7)
		switch d := dx*dx + dy*dy; {
		case d < 7*7 && dx+dy < 2:
			return cupDeep
		case d < 7*7:
			return cupSide
		case d < 9*9:
			return cupRim
		}
	}

	// Shadows of the rails and the bumpers, cast down and to the right.
	shadow := p.class(px-1, py-1) == railClass || p.class(px-2, py-2) == railClass ||
		p.class(px-1, py-2) == railClass || p.class(px-2, py-1) == railClass
	for i := range c.nb {
		b := c.bumpers[i]
		dx, dy := 2*px+1-int(b[0]>>7)-6, 2*py+1-int(b[1]>>7)-6
		if dx*dx+dy*dy < 20*20 {
			shadow = true
		}
	}
	if shadow {
		col = shade(col)
	}
	return col
}

// rail paints the wooden rails: an outline, a lit edge facing the light,
// a darker one away from it, and grain along the rail.
func (p *painter) rail(px, py int) color.RGBA {
	if p.class(px-1, py) != railClass || p.class(px+1, py) != railClass ||
		p.class(px, py-1) != railClass || p.class(px, py+1) != railClass {
		return railEdge
	}
	if p.class(px, py-2) != railClass || p.class(px-2, py) != railClass {
		return railLight
	}
	if p.class(px, py+2) != railClass || p.class(px+2, py) != railClass {
		return railDark
	}
	lx, ly := px&(tileSize-1), py&(tileSize-1)
	across := p.class(px-tileSize, py) == railClass || p.class(px+tileSize, py) == railClass
	if across && ly == 4 && lx != 6 || !across && lx == 4 && ly != 6 {
		return railGrain
	}
	return railWood
}

// grass paints the ground outside the course: tufts and flowers, and the
// trees, with the shadows the trees and the rails cast.
func (p *painter) grass(px, py int) color.RGBA {
	tx, ty := px/tileSize, py/tileSize
	plain := false
	for i := range p.nt {
		t := p.trees[i]
		dx, dy := px-t[0], py-t[1]
		if d := dx*dx + dy*dy; d < 10*10 {
			switch {
			case d >= 9*9:
				return leafDark
			case (dx+3)*(dx+3)+(dy+3)*(dy+3) < 4*4:
				return leafLight
			case (dx+2)*(dx+2)+(dy+2)*(dy+2) < 7*7:
				if (dx*7+dy*13+200)%11 == 0 {
					return leaf
				}
				return leafMid
			case (dx*5+dy*9+200)%7 == 0:
				return leafDark
			}
			return leaf
		}
		// Any tile a tree reaches is plain grass, so that trees look
		// alike tile for tile and share tiles.
		if abs(t[0]-tx*tileSize-tileSize/2) <= 16 && abs(t[1]-ty*tileSize-tileSize/2) <= 16 {
			plain = true
		}
	}
	col := grassBase
	if !plain {
		lx, ly := px&(tileSize-1), py&(tileSize-1)
		switch v := hash(tx, ty, 7) % 10; {
		case v < 3 && (lx == 2 && ly >= 4 && ly <= 5 || lx == 3 && ly == 3 || lx == 4 && ly >= 4 && ly <= 5):
			col = grassLight
		case v >= 3 && v < 5 && (lx == 5 && ly >= 1 && ly <= 2 || lx == 6 && ly == 0 || lx == 1 && ly == 6):
			col = grassLight
		case v == 5 && (lx == 1 && ly == 2 || lx == 5 && ly == 5):
			col = grassDark
		case v >= 8:
			petal := petalWhite
			if v == 9 {
				petal = petalPink
			}
			switch dx, dy := lx-3, ly-3; {
			case dx == 0 && dy == 0:
				col = flowerEye
			case abs(dx)+abs(dy) == 1:
				col = petal
			case dx == 1 && dy == 2 || dx == 0 && dy == 3:
				col = grassDark // the stalk
			}
		}
	}
	shadow := p.class(px-1, py-1) == railClass || p.class(px-2, py-2) == railClass
	for i := range p.nt {
		t := p.trees[i]
		dx, dy := px-t[0]-3, py-t[1]-3
		if dx*dx+dy*dy < 10*10 {
			shadow = true
		}
	}
	if shadow {
		col = shade(col)
	}
	return col
}

// tiles holds a hole's course cut into tiles, the ones alike kept once.
type tiles struct {
	img   []*ebiten.Image
	idx   [2][rows][cols]uint16 // for the two frames of the water
	water []uint16              // the tiles that change with the frame: y*cols + x
}

func rgb565(c color.RGBA) uint16 {
	return uint16(c.R>>3)<<11 | uint16(c.G>>2)<<5 | uint16(c.B>>3)
}

// paint lays out a hole's tiles. It takes long enough to do once a hole.
func (t *tiles) paint(c *course, salt int) {
	p := &painter{c: c}
	p.plantTrees(salt)

	type tile [tileSize * tileSize]uint16
	var kept []tile
	seen := make(map[uint64]uint16)
	t.water = t.water[:0]
	var px tile
	add := func() uint16 {
		h := uint64(14695981039346656037)
		for _, v := range px {
			h = (h ^ uint64(v)) * 1099511628211
		}
		if i, ok := seen[h]; ok && kept[i] == px {
			return i
		}
		i := uint16(len(kept))
		kept = append(kept, px)
		if _, ok := seen[h]; !ok {
			seen[h] = i
		}
		return i
	}
	for ty := range rows {
		for tx := range cols {
			for frame := range 2 {
				for y := range tileSize {
					for x := range tileSize {
						px[y*tileSize+x] = rgb565(p.at(tx*tileSize+x, ty*tileSize+y, frame))
					}
				}
				t.idx[frame][ty][tx] = add()
				if c.at(tx*tileSize, ty*tileSize) != 'w' {
					t.idx[1][ty][tx] = t.idx[0][ty][tx]
					break
				}
			}
			if t.idx[0][ty][tx] != t.idx[1][ty][tx] {
				t.water = append(t.water, uint16(ty*cols+tx))
			}
		}
	}

	// One image holds them all, side by side. Filled first, it is opaque,
	// and opaque tiles are copied without looking at a mask.
	atlas := ebiten.NewImage(len(kept)*tileSize, tileSize)
	atlas.Fill(color.RGBA{0, 0, 0, 255})
	t.img = make([]*ebiten.Image, len(kept))
	var buf [tileSize * tileSize * 4]byte
	for i := range kept {
		for j, v := range kept[i] {
			r, g, b := byte(v>>11), byte(v>>5&63), byte(v&31)
			buf[j*4], buf[j*4+1], buf[j*4+2], buf[j*4+3] = r<<3|r>>2, g<<2|g>>4, b<<3|b>>2, 255
		}
		sub := atlas.SubImage(image.Rect(i*tileSize, 0, (i+1)*tileSize, tileSize)).(*ebiten.Image)
		sub.WritePixels(buf[:])
		t.img[i] = sub
	}
}

// The ball, the flag and the gate.
var spritePalette = map[byte]color.RGBA{
	'W': {252, 252, 248, 255},
	'w': {214, 220, 214, 255},
	'g': {150, 160, 150, 255},
	'K': {30, 36, 30, 255},
	'P': {236, 236, 226, 255},
	'p': {150, 150, 140, 255},
	'R': {232, 48, 48, 255},
	'r': {168, 28, 36, 255},
	'Y': {250, 214, 70, 255},
}

var ballArt = []string{
	".wWw.",
	"wWWWw",
	"WWWWw",
	"wWWwg",
	".wgg.",
}

// The flag on its pole, in the wind: the pole's foot is at the bottom
// left, in the cup.
var flagArt = [2][]string{
	{
		"PRRRRRR..",
		"PRRRRRRR.",
		"PRRYRRRRR",
		"PRRRRRRr.",
		"PrRRRrr..",
		"Pp.......",
		"Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp",
		"pp",
	},
	{
		".........",
		"PRRRRR...",
		"PRRRRRRR.",
		"PRRYRRRRR",
		"PRRRRRRRr",
		"PrRRRRrr.",
		"Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp", "Pp",
		"pp",
	},
}

const (
	ballSize = 5
	flagW    = 9
	flagH    = 20
)

type sprites struct {
	ball   *ebiten.Image
	small  [2]*ebiten.Image // the ball dropping into the cup
	flag   [2]*ebiten.Image
	paints *paints
}

func sprite(rows []string, w int, pal map[byte]color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(w, len(rows))
	for y, row := range rows {
		for x := range len(row) {
			if c, ok := pal[row[x]]; ok {
				img.Set(x, y, c)
			}
		}
	}
	return img
}

func newSprites() *sprites {
	a := &sprites{paints: newPaints()}
	a.ball = sprite(ballArt, ballSize, spritePalette)
	a.small[0] = sprite([]string{".W.", "WWw", ".w."}, 3, spritePalette)
	a.small[1] = sprite([]string{"w"}, 1, spritePalette)
	for f := range a.flag {
		a.flag[f] = sprite(flagArt[f], flagW, spritePalette)
	}
	return a
}

// gateImage paints a gate: a barrier in red and white stripes.
func gateImage(g *gate) *ebiten.Image {
	img := ebiten.NewImage(g.w, g.h)
	for y := range g.h {
		for x := range g.w {
			c := spritePalette['K']
			if x > 0 && y > 0 && x < g.w-1 && y < g.h-1 {
				c = spritePalette['P']
				if (x+y)/4%2 == 0 {
					c = spritePalette['R']
				}
				if x == 1 || y == 1 {
					c = color.RGBA{255, 255, 255, 255}
				}
			}
			img.Set(x, y, c)
		}
	}
	return img
}
