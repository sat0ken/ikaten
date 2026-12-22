//go:build ignore

// gen draws buri's images from the BuriKaigi 2027 press kit pictures in src
// (see README.md there): the buri's poses, the large buri for the title, and
// the stages' backdrop strips with the waves in them.
// Usage: go run gen.go, then run go generate in games/buri.
package main

import (
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
)

// These match the constants in art.go and render.go; TestAssetSizes and
// TestBackdropColors check them.
const (
	screenWidth = 240
	cellW       = 36 // a pose's cell in buri.png
	cellH       = 34
	stripWidth  = 240
)

// The poses, in the order of the frames in art.go: standing, two steps,
// rising, falling and dashing. angle turns the press kit's leaping buri,
// whose head points up and a little right, clockwise in degrees.
var poses = [...]float64{50, 42, 58, 14, 92, 70}

// scale is the pose's size against the picture in src.
const scale = 0.11

// blueShare is how much of a pixel the blue must cover to win it.
var blueShare = 0.28

// The stages' skies and seas. A gradient is drawn in bands of rows of one
// color each, so that render.go fills the same colors as the strips have
// baked in. These must match looks in art.go.
type gradient struct {
	top, bottom color.NRGBA
	height      int // rows from the top of the screen
	band        int // rows of one color
}

func (g gradient) at(y int) color.NRGBA {
	n := (g.height + g.band - 1) / g.band
	b := min(y/g.band, n-1)
	return color.NRGBA{step(g.top.R, g.bottom.R, b, n-1), step(g.top.G, g.bottom.G, b, n-1), step(g.top.B, g.bottom.B, b, n-1), 255}
}

func step(x, y uint8, b, n int) uint8 { return uint8(int(x) + (int(y)-int(x))*b/n) }

var (
	beachSky = gradient{color.NRGBA{84, 150, 228, 255}, color.NRGBA{200, 228, 250, 255}, 112, 4}
	deepSea  = gradient{color.NRGBA{22, 58, 112, 255}, color.NRGBA{6, 18, 48, 255}, 240, 8}
	stormSky = gradient{color.NRGBA{58, 66, 90, 255}, color.NRGBA{150, 160, 178, 255}, 152, 4}

	beachFar = color.NRGBA{120, 184, 230, 255} // the sea far out, above the waves
	stormFar = color.NRGBA{70, 98, 128, 255}
)

// How far the waves behind are faded toward the sea or the sky. Under the
// near strips the sea is the press kit's blue faded as much: low in art.go.
const beachHaze, stormHaze, bigWaveHaze = 0.4, 0.3, 0.3

// Where the strips stand on the screen; render.go has the same.
const (
	beachFarY, beachFarH   = 72, 40
	beachNearY, beachNearH = 132, 60
	deepFarY, deepFarH     = 120, 72
	stormFarY, stormFarH   = 80, 72
	stormNearY, stormNearH = 180, 60
)

func main() {
	buri := load("src/buri2.png")
	wave1 := load("src/wave1.png")
	wave2 := load("src/wave2.png")

	save("buri.png", posesImage(keepLargest(buri)))
	save("title.png", titleImage(buri))
	save("beachfar.png", beachMountains())
	save("beachnear.png", waveStrip(wave2, beachNearH, beachFar, beachHaze))
	save("deepfar.png", deepRocks())
	save("stormfar.png", bigWave(wave1))
	save("stormnear.png", waveStrip(wave2, stormNearH, stormFar, stormHaze))
}

