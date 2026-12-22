package buri

import (
	"image"
	"image/color"

	ebiten "github.com/sat0ken/ikaten"
)

// The buri's poses in buri.ika: each stands on the bottom of its cell,
// centered across it, and faces right. They match assets/gen.go.
const (
	cellW, cellH = 36, 34
	poseCount    = 6
	stripWidth   = 240
)

const (
	poseStand = iota
	poseStep  // and the next: two steps
	_
	poseRise
	poseFall
	poseDash
)

// Sprites are pixel art written as strings; '.' is transparent. They face
// right and are flipped for left.

// A crab walks and turns at walls and edges.
var crabArt = [2][]string{
	{
		"................",
		".kk..........kk.",
		"kRRk........kRRk",
		"kRrkk.k..k.kkrRk",
		".krrk.W..W.krrk.",
		"..kk.kKkkKk.kk..",
		"...kkRRRRRRkk...",
		"..kRRrrrrrrrrk..",
		".krrrRrrrrRrrrk.",
		".kXXrrrrrrrrXXk.",
		"..kkXXXXXXXXkk..",
		".k.k.k....k.k.k.",
	},
	{
		".kk..........kk.",
		"kRRk........kRRk",
		"kRrk........krRk",
		".krkk.k..k.kkrk.",
		"..krk.W..W.krk..",
		"...k.kKkkKk.k...",
		"...kkRRRRRRkk...",
		"..kRRrrrrrrrrk..",
		".krrrRrrrrRrrrk.",
		".kXXrrrrrrrrXXk.",
		"..kkXXXXXXXXkk..",
		"..k.k.k..k.k.k..",
	},
}

// A firefly squid swims in a wave, its mantle first, its arms glowing blue.
var squidArt = [2][]string{
	{
		"................",
		"..........kk....",
		"......kkkkPPkk..",
		"k.k.kkpPPPPbPPk.",
		".kbkpPWKPbPPPPPk",
		"kbbbpPKKPPPPbPPk",
		".kbkpppppbpppPk.",
		"k.k.kkpppppppk..",
		"......kkkkkkk...",
		"................",
		"................",
		"................",
	},
	{
		"................",
		"..........kk....",
		"......kkkkPPkk..",
		".k.kkkpPPPPbPPk.",
		"b.bkpPWKPbPPPPPk",
		".bbbpPKKPPPPbPPk",
		"b.bkpppppbpppPk.",
		".k.kkkpppppppk..",
		"......kkkkkkk...",
		"................",
		"................",
		"................",
	},
}

// A hermit crab walks; the spikes on its shell hurt a stomping buri.
var hermitArt = [2][]string{
	{
		"....v...v.......",
		"...kSk.kSk......",
		"v.kSSSkSSSk.....",
		"kSkSSSSSSSSk....",
		"kSSSssSSSssSk.kk",
		".kSssSSSssSSkkWk",
		".kSSSSssSSSSkkKk",
		"..kssssssssskRk.",
		"...kkkkkkkkkRRRk",
		"...krRkrRkrRrrk.",
		"...k.k.k.k.kkk..",
		"................",
	},
	{
		"....v...v.......",
		"...kSk.kSk......",
		"v.kSSSkSSSk.....",
		"kSkSSSSSSSSk....",
		"kSSSssSSSssSk.kk",
		".kSssSSSssSSkkWk",
		".kSSSSssSSSSkkKk",
		"..kssssssssskRRk",
		"...kkkkkkkkkkRRk",
		"...kRrkRrkRrkkk.",
		"....k.k.k.k.k...",
		"................",
	},
}

var squashArt = []string{
	"................",
	"................",
	"................",
	"................",
	"................",
	"................",
	"................",
	"................",
	"...kkkkkkkkkk...",
	".kkrrWKrrWKrrkk.",
	"kXXXXXXXXXXXXXXk",
	".kkkkkkkkkkkkkk.",
}

// A white shrimp, Toyama Bay's own, to collect.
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

var heartArt = [2][]string{
	{
		"..............",
		"..kkkk..kkkk..",
		".krRRrkkrrrrk.",
		".kRCRRrrrrrrk.",
		"krrRRrrrrrrrXk",
		".krrrrrrrrrXk.",
		"..krrrrrrrXk..",
		"...krrrrrXk...",
		"....krrrXk....",
		".....krXk.....",
		"......kk......",
		"..............",
	},
	{
		"..............",
		"..kkkk..kkkk..",
		".kggggkkggggk.",
		".kggggggggggk.",
		"kggggggggggggk",
		".kggggggggggk.",
		"..kggggggggk..",
		"...kggggggk...",
		"....kggggk....",
		".....kggk.....",
		"......kk......",
		"..............",
	},
}

