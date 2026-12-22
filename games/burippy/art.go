package burippy

import (
	"image"
	"image/color"

	ebiten "github.com/sat0ken/ikaten"
)

// The buri's poses in buri.ika, made by ../buri/assets/gen.go: each stands
// on the bottom of its cell, centered across it, and faces right.
const (
	cellW, cellH = 36, 34
	poseCount    = 6
	stripWidth   = 240
	shrimpSize   = 12
)

// tilt lists the poses from the most nose up to the most nose down: the
// press kit's leaping buri turned 14, 42, 50, 58, 70 and 92 degrees. Its
// speed picks one, so that it noses up as it leaps and down as it drops.
var tilt = [poseCount]int{3, 1, 0, 2, 5, 4}

// The backdrop, from the top: the sky's gradient, the Tateyama range across
// the bay, the sea far out, and the waves. The strips are BURI JUMP's for
// Himi beach, with its sky baked in behind them, set lower down: the sky is
// drawn as at skyShift rows higher, so that the colors meet.
const (
	farY, farH   = 112, 40
	nearY, nearH = 180, 60
	skyShift     = 40 // BURI JUMP has the far strip at 72
)

var (
	skyGradient = gradient{color.RGBA{84, 150, 228, 255}, color.RGBA{200, 228, 250, 255}, 112, 4}
	seaFar      = color.RGBA{120, 184, 230, 255} // between the range and the waves
)

// A gradient is drawn in bands of rows of one color each, as in BURI JUMP,
// whose assets/gen.go baked the same colors into the far strip.
type gradient struct {
	top, bottom color.RGBA
	height      int // rows from the top of the screen
	band        int // rows of one color
}

func (g *gradient) at(y int) color.RGBA {
	n := (g.height + g.band - 1) / g.band
	b := min(max(y, 0)/g.band, n-1)
	return color.RGBA{step(g.top.R, g.bottom.R, b, n-1), step(g.top.G, g.bottom.G, b, n-1), step(g.top.B, g.bottom.B, b, n-1), 255}
}

// step is b steps of n from x to y. A closure in at would make TinyGo put
// its variables on the heap on every call.
func step(x, y uint8, b, n int) uint8 { return uint8(int(x) + (int(y)-int(x))*b/n) }

// A white shrimp, Toyama Bay's own, drifting in an opening.
var shrimpArt = [2][]string{
	{
		"..N.........",
		"...N........",
		"..nnnnN.....",
		".nKmmmmnN...",
		"nmmmmmmmmnN.",
		".nnmmnmmmmnN",
		"...NnnnmmmnN",
		"......Nnmmn.",
		".....NnmmnN.",
		"....NnnmnN..",
		"....NNnnN...",
		"......NN....",
	},
	{
		"..N.........",
		"...N........",
		"..nnnnN.....",
		".nKmmmYmN...",
		"nmmmmYYYmnN.",
		".nnmmnYmmmnN",
		"...NnnnmmmnN",
		"......Nnmmn.",
		".....NnmmnN.",
		"....NnnmnN..",
		"...NNNnnN...",
		".....NN.....",
	},
}

var cloudArt = []string{
	"...............vvvvvv...........",
	".............vvvvvvvvvv.........",
	"............vvvvvvvvvvvv........",
	"......vvvvvvvvvvvvvvvvvvv.......",
	"....vvvvvvvvvvvvvvvvvvvvvv......",
	"...vvvvvvvvvvvvvvvvvvvvvvvvv....",
	"..vvvvvvvvvvvvvvvvvvvvvvvvvvvv..",
	"..vvvvvvvvvvvvvvvvvvvvvvvvvvvvv.",
	"..vvvvvvvvvvvvvvvvvvvvvvvvvvvvv.",
	"..vvvvvvvvvvvvvvvvvvvvvvvvvvvvv.",
	"..vvvvvvvvvvvvvvvvvvvvvvvvvvvvv.",
	"...VVVVVVVVVVVVVVVVVVVVVVVVVVV..",
	"......VVVVVVVVVVVVVVVVVVVVVV....",
}