func load(name string) *image.NRGBA {
	f, err := os.Open(name)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	b := img.Bounds()
	out := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := range b.Dy() {
		for x := range b.Dx() {
			out.Set(x, y, img.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return out
}

func save(name string, img image.Image) {
	f, err := os.Create(name)
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
}

// keepLargest keeps the largest piece of the picture and drops the splashes
// around it, which at the size of a pose would be stray dots.
func keepLargest(src *image.NRGBA) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	label := make([]int, w*h)
	var sizes []int
	stack := []int{}
	for i := range label {
		if label[i] != 0 || src.Pix[i*4+3] < 128 {
			continue
		}
		sizes = append(sizes, 0)
		id := len(sizes)
		label[i] = id
		stack = append(stack[:0], i)
		for len(stack) > 0 {
			p := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			sizes[id-1]++
			x, y := p%w, p/w
			for _, d := range [4][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				nx, ny := x+d[0], y+d[1]
				if nx < 0 || ny < 0 || nx >= w || ny >= h {
					continue
				}
				q := ny*w + nx
				if label[q] == 0 && src.Pix[q*4+3] >= 128 {
					label[q] = id
					stack = append(stack, q)
				}
			}
		}
	}
	best := 0
	for i, s := range sizes {
		if s > sizes[best] {
			best = i
		}
	}
	out := image.NewNRGBA(src.Bounds())
	for i := range label {
		if label[i] == best+1 {
			copy(out.Pix[i*4:i*4+4], src.Pix[i*4:i*4+4])
		}
	}
	return out
}

// affine maps a point: x' = a*x + b*y + c, y' = d*x + e*y + f.
type affine struct{ a, b, c, d, e, f float64 }

func (m affine) apply(x, y float64) (float64, float64) {
	return m.a*x + m.b*y + m.c, m.d*x + m.e*y + m.f
}

// render draws src into r of dst, mapping each pixel of dst back into src by
// inv and averaging 8×8 samples. Over a background bg the result is opaque
// with smooth edges; without one, a pixel is opaque where the picture covers
// at least half of it and clear elsewhere, since ikaten's masks are of one
// bit.
func render(dst *image.NRGBA, r image.Rectangle, src *image.NRGBA, inv affine, bg func(x, y int) color.NRGBA) {
	const ss = 8
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			var cr, cg, cb, ca float64
			var counts [len(inks)]float64
			for j := range ss {
				for i := range ss {
					sx, sy := inv.apply(float64(x-r.Min.X)+(float64(i)+0.5)/ss, float64(y-r.Min.Y)+(float64(j)+0.5)/ss)
					px, py := int(math.Floor(sx)), int(math.Floor(sy))
					if px < 0 || py < 0 || px >= sw || py >= sh {
						continue
					}
					p := src.Pix[(py*sw+px)*4:]
					a := float64(p[3]) / 255
					cr += float64(p[0]) * a
					cg += float64(p[1]) * a
					cb += float64(p[2]) * a
					ca += a
					if a >= 0.5 {
						counts[nearest(float64(p[0]), float64(p[1]), float64(p[2]))]++
					}
				}
			}
			n := float64(ss * ss)
			cr, cg, cb, ca = cr/n, cg/n, cb/n, ca/n
			if bg != nil {
				b := bg(x, y)
				dst.SetNRGBA(x, y, color.NRGBA{
					uint8(cr + float64(b.R)*(1-ca) + 0.5),
					uint8(cg + float64(b.G)*(1-ca) + 0.5),
					uint8(cb + float64(b.B)*(1-ca) + 0.5),
					255,
				})
				continue
			}
			if ca >= 0.5 {
				dst.SetNRGBA(x, y, ink(counts, n))
			}
		}
	}
}

// The press kit's colors. A sprite is drawn in these alone, which keeps it
// as sharp as the original at a small size.
var inks = [...]color.NRGBA{
	{255, 255, 255, 255},
	{7, 53, 174, 255},
	{255, 191, 0, 255},
}

// nearest returns the index of the ink nearest a color.
func nearest(r, g, b float64) int {
	best, dist := 0, math.Inf(1)
	for i, c := range inks {
		d := (r-float64(c.R))*(r-float64(c.R)) + (g-float64(c.G))*(g-float64(c.G)) + (b-float64(c.B))*(b-float64(c.B))
		if d < dist {
			best, dist = i, d
		}
	}
	return best
}