// Sea urchins: their spines hurt.
var urchinArt = []string{
	"................",
	"................",
	"................",
	"................",
	"........v.......",
	"....v...k...v...",
	".....k..k..k....",
	"......k.k.k.....",
	"...v..kuuuk..v..",
	"....kkuUUuukk...",
	".v.kkuUuuuuukk.v",
	"....kuuuuuuuk...",
	"...kkuuuuuuukk..",
	"..v.kuuuuuuuk.v.",
	"....kkuuuuukk...",
	"...k.kkkkkkk.k..",
}

// A crest of foam stands on the stormy sea; the buri lands on it from
// above. It is drawn in the press kit's colors.
var foamArt = []string{
	"..bbb....bbbb...",
	".bwwwb..bwwwwb..",
	"bwwbwwbbwwbbwwb.",
	"bwwwbwwwwwwbwwwb",
	"bwwwwwwwwwwwwwwb",
	".bwwwwwwwwwwwwb.",
	"..bbllbbbbllbb..",
	"....bb....bb....",
	"................",
	"................",
	"................",
	"................",
	"................",
	"................",
	"................",
	"................",
}

var farCloudArt = []string{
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
	"................................",
}

// A bubble rises in the deep bay.
var bubbleArt = []string{
	".CCCC.",
	"CvCccC",
	"CCcccC",
	"CcccCC",
	"CcccCC",
	".CCCC.",
}

// The ground, the blocks and the crates are in letters that each stage
// colors: see look.
var groundTopArt = []string{
	"TUUTUUTUUTUUTUUT",
	"TTTTUTTTTTTTUTTT",
	"TTtTTTTTTtTTTTTT",
	"TTTTTTTtTTTTTTtT",
	"ETEtEETEtEETEtEE",
	"GtGEGGtGEGGtGEGG",
	"GEGGGGEGGGGEGGGG",
	"GGGGGGGGGGGGGHGG",
	"GGGHGGGGGGGGGggG",
	"GGGggGGGGGGGGGGG",
	"GGGGGGGGGGGGGGGG",
	"GGGGGGGGGGHGGGGG",
	"GGGGGGHGGGggGGGG",
	"GGGGGGggGGGGGGGG",
	"GGGGGGGGGGGGGGGG",
	"GGGGGGGGGGGGGGGG",
}

var groundArt = [2][]string{
	{
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGHGGG",
		"GGGGGGGHGGGGggGG",
		"GGGGGGGggGGGGHGG",
		"GGGGGGGGGGGGGggG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGHHGGGGGGG",
		"GGGGGGGgggGGGGGG",
		"GGGGGGGGGGGGGGGG",
	},
	{
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGHGGGGGGGG",
		"HGGGGGGggGHGGGGG",
		"ggHGGGGGGGggGGGG",
		"GGggGGGGGGGGGGGG",
		"GGGGGGGGGGHGGGGG",
		"GGGGGGGGGGggGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
		"GGGGGGGGGGGGGGGG",
	},
}

// A block of a breakwater.
var blockArt = []string{
	"IIIIIIIIIIIIIIII",
	"IIIIIIIIIIIIIIIj",
	"IJJJJJJJJJJJJJJj",
	"IJJjJJJJJJJJjJJj",
	"IJJJJJJJJJJJJJJj",
	"IJJJJJJJJJJJJJJj",
	"IJJJJJJIJJJJJJJj",
	"IJJJJJJJJJJJJJJj",
	"IJJJJJJJJJJjJJJj",
	"IJJJIJJJJJJJJJJj",
	"IJJJJJJJJJJJJJJj",
	"IJJJJJJJJJJJIJJj",
	"IJJjJJJJJJJJjJJj",
	"IJJJJJJJJJJJJJJj",
	"IJJJJJJJJJJJJJJj",
	"Ijjjjjjjjjjjjjjj",
}

// A fish crate, which the dash breaks.
var crateArt = []string{
	"ZZZZZZZZZZZZZZZZ",
	"ZzzzzzzzzzzzzzzZ",
	"ZQzQQQQQQQQQQzQZ",
	"ZQQQQQQQQQQQQQqZ",
	"ZqqqqqqqqqqqqqqZ",
	"ZZZZZZZZZZZZZZZZ",
	"ZzzzzzzzzzzzzzzZ",
	"ZQQQQQQQQQQQQQQZ",
	"ZQQQQQQQQQQQQQqZ",
	"ZqqqqqqqqqqqqqqZ",
	"ZZZZZZZZZZZZZZZZ",
	"ZzzzzzzzzzzzzzzZ",
	"ZQzQQQQQQQQQQzQZ",
	"ZQQQQQQQQQQQQQqZ",
	"ZqqqqqqqqqqqqqqZ",
	"ZZZZZZZZZZZZZZZZ",
}

