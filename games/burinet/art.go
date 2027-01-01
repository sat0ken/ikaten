package burinet

import (
	"image"
	"image/color"
	"math"

	ebiten "github.com/sat0ken/ikaten"
)

// The bay is painted a pixel at a time when the game starts and cut into
// tiles, the ones alike kept once; the creatures are drawn from shapes
// turned to each heading, so that they are sharp at every angle.
const (
	tileSize = 8
	cols     = seaW / tileSize
	rows     = seaH / tileSize
)

var (
	seaDeep    = color.RGBA{22, 64, 130, 255}
	seaShallow = color.RGBA{54, 134, 188, 255}
	foam       = color.RGBA{230, 244, 250, 255}
	sandWet    = color.RGBA{196, 172, 120, 255}
	sand       = color.RGBA{226, 206, 154, 255}
	sandDot    = color.RGBA{204, 182, 128, 255}
	rock       = color.RGBA{112, 112, 118, 255}
	rockLit    = color.RGBA{160, 160, 166, 255}
	rockDark   = color.RGBA{70, 70, 78, 255}
	rope       = color.RGBA{20, 34, 56, 255}
	floatColor = color.RGBA{244, 122, 42, 255}
	floatLit   = color.RGBA{255, 204, 150, 255}
	floatDark  = color.RGBA{176, 70, 24, 255}
	postColor  = color.RGBA{110, 70, 40, 255}
)

func init() {
	for i := range headings {
		a := float64(i) * 2 * math.Pi / float64(len(headings))
		headings[i] = [2]float32{float32(math.Cos(a)), float32(math.Sin(a))}
	}
}

func lerp(a, b uint8, t, n int) uint8 { return uint8(int(a) + (int(b)-int(a))*t/n) }

func hash(x, y int) uint32 {
	h := uint32(x)*73856093 ^ uint32(y)*19349663
	h ^= h >> 13
	h *= 0x5bd1e995
	return h ^ h>>15
}

func abs(x int) int {
	if x < 0 {
		return -x
	}
	return x
}

var rocks = [...][3]int{{18, 214, 5}, {30, 219, 3}, {62, 221, 4}, {196, 213, 4}, {214, 219, 6}, {232, 212, 3}}

// floatOn reports whether a pixel is on a float of the net s, which has one
// every 9 pixels from its start, and where on it.
func floatOn(s *seg, x, y float32) (on bool, dx, dy float32) {
	lx, ly := s.x1-s.x0, s.y1-s.y0
	l := sqrt(lx*lx + ly*ly)
	along := ((x-s.x0)*lx + (y-s.y0)*ly) / l
	k := float32(int(along/9 + 0.5))
	if k < 0 || k*9 > l {
		return false, 0, 0
	}
	fx, fy := s.x0+lx/l*k*9, s.y0+ly/l*k*9
	dx, dy = x-fx, y-fy
	return dx*dx+dy*dy < 3.6, dx, dy
}

// nearSeg reports whether a pixel is near enough to s to be on its rope or
// floats, in whole numbers: most of the bay is not, and float math is slow
// on a chip without an FPU.
func nearSeg(s *seg, px, py int) bool {
	const m = 4
	x0, x1, y0, y1 := int(s.x0), int(s.x1), int(s.y0), int(s.y1)
	return px >= min(x0, x1)-m && px <= max(x0, x1)+m && py >= min(y0, y1)-m && py <= max(y0, y1)+m
}