// ink picks a pixel's ink from how much of it each ink covers. The blue
// lines are thin against the white, so blue wins with a little over a
// quarter of the pixel, which keeps the lines whole.
func ink(counts [len(inks)]float64, n float64) color.NRGBA {
	all := counts[0] + counts[1] + counts[2]
	switch {
	case counts[1] >= all*blueShare:
		return inks[1]
	case counts[2] >= all*0.25:
		return inks[2]
	}
	return inks[0]
}

// turned returns the map from a cell of w×h back into src for a buri turned
// by angle degrees and scaled by s, standing centered on the cell's bottom.
func turned(src *image.NRGBA, angle, s float64, w, h int) affine {
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	cx, cy := float64(sw)/2, float64(sh)/2
	sin, cos := math.Sincos(angle * math.Pi / 180)
	fwd := affine{s * cos, -s * sin, 0, s * sin, s * cos, 0}
	minX, maxX, minY, maxY := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	for y := range sh {
		for x := range sw {
			if src.Pix[(y*sw+x)*4+3] < 128 {
				continue
			}
			for _, c := range [4][2]float64{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
				fx, fy := fwd.apply(float64(x)+c[0]-cx, float64(y)+c[1]-cy)
				minX, maxX, minY, maxY = min(minX, fx), max(maxX, fx), min(minY, fy), max(maxY, fy)
			}
		}
	}
	if maxX-minX > float64(w) || maxY-minY > float64(h) {
		log.Fatalf("a buri turned by %v is %.0f×%.0f, larger than its cell", angle, maxX-minX, maxY-minY)
	}
	tx := float64(w)/2 - (minX+maxX)/2
	ty := float64(h) - maxY
	// The inverse: back by t, turn back, scale back, and out from the center.
	return affine{
		cos / s, sin / s, -(cos*tx+sin*ty)/s + cx,
		-sin / s, cos / s, -(-sin*tx+cos*ty)/s + cy,
	}
}

func posesImage(buri *image.NRGBA) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, cellW*len(poses), cellH))
	for i, a := range poses {
		render(img, image.Rect(i*cellW, 0, (i+1)*cellW, cellH), buri, turned(buri, a, scale, cellW, cellH), nil)
	}
	outline(img)
	return img
}

// outline makes the pixels at the edge of the poses white, as the press
// kit's outline is: drawn small, the blue lines next to it would otherwise
// take it over, and the buri would be lost against the dark stages.
func outline(img *image.NRGBA) {
	b := img.Bounds()
	clear := func(x, y int) bool {
		return !image.Pt(x, y).In(b) || img.NRGBAAt(x, y).A == 0 || x%cellW == 0 && x > 0
	}
	var edge []image.Point
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			if img.NRGBAAt(x, y).A != 0 && (clear(x-1, y) || clear(x+1, y) || clear(x, y-1) || clear(x, y+1)) {
				edge = append(edge, image.Pt(x, y))
			}
		}
	}
	for _, p := range edge {
		img.SetNRGBA(p.X, p.Y, inks[0])
	}
}

// titleImage is the whole picture with its splashes, 80 pixels high.
func titleImage(buri *image.NRGBA) image.Image {
	const h = 80
	s := float64(h) / float64(buri.Bounds().Dy())
	w := int(math.Ceil(float64(buri.Bounds().Dx()) * s))
	img := image.NewNRGBA(image.Rect(0, 0, w, h))
	render(img, img.Bounds(), buri, affine{1 / s, 0, 0, 0, 1 / s, 0}, nil)
	return img
}

// waveStrip is the long low wave across a strip h high, over the sea far
// out and with the sea near the shore filling in under it. It is faded by
// haze toward the sea far out, so that the buri stands out in front.
func waveStrip(wave *image.NRGBA, h int, far color.NRGBA, haze float64) image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, stripWidth, h))
	sw, sh := wave.Bounds().Dx(), wave.Bounds().Dy()
	s := float64(stripWidth) / float64(sw)
	wh := int(float64(sh) * s)
	top := h - wh
	render(img, image.Rect(0, top, stripWidth, h), wave, affine{1 / s, 0, 0, 0, 1 / s, 0}, func(x, y int) color.NRGBA { return far })
	hazed(img, haze, func(x, y int) color.NRGBA { return far })
	for y := range top {
		for x := range stripWidth {
			img.SetNRGBA(x, y, far)
		}
	}
	// The picture's white outline along its bottom would be a line across the
	// sea; the sea near the shore, the wave's own blue, goes on under it
	// instead.
	near := mixc(inks[1], far, haze)
	for y := h - 2; y < h; y++ {
		for x := range stripWidth {
			img.SetNRGBA(x, y, near)
		}
	}
	return img
}