var palette = map[byte]color.RGBA{
	'k': {30, 24, 36, 255},
	'K': {20, 20, 24, 255},
	'W': {250, 250, 250, 255},
	'r': {214, 70, 52, 255},
	'R': {255, 140, 110, 255},
	'X': {150, 40, 40, 255},
	'C': {220, 252, 255, 255},
	'c': {150, 214, 244, 255},
	'p': {150, 64, 104, 255},
	'P': {204, 118, 150, 255},
	'b': {90, 210, 255, 255},
	'S': {212, 202, 224, 255},
	's': {146, 130, 166, 255},
	'v': {246, 242, 252, 255},
	'V': {200, 214, 232, 255},
	'm': {255, 244, 240, 255},
	'n': {250, 186, 186, 255},
	'N': {214, 120, 130, 255},
	'Y': {255, 250, 210, 255},
	'u': {84, 34, 96, 255},
	'U': {170, 110, 190, 255},
	'g': {80, 80, 96, 255},
}

// The foam is in the press kit's blue and white.
var foamPalette = map[byte]color.RGBA{
	'b': {7, 53, 174, 255},
	'w': {255, 255, 255, 255},
	'l': {120, 160, 230, 255},
}

// A gradient is drawn in bands of rows of one color each, so that the
// backdrop strips can have the same colors baked in behind their pictures.
// assets/gen.go has the same.
type gradient struct {
	top, bottom color.RGBA
	height      int // rows from the top of the screen
	band        int // rows of one color
}

func (g *gradient) at(y int) color.RGBA {
	n := (g.height + g.band - 1) / g.band
	b := min(y/g.band, n-1)
	return color.RGBA{step(g.top.R, g.bottom.R, b, n-1), step(g.top.G, g.bottom.G, b, n-1), step(g.top.B, g.bottom.B, b, n-1), 255}
}

// step is b steps of n from x to y. A closure in at would make TinyGo put
// its variables on the heap on every call.
func step(x, y uint8, b, n int) uint8 { return uint8(int(x) + (int(y)-int(x))*b/n) }

// A layer is where a backdrop strip stands on the screen, and how many
// times slower than the ground it scrolls.
type layer struct{ y, h, div int }

// Each stage colors its sky or water, the sea, and its tiles. The backdrop
// from the top: the gradient down to far; the far strip; then either the mid
// color, the near strip and the low color, or, with no near strip, the
// gradient again. The tiles' letters are, in order: groundLetters for the
// top of the ground, its shade and light, the edge under it, the ground and
// its dark and light spots; blockLetters for a block, its light and its
// shade; crateLetters for a crate, its shade, its gaps and its light.
type look struct {
	sky       gradient
	far, near layer
	mid, low  color.RGBA
	clouds    bool // clouds drift far behind
	bubbles   bool // bubbles rise
	ground    [7]color.RGBA
	block     [3]color.RGBA
	crate     [4]color.RGBA
}

const (
	groundLetters = "TtUEGgH"
	blockLetters  = "JIj"
	crateLetters  = "QqZz"
)