// seaAt returns the color of a pixel of the bay without the box: the sea,
// darker out at sea, the wings and the leader, the surf and the beach.
func seaAt(px, py int) color.RGBA {
	x, y := float32(px)+0.5, float32(py)+0.5
	for i := range fixedNets {
		s := &fixedNets[i]
		if !nearSeg(s, px, py) {
			continue
		}
		if on, dx, dy := floatOn(s, x, y); on {
			switch {
			case dx+dy < -1:
				return floatLit
			case dx+dy > 1:
				return floatDark
			}
			return floatColor
		}
	}
	if px >= leaderX-1 && px <= leaderX+1 && py >= shoreY && py < shoreY+5 {
		return postColor // the leader's post on the beach
	}
	for i := range fixedNets {
		if !nearSeg(&fixedNets[i], px, py) {
			continue
		}
		if _, _, d2 := fixedNets[i].closest(x, y); d2 < 0.5 {
			return rope
		}
	}
	lx, ly := px&(tileSize-1), py&(tileSize-1)
	wave := tri(px, 32) / 22 // the surf's edge goes in and out
	switch {
	case py >= shoreY:
		for _, r := range rocks {
			dx, dy := px-r[0], py-r[1]
			if d := dx*dx + dy*dy; d <= r[2]*r[2] {
				switch {
				case d >= (r[2]-1)*(r[2]-1) && dx+dy > 0:
					return rockDark
				case dx+dy < -r[2]/2:
					return rockLit
				}
				return rock
			}
		}
		if py < shoreY+4+wave {
			return sandWet
		}
		if (lx*5+ly*3+lx*ly+px/tileSize)%9 == 0 {
			return sandDot
		}
		return sand
	case py >= shoreY-3+wave:
		return foam
	}
	band := py / tileSize
	c := color.RGBA{lerp(seaDeep.R, seaShallow.R, band, rows-1), lerp(seaDeep.G, seaShallow.G, band, rows-1), lerp(seaDeep.B, seaShallow.B, band, rows-1), 255}
	// Here and there the wind ruffles the water.
	if v := hash(px/tileSize, band) % 8; v < 2 && (ly == 3 && lx >= 2 && lx <= 4 || ly == 2 && lx == 3) {
		c.R, c.G, c.B = c.R+16, c.G+20, c.B+22
	}
	return c
}

// tri is a triangle wave of period p, from 0 to 64.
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

// tiles holds the bay cut into tiles, the ones alike kept once.
type tiles struct {
	img []*ebiten.Image
	idx [rows][cols]uint16
}

func rgb565(c color.RGBA) uint16 {
	return uint16(c.R>>3)<<11 | uint16(c.G>>2)<<5 | uint16(c.B>>3)
}

// paint lays out the bay's tiles. Tiles alike are found by a 64-bit hash
// of their pixels, so that nothing larger than the list of hashes is made
// and thrown away: the atlas is made once the count is known, and the
// tiles painted again into it.
func (t *tiles) paint() {
	var px [tileSize * tileSize]uint16
	tile := func(tx, ty int) uint64 {
		h := uint64(14695981039346656037)
		for y := range tileSize {
			for x := range tileSize {
				v := rgb565(seaAt(tx*tileSize+x, ty*tileSize+y))
				px[y*tileSize+x] = v
				h = (h ^ uint64(v)) * 1099511628211
			}
		}
		return h
	}
	hashes := make([]uint64, 0, 160)
	first := make([]uint16, 0, 160) // where each was first seen: ty*cols + tx
	for ty := range rows {
		for tx := range cols {
			h := tile(tx, ty)
			i := 0
			for i < len(hashes) && hashes[i] != h {
				i++
			}
			if i == len(hashes) {
				hashes = append(hashes, h)
				first = append(first, uint16(ty*cols+tx))
			}
			t.idx[ty][tx] = uint16(i)
		}
	}
	// One image holds them all, side by side. Filled first, it is opaque,
	// and opaque tiles are copied without looking at a mask.
	atlas := ebiten.NewImage(len(first)*tileSize, tileSize)
	atlas.Fill(color.RGBA{0, 0, 0, 255})
	t.img = make([]*ebiten.Image, len(first))
	var buf [tileSize * tileSize * 4]byte
	for i, at := range first {
		tile(int(at)%cols, int(at)/cols)
		for j, v := range px {
			r, g, b := byte(v>>11), byte(v>>5&63), byte(v&31)
			buf[j*4], buf[j*4+1], buf[j*4+2], buf[j*4+3] = r<<3|r>>2, g<<2|g>>4, b<<3|b>>2, 255
		}
		sub := atlas.SubImage(image.Rect(i*tileSize, 0, (i+1)*tileSize, tileSize)).(*ebiten.Image)
		sub.WritePixels(buf[:])
		t.img[i] = sub
	}
}