// hazed fades an image toward the colors behind it by t.
func hazed(img *image.NRGBA, t float64, bg func(x, y int) color.NRGBA) {
	b := img.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			img.SetNRGBA(x, y, mixc(img.NRGBAAt(x, y), bg(x, y), t))
		}
	}
}

// tri is a triangle wave of period p, from 0 to 1.
func tri(x, p float64) float64 {
	x = math.Mod(x, p)
	if x < 0 {
		x += p
	}
	if x < p/2 {
		return 2 * x / p
	}
	return 2 * (p - x) / p
}

func mixc(a, b color.NRGBA, t float64) color.NRGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t + 0.5) }
	return color.NRGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 255}
}

// beachMountains is the Tateyama range across the bay: snowy peaks over the
// sky, standing on the sea's horizon at the strip's bottom. Each peak is lit
// from the left; the range comes round every stripWidth columns.
func beachMountains() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, stripWidth, beachFarH))
	rock := color.NRGBA{98, 126, 168, 255}
	shade := color.NRGBA{72, 98, 140, 255}
	snow := color.NRGBA{240, 244, 252, 255}
	snowShade := color.NRGBA{186, 202, 230, 255}
	haze := color.NRGBA{156, 192, 226, 255}
	peaks := [...]struct{ x, h, slope float64 }{
		{14, 24, 0.7}, {40, 31, 0.8}, {58, 36, 0.9}, {78, 30, 0.8}, {104, 22, 0.6},
		{138, 27, 0.7}, {160, 34, 0.9}, {176, 37, 1.0}, {196, 29, 0.8}, {222, 21, 0.6},
	}
	for x := range stripWidth {
		// The highest peak over this column, looking round the strip's ends.
		top, lit := 0.0, true
		for _, p := range peaks {
			for _, wrap := range [3]float64{-stripWidth, 0, stripWidth} {
				d := float64(x) + 0.5 - (p.x + wrap)
				if h := p.h - math.Abs(d)*p.slope; h > top {
					top, lit = h, d < 0
				}
			}
		}
		// Snow on the upper part, with a ragged line.
		snowLine := 21 + float64(noise(x, 1)%4)
		for y := range beachFarH {
			alt := float64(beachFarH - y) // rows above the horizon
			c := beachSky.at(beachFarY + y)
			if alt <= top {
				switch {
				case alt > snowLine && lit:
					c = snow
				case alt > snowLine:
					c = snowShade
				case lit:
					c = rock
				default:
					c = shade
				}
				// Haze toward the foot.
				if alt < 12 {
					c = mixc(c, haze, (12-alt)/14)
				}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	return img
}

// noise is a small hash so that the images come out the same on every run.
func noise(x, y int) uint32 {
	h := uint32(x)*374761393 + uint32(y)*668265263
	h = (h ^ h>>13) * 1274126177
	return h ^ h>>16
}

// deepRocks is the floor of the deep bay far behind: rocks in two rows and
// kelp, fading into the dark water.
func deepRocks() image.Image {
	img := image.NewNRGBA(image.Rect(0, 0, stripWidth, deepFarH))
	far := color.NRGBA{30, 70, 120, 255}
	near := color.NRGBA{16, 44, 84, 255}
	nearLit := color.NRGBA{30, 64, 110, 255}
	kelp := color.NRGBA{30, 92, 90, 255}
	kelpLit := color.NRGBA{50, 124, 110, 255}
	for x := range stripWidth {
		fx := float64(x)
		farH := 32 + 22*tri(fx, 80) + 8*tri(fx+11, 30)
		nearH := 10 + 18*tri(fx+40, 120) + 8*tri(fx+3, 36) + 3*tri(fx, 10)
		for y := range deepFarH {
			alt := float64(deepFarH - y)
			c := deepSea.at(deepFarY + y)
			if alt <= farH {
				c = mixc(far, c, 0.35)
			}
			if alt <= nearH {
				c = near
				if alt > nearH-2 && noise(x, 0)%3 != 0 {
					c = nearLit
				}
				if noise(x, y)%29 == 0 {
					c = nearLit
				}
			}
			img.SetNRGBA(x, y, c)
		}
	}
	// Kelp standing up from the rocks, swaying with height.
	for _, k := range [...]struct{ x, h int }{{18, 52}, {26, 38}, {74, 62}, {128, 46}, {136, 58}, {190, 50}, {214, 34}} {
		for y := deepFarH - 1; y > deepFarH-k.h; y-- {
			alt := float64(deepFarH - y)
			x := k.x + int(math.Round(3*math.Sin(alt/9)))
			for dx := range 3 {
				c := kelp
				if dx == 0 {
					c = kelpLit
				}
				img.SetNRGBA((x+dx+stripWidth)%stripWidth, y, c)
			}
			// A leaf now and then.
			if k.h-int(alt) > 4 && int(alt)%11 == 5 {
				for i := 1; i < 5; i++ {
					img.SetNRGBA((x+2+i+stripWidth)%stripWidth, y-i/2, kelp)
				}
			}
		}
	}
	return img
}

// trim cuts off the white outline down the picture's flat left and right
// sides and along its bottom, where the press kit's picture ends: far out on
// the sea, the wave goes on past them.
func trim(src *image.NRGBA) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	white := func(x, y int) (bool, bool) {
		p := src.NRGBAAt(x, y)
		return p.A >= 128, p.A >= 128 && p.R > 200 && p.G > 200 && p.B > 200
	}
	// A side is outline while nearly all of what it covers is white.
	outlineCol := func(x int) bool {
		n, wn := 0, 0
		for y := range h {
			o, wh := white(x, y)
			if o {
				n++
			}
			if wh {
				wn++
			}
		}
		return n > 0 && wn*10 >= n*9
	}
	outlineRow := func(y int) bool {
		n, wn := 0, 0
		for x := range w {
			o, wh := white(x, y)
			if o {
				n++
			}
			if wh {
				wn++
			}
		}
		return n > 0 && wn*10 >= n*9
	}
	x0, x1, y1 := 0, w, h
	for x0 < w/4 && outlineCol(x0) {
		x0++
	}
	for x1 > w*3/4 && outlineCol(x1-1) {
		x1--
	}
	for y1 > h*3/4 && outlineRow(y1-1) {
		y1--
	}
	out := image.NewNRGBA(image.Rect(0, 0, x1-x0, y1))
	for y := range y1 {
		copy(out.Pix[y*out.Stride:], src.Pix[y*src.Stride+x0*4:y*src.Stride+x1*4])
	}
	return out
}

// bigWave is the great curling wave far out on the stormy sea, over the sky
// and standing on the horizon at the strip's bottom.
func bigWave(wave *image.NRGBA) image.Image {
	wave = trim(wave)
	img := image.NewNRGBA(image.Rect(0, 0, stripWidth, stormFarH))
	sw, sh := wave.Bounds().Dx(), wave.Bounds().Dy()
	s := float64(stormFarH) / float64(sh)
	w := int(float64(sw) * s)
	x0 := (stripWidth - w) / 2
	bg := func(x, y int) color.NRGBA { return stormSky.at(stormFarY + y) }
	for y := range stormFarH {
		for x := range stripWidth {
			img.SetNRGBA(x, y, bg(x, y))
		}
	}
	render(img, image.Rect(x0, 0, x0+w, stormFarH), wave, affine{1 / s, 0, 0, 0, 1 / s, 0}, bg)
	hazed(img, bigWaveHaze, bg)
	return img
}