var looks = [3]look{
	{ // Himi beach, with the Tateyama range across the bay
		sky:    gradient{color.RGBA{84, 150, 228, 255}, color.RGBA{200, 228, 250, 255}, 112, 4},
		far:    layer{72, 40, 8},
		near:   layer{132, 60, 2},
		mid:    color.RGBA{120, 184, 230, 255},
		low:    color.RGBA{52, 105, 196, 255},
		clouds: true,
		ground: [7]color.RGBA{{238, 216, 166, 255}, {206, 180, 132, 255}, {252, 240, 208, 255}, {150, 116, 76, 255}, {222, 194, 144, 255}, {196, 166, 118, 255}, {240, 220, 178, 255}},
		block:  [3]color.RGBA{{170, 174, 180, 255}, {210, 214, 220, 255}, {110, 114, 124, 255}},
		crate:  [4]color.RGBA{{226, 186, 120, 255}, {184, 140, 80, 255}, {110, 76, 40, 255}, {246, 216, 160, 255}},
	},
	{ // the deep bay
		sky:     gradient{color.RGBA{22, 58, 112, 255}, color.RGBA{6, 18, 48, 255}, 240, 8},
		far:     layer{120, 72, 4},
		bubbles: true,
		ground:  [7]color.RGBA{{214, 96, 130, 255}, {160, 64, 100, 255}, {250, 158, 178, 255}, {20, 30, 52, 255}, {58, 78, 110, 255}, {40, 56, 84, 255}, {82, 106, 140, 255}},
		block:   [3]color.RGBA{{110, 120, 150, 255}, {150, 160, 190, 255}, {60, 70, 100, 255}},
		crate:   [4]color.RGBA{{150, 120, 80, 255}, {110, 86, 56, 255}, {60, 44, 30, 255}, {176, 148, 104, 255}},
	},
	{ // the stormy sea, with the great wave far out
		sky:    gradient{color.RGBA{58, 66, 90, 255}, color.RGBA{150, 160, 178, 255}, 152, 4},
		far:    layer{80, 72, 6},
		near:   layer{180, 60, 2},
		mid:    color.RGBA{70, 98, 128, 255},
		low:    color.RGBA{26, 67, 160, 255},
		ground: [7]color.RGBA{{60, 140, 90, 255}, {40, 100, 64, 255}, {120, 196, 128, 255}, {36, 38, 46, 255}, {84, 88, 100, 255}, {60, 64, 76, 255}, {112, 118, 130, 255}},
		block:  [3]color.RGBA{{150, 154, 160, 255}, {190, 194, 200, 255}, {96, 100, 110, 255}},
		crate:  [4]color.RGBA{{210, 170, 106, 255}, {170, 128, 72, 255}, {100, 70, 38, 255}, {236, 204, 150, 255}},
	},
}

// sprites holds a game's images. A Game makes them in NewGame and drops them
// with it, so that the launcher keeps only the running game's in RAM.
type sprites struct {
	buri             [poseCount]*ebiten.Image
	title            *ebiten.Image // in flash: drawn on the title and at the end only
	crab, hermit     [2]*ebiten.Image
	squid, shrimp    [2]*ebiten.Image
	heart            [2]*ebiten.Image // full and empty
	squash           *ebiten.Image
	urchin, foam     *ebiten.Image
	farCloud, bubble *ebiten.Image
	paints           *paints

	// Each stage's backdrop strips, in flash; the stage being played has
	// them copied to RAM in its backdrop.
	far, near [len(looks)]*ebiten.Image
}

func sprite(rows []string, pal map[byte]color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(len(rows[0]), len(rows))
	solidArt(img, rows)
	for y, row := range rows {
		for x := range len(row) {
			if c, ok := pal[row[x]]; ok {
				img.Set(x, y, c)
			}
		}
	}
	return img
}

// tileSprite draws a tile in a stage's colors: each letter of letters takes
// the color at the same place in colors.
func tileSprite(rows []string, letters string, colors []color.RGBA) *ebiten.Image {
	img := ebiten.NewImage(len(rows[0]), len(rows))
	solidArt(img, rows)
	for y, row := range rows {
		for x := range len(row) {
			for i := range len(letters) {
				if row[x] == letters[i] {
					img.Set(x, y, colors[i])
				}
			}
		}
	}
	return img
}

func newSprites() *sprites {
	a := &sprites{paints: newPaints()}
	poses, title, far, near := loadAssets()
	// The poses stay in flash: in RAM they would take 15 KB, which the
	// launcher cannot spare, for little time saved on a small sprite.
	for i := range a.buri {
		a.buri[i] = poses.SubImage(image.Rect(i*cellW, 0, (i+1)*cellW, cellH)).(*ebiten.Image)
	}
	a.title = title
	for f := range 2 {
		a.crab[f] = sprite(crabArt[f], palette)
		a.hermit[f] = sprite(hermitArt[f], palette)
		a.squid[f] = sprite(squidArt[f], palette)
		a.shrimp[f] = sprite(shrimpArt[f], palette)
		a.heart[f] = sprite(heartArt[f], palette)
	}
	a.squash = sprite(squashArt, palette)
	a.urchin = sprite(urchinArt, palette)
	a.foam = sprite(foamArt, foamPalette)
	a.farCloud = sprite(farCloudArt, palette)
	a.bubble = sprite(bubbleArt, palette)
	a.far, a.near = far, near
	return a
}

// solidArt fills an image whose art has no transparent pixel before it is
// drawn: filling marks the image opaque, and an opaque image is copied
// faster, without looking at its mask.
func solidArt(img *ebiten.Image, rows []string) {
	for _, row := range rows {
		for i := range len(row) {
			if row[i] == '.' {
				return
			}
		}
	}
	img.Fill(color.RGBA{0, 0, 0, 255})
}