// A shape paints a creature lying along u, its head toward +u, its back
// across v, both in pixels from its middle; it returns false off it.
type shape func(u, v float64) (color.RGBA, bool)

// A turning is a shape drawn at n headings, heading k pointing k/n of a
// turn clockwise from the right. Only the headings from straight down
// round by the left to straight up are kept: the shapes are the same on
// both sides, so the others are these drawn mirrored.
type turning struct {
	img []*ebiten.Image
	n   int
}

// turned draws a shape at n headings side by side in one image, each in a
// cell size pixels square, and cuts them out.
func turned(s shape, n, size int) turning {
	kept := n/2 + 1
	atlas := ebiten.NewImage(kept*size, size)
	t := turning{img: make([]*ebiten.Image, kept), n: n}
	for i := range kept {
		a := float64(n/4+i) * 2 * math.Pi / float64(n)
		ca, sa := math.Cos(a), math.Sin(a)
		for y := range size {
			for x := range size {
				px, py := float64(x)+0.5-float64(size)/2, float64(y)+0.5-float64(size)/2
				if c, ok := s(px*ca+py*sa, -px*sa+py*ca); ok {
					atlas.Set(i*size+x, y, c)
				}
			}
		}
		t.img[i] = atlas.SubImage(image.Rect(i*size, 0, (i+1)*size, size)).(*ebiten.Image)
	}
	return t
}

// at returns the picture for heading k, and whether to draw it mirrored.
func (t *turning) at(k int) (*ebiten.Image, bool) {
	k &= t.n - 1
	if k >= t.n/4 && k <= t.n*3/4 {
		return t.img[k-t.n/4], false
	}
	return t.img[(t.n/2-k)&(t.n-1)-t.n/4], true
}

// fishShape is a buri seen from above, length l and width w: a dark back,
// the yellow band along each side, silver below it, and a forked tail.
func fishShape(l, w float64) shape {
	return func(u, v float64) (color.RGBA, bool) {
		t := u/l + 0.5
		av := math.Abs(v)
		if t >= 0.16 && t <= 1 {
			// Round at the head, and narrowing to the tail.
			p := (t - 0.64) / 0.36
			hw := w / 2 * math.Sqrt(math.Max(0, 1-p*p))
			if t < 0.64 {
				p = (0.64 - t) / 0.5
				hw = w / 2 * math.Max(0, 1-p*p*0.92)
			}
			if av <= hw {
				switch r := av / hw; {
				case t > 0.86 && r < 0.5:
					return color.RGBA{38, 60, 84, 255}, true // its eyes and snout
				case r < 0.3:
					return color.RGBA{44, 104, 120, 255}, true
				case r < 0.68:
					return color.RGBA{255, 214, 64, 255}, true
				}
				return color.RGBA{226, 236, 244, 255}, true
			}
		}
		if t >= 0 && t < 0.2 {
			f := 1 - t/0.2
			if av <= w*0.6*f+0.5 && av >= w*0.18*f {
				return color.RGBA{150, 180, 200, 255}, true
			}
		}
		return color.RGBA{}, false
	}
}