var palette = map[byte]color.RGBA{
	'K': {20, 20, 24, 255},
	'm': {255, 244, 240, 255},
	'n': {250, 186, 186, 255},
	'N': {214, 120, 130, 255},
	'Y': {255, 250, 210, 255},
	'v': {246, 242, 252, 255},
	'V': {200, 214, 232, 255},
}

// The set nets of Himi, which catch buri in winter: a mesh of rope between
// two posts, and a line of floats along the edge of the opening.
var (
	postDark  = color.RGBA{86, 56, 36, 255}
	postLight = color.RGBA{150, 104, 62, 255}
	rope      = color.RGBA{34, 44, 76, 255}
	knot      = color.RGBA{98, 112, 150, 255}
	floatRed  = color.RGBA{236, 96, 40, 255}
	floatLit  = color.RGBA{255, 190, 120, 255}
	floatDark = color.RGBA{150, 50, 24, 255}
	lineColor = color.RGBA{230, 222, 196, 255}
)

const (
	meshH = 16 // a mesh tile's height; nets are drawn in these
	capH  = 10 // the floats along an opening
	postW = 3
	cell  = 8 // the mesh's diamonds
)

// meshTile draws a stretch of net: the two posts, and between them rope in
// diamonds with a knot where two ropes cross. The holes are transparent.
func meshTile() *ebiten.Image {
	img := ebiten.NewImage(netW, meshH)
	for y := range meshH {
		for x := range netW {
			switch {
			case x < postW || x >= netW-postW:
				c := postDark
				if x == 1 || x == netW-2 {
					c = postLight
				}
				img.Set(x, y, c)
			case (x+y)%cell == 0 && (x-y+meshH)%cell == 0:
				img.Set(x, y, knot)
			case (x+y)%cell == 0 || (x-y+meshH)%cell == 0:
				img.Set(x, y, rope)
			}
		}
	}
	return img
}

// capTile draws three floats on a line across the net.
func capTile() *ebiten.Image {
	img := ebiten.NewImage(netW, capH)
	for x := range netW {
		img.Set(x, capH/2, lineColor)
	}
	for _, cx := range [...]int{5, 16, 27} {
		for y := range capH {
			for x := cx - 5; x <= cx+5; x++ {
				dx, dy := 2*(x-cx), 2*y-(capH-1)
				d := dx*dx + dy*dy
				switch {
				case d > 100:
				case d > 64:
					img.Set(x, y, floatDark)
				case dx < -2 && dy < -2:
					img.Set(x, y, floatLit)
				case dx+dy > 6:
					img.Set(x, y, floatDark)
				default:
					img.Set(x, y, floatRed)
				}
			}
		}
	}
	return img
}

// sprites holds a game's images. A Game makes them in NewGame and drops them
// with it, so that the launcher keeps only the running game's in RAM.
type sprites struct {
	buri         [poseCount]*ebiten.Image // in flash
	title        *ebiten.Image            // in flash
	far, near    *ebiten.Image            // in flash; the backdrop copies them
	mesh, floats *ebiten.Image
	shrimp       [2]*ebiten.Image
	cloud        *ebiten.Image
	paints       *paints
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

func newSprites() *sprites {
	a := &sprites{paints: newPaints()}
	poses, title, far, near := loadAssets()
	for i := range a.buri {
		a.buri[i] = poses.SubImage(image.Rect(i*cellW, 0, (i+1)*cellW, cellH)).(*ebiten.Image)
	}
	a.title, a.far, a.near = title, far, near
	a.mesh, a.floats = meshTile(), capTile()
	for f := range 2 {
		a.shrimp[f] = sprite(shrimpArt[f], palette)
	}
	a.cloud = sprite(cloudArt, palette)
	return a
}