// boatShape is a small fishing boat seen from above: a white hull, a
// wooden deck, and the wheelhouse aft.
func boatShape(u, v float64) (color.RGBA, bool) {
	const l, w = 17.0, 7.5
	t := u/l + 0.5
	hw := w / 2
	if t > 0.62 {
		hw = w / 2 * math.Sqrt(math.Max(0, (1-t)/0.38))
	}
	av := math.Abs(v)
	switch {
	case t < 0 || t > 1 || av > hw:
		return color.RGBA{}, false
	case av > hw-1.1 || t < 0.05:
		return color.RGBA{240, 242, 244, 255}, true
	case t > 0.18 && t < 0.46 && av < hw-1.6:
		if t > 0.41 {
			return color.RGBA{150, 196, 236, 255}, true // the windows
		}
		return color.RGBA{60, 110, 180, 255}, true
	case t > 0.7 && av < 0.6:
		return color.RGBA{220, 60, 50, 255}, true // a flag at the bow
	}
	return color.RGBA{190, 160, 112, 255}, true
}

// dolphinShape is a dolphin seen from above: a grey back with its fin,
// and its flukes.
func dolphinShape(u, v float64) (color.RGBA, bool) {
	const l, w = 19.0, 5.6
	t := u/l + 0.5
	av := math.Abs(v)
	if t >= 0.12 && t <= 1 {
		p := (t - 0.55) / 0.45
		hw := w / 2 * math.Sqrt(math.Max(0, 1-p*p))
		if t > 0.92 {
			hw = math.Min(hw, 0.8)
		}
		if av <= hw {
			if t > 0.44 && t < 0.6 && av < 0.9 {
				return color.RGBA{56, 64, 84, 255}, true
			}
			if av > hw-0.9 {
				return color.RGBA{150, 162, 184, 255}, true
			}
			return color.RGBA{100, 112, 138, 255}, true
		}
	}
	if t >= 0 && t < 0.12 && av < 1+3.2*(1-math.Abs(t-0.06)/0.06) {
		return color.RGBA{86, 96, 122, 255}, true
	}
	return color.RGBA{}, false
}

var jellyArt = [2][]string{
	{
		"..www..",
		".wpppw.",
		"wpPpPpw",
		"wppppp.",
		"wpPpPpw",
		".wpppw.",
		"..www..",
	},
	{
		".......",
		".wwwww.",
		"wpPpPpw",
		"wppppw.",
		"wpPpPpw",
		".wwwww.",
		".......",
	},
}

var floatArt = []string{
	".oo.",
	"Oooo",
	"oood",
	".dd.",
}

var palette = map[byte]color.RGBA{
	'w': {236, 232, 250, 255},
	'p': {238, 178, 220, 255},
	'P': {214, 110, 184, 255},
	'o': floatColor,
	'O': floatLit,
	'd': floatDark,
}

func sprite(rows []string, pal map[byte]color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(len(rows[0]), len(rows))
	for y, row := range rows {
		for x := range len(row) {
			if c, ok := pal[row[x]]; ok {
				img.Set(x, y, c)
			}
		}
	}
	return img
}

// The cells the turned creatures are drawn in.
var fishCell = [kindCount]int{11, 14, 18}

const (
	boatCell    = 21
	dolphinCell = 23
	jellySize   = 7
	floatSize   = 4
)

type sprites struct {
	fish    [kindCount]turning // 16 headings each
	boat    turning            // 8 headings
	dolphin turning            // 8 headings
	jelly   [2]*ebiten.Image
	float   *ebiten.Image
	title   *ebiten.Image // in flash
	paints  *paints
}

func newSprites() *sprites {
	a := &sprites{paints: newPaints()}
	sizes := [kindCount][2]float64{{9, 4}, {12, 5}, {16, 6.4}}
	for k := range kindCount {
		a.fish[k] = turned(fishShape(sizes[k][0], sizes[k][1]), len(headings), fishCell[k])
	}
	a.boat = turned(boatShape, 8, boatCell)
	a.dolphin = turned(dolphinShape, 8, dolphinCell)
	for f := range a.jelly {
		a.jelly[f] = sprite(jellyArt[f], palette)
	}
	a.float = sprite(floatArt, palette)
	a.title = loadTitle()
	return a
}
