#!/bin/sh
# Build the exact bounce game source with real Ebitengine. Only the API import
# adapter differs. Dependencies stay outside the firmware's main module.
set -eu
cd "$(dirname "$0")/.."
mkdir -p build/compat/bounce
cp games/bounce/game.go build/compat/bounce/game.go
cp compat/import_ebitengine.go.txt build/compat/bounce/import_ebitengine.go
cp compat/main.go.txt build/compat/main.go
cp compat/go.mod.txt build/compat/go.mod
cd build/compat
GOOS=js GOARCH=wasm go build -mod=mod -o ../bounce-ebitengine.wasm .
cmp bounce/game.go ../../games/bounce/game.go
# snake uses ebiten.X directly, so only its import paths are rewritten.
mkdir -p snake snakemain
sed -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
 -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' ../../games/snake/game.go > snake/game.go
cp ../../compat/snake_main.go.txt snakemain/main.go
GOOS=js GOARCH=wasm go build -mod=mod -o ../snake-ebitengine.wasm ./snakemain
# flappy also swaps its image loading and text adapter.
mkdir -p flappy/assets flappymain
sed -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
 -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' ../../games/flappy/game.go > flappy/game.go
cp ../../compat/flappy_platform.go.txt flappy/platform_ebitengine.go
cp ../../games/flappy/assets/*.png flappy/assets/
cp ../../compat/flappy_main.go.txt flappymain/main.go
GOOS=js GOARCH=wasm go build -mod=mod -o ../flappy-ebitengine.wasm ./flappymain
# blocks has several files; all but the platform adapter are shared.
rm -rf blocks blocksmain
mkdir -p blocks/assets blocksmain
for f in ../../games/blocks/*.go; do
 case "$f" in *platform_ikaten.go|*assets.go) continue;; esac
 sed -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "blocks/$(basename "$f")"
done
cp ../../compat/blocks_platform.go.txt blocks/platform_ebitengine.go
cp ../../games/blocks/assets/*.png blocks/assets/
cp ../../compat/blocks_main.go.txt blocksmain/main.go
GOOS=js GOARCH=wasm go build -mod=mod -o ../blocks-ebitengine.wasm ./blocksmain
# pixtext is the font that the games drawn for 240 by 240 share.
rm -rf pixtext
mkdir -p pixtext
for f in ../../games/pixtext/*.go; do
 case "$f" in *_test.go) continue;; esac
 sed -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' "$f" > "pixtext/$(basename "$f")"
done
# kart also has a course package and swaps its track loading.
rm -rf kart kartmain
mkdir -p kart/course kart/assets kartmain
for f in ../../games/kart/*.go ../../games/kart/course/*.go; do
 case "$f" in *platform_ikaten.go|*assets.go|*_test.go) continue;; esac
 out="kart/$(basename "$f")"
 case "$f" in */course/*) out="kart/course/$(basename "$f")";; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/kart/course"#"ikaten-compat/kart/course"#' \
  -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "$out"
done
cp ../../compat/kart_platform.go.txt kart/platform_ebitengine.go
cp ../../games/kart/assets/track.png kart/assets/
cp ../../compat/kart_main.go.txt kartmain/main.go
GOOS=js GOARCH=wasm go build -mod=mod -o ../kart-ebitengine.wasm ./kartmain
# tank also has a field package and swaps its asset loading.
rm -rf tank tankmain
mkdir -p tank/field tank/assets tankmain
for f in ../../games/tank/*.go ../../games/tank/field/*.go; do
 case "$f" in *platform_ikaten.go|*assets.go|*_test.go) continue;; esac
 out="tank/$(basename "$f")"
 case "$f" in */field/*) out="tank/field/$(basename "$f")";; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/tank/field"#"ikaten-compat/tank/field"#' \
  -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "$out"
done
cp ../../compat/tank_platform.go.txt tank/platform_ebitengine.go
cp ../../games/tank/assets/*.png tank/assets/
cp ../../compat/tank_main.go.txt tankmain/main.go
GOOS=js GOARCH=wasm go build -mod=mod -o ../tank-ebitengine.wasm ./tankmain
# uboat also swaps its asset loading.
rm -rf uboat uboatmain
mkdir -p uboat/assets uboatmain
for f in ../../games/uboat/*.go; do
 case "$f" in *platform_ikaten.go|*assets.go|*_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "uboat/$(basename "$f")"
done
cp ../../compat/uboat_platform.go.txt uboat/platform_ebitengine.go
cp ../../games/uboat/assets/*.png uboat/assets/
cp ../../compat/uboat_main.go.txt uboatmain/main.go
GOOS=js GOARCH=wasm go build -mod=mod -o ../uboat-ebitengine.wasm ./uboatmain
# shooter is written against the Ebitengine API only.
mkdir -p shooter shootermain
for f in ../../games/shooter/*.go; do
 case "$f" in *_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "shooter/$(basename "$f")"
done
cp ../../compat/shooter_main.go.txt shootermain/main.go
GOOS=js GOARCH=wasm go build -mod=mod -o ../shooter-ebitengine.wasm ./shootermain
# dungeon is written against the Ebitengine API only and uses pixtext.
rm -rf dungeon dungeonmain
mkdir -p dungeon dungeonmain
for f in ../../games/dungeon/*.go; do
 case "$f" in *_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "dungeon/$(basename "$f")"
done
cp ../../compat/dungeon_main.go.txt dungeonmain/main.go
GOOS=js GOARCH=wasm go build -mod=mod -o ../dungeon-ebitengine.wasm ./dungeonmain
# train is written against the Ebitengine API only and draws its images in
# code. Its main is written here.
rm -rf train trainmain
mkdir -p train trainmain
for f in ../../games/train/*.go; do
 case "$f" in *_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "train/$(basename "$f")"
done
cat > trainmain/main.go <<'EOF'
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"ikaten-compat/train"
)

func main() {
	ebiten.SetWindowSize(480, 480)
	ebiten.SetWindowTitle("ikaten train")
	if err := ebiten.RunGame(train.NewGame()); err != nil {
		log.Fatal(err)
	}
}
EOF
GOOS=js GOARCH=wasm go build -mod=mod -o ../train-ebitengine.wasm ./trainmain
# air, like train, draws its images in code. Its main is written here.
rm -rf air airmain
mkdir -p air airmain
for f in ../../games/air/*.go; do
 case "$f" in *_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "air/$(basename "$f")"
done
cat > airmain/main.go <<'EOF'
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"ikaten-compat/air"
)

func main() {
	ebiten.SetWindowSize(480, 480)
	ebiten.SetWindowTitle("ikaten air")
	if err := ebiten.RunGame(air.NewGame()); err != nil {
		log.Fatal(err)
	}
}
EOF
GOOS=js GOARCH=wasm go build -mod=mod -o ../air-ebitengine.wasm ./airmain
# fish, like train and air, draws its images in code. Its main is written here.
rm -rf fish fishmain
mkdir -p fish fishmain
for f in ../../games/fish/*.go; do
 case "$f" in *_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "fish/$(basename "$f")"
done
cat > fishmain/main.go <<'EOF'
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"ikaten-compat/fish"
)

func main() {
	ebiten.SetWindowSize(480, 480)
	ebiten.SetWindowTitle("ikaten fish")
	if err := ebiten.RunGame(fish.NewGame()); err != nil {
		log.Fatal(err)
	}
}
EOF
GOOS=js GOARCH=wasm go build -mod=mod -o ../fish-ebitengine.wasm ./fishmain
# bomb, like train, air and fish, draws its images in code. Its main is
# written here.
rm -rf bomb bombmain
mkdir -p bomb bombmain
for f in ../../games/bomb/*.go; do
 case "$f" in *_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "bomb/$(basename "$f")"
done
cat > bombmain/main.go <<'EOF'
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"ikaten-compat/bomb"
)

func main() {
	ebiten.SetWindowSize(480, 480)
	ebiten.SetWindowTitle("ikaten gopher bomb")
	if err := ebiten.RunGame(bomb.NewGame()); err != nil {
		log.Fatal(err)
	}
}
EOF
GOOS=js GOARCH=wasm go build -mod=mod -o ../bomb-ebitengine.wasm ./bombmain
# jump, like bomb, draws its images in code. Its main is written here.
rm -rf jump jumpmain
mkdir -p jump jumpmain
for f in ../../games/jump/*.go; do
 case "$f" in *_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "jump/$(basename "$f")"
done
cat > jumpmain/main.go <<'EOF'
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"ikaten-compat/jump"
)

func main() {
	ebiten.SetWindowSize(480, 480)
	ebiten.SetWindowTitle("ikaten gopher jump")
	if err := ebiten.RunGame(jump.NewGame()); err != nil {
		log.Fatal(err)
	}
}
EOF
GOOS=js GOARCH=wasm go build -mod=mod -o ../jump-ebitengine.wasm ./jumpmain
# buri is jump's code with the press kit's pictures, which it loads from the
# PNG files here instead of flash.
rm -rf buri burimain
mkdir -p buri/assets burimain
for f in ../../games/buri/*.go; do
 case "$f" in *platform_ikaten.go|*assets.go|*_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "buri/$(basename "$f")"
done
cp ../../games/buri/assets/*.png buri/assets/
cat > buri/platform_ebitengine.go <<'EOF'
package buri

import (
	"bytes"
	_ "embed"
	"image/png"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	//go:embed assets/buri.png
	buriPNG []byte
	//go:embed assets/title.png
	titlePNG []byte
	//go:embed assets/beachfar.png
	beachFarPNG []byte
	//go:embed assets/beachnear.png
	beachNearPNG []byte
	//go:embed assets/deepfar.png
	deepFarPNG []byte
	//go:embed assets/stormfar.png
	stormFarPNG []byte
	//go:embed assets/stormnear.png
	stormNearPNG []byte
)

func loadAssets() (poses, title *ebiten.Image, far, near [len(looks)]*ebiten.Image) {
	load := func(data []byte) *ebiten.Image {
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			panic(err)
		}
		return ebiten.NewImageFromImage(img)
	}
	far = [len(looks)]*ebiten.Image{load(beachFarPNG), load(deepFarPNG), load(stormFarPNG)}
	near = [len(looks)]*ebiten.Image{load(beachNearPNG), nil, load(stormNearPNG)}
	return load(buriPNG), load(titlePNG), far, near
}
EOF
cat > burimain/main.go <<'EOF'
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"ikaten-compat/buri"
)

func main() {
	ebiten.SetWindowSize(480, 480)
	ebiten.SetWindowTitle("ikaten buri jump")
	if err := ebiten.RunGame(buri.NewGame()); err != nil {
		log.Fatal(err)
	}
}
EOF
GOOS=js GOARCH=wasm go build -mod=mod -o ../buri-ebitengine.wasm ./burimain
# burippy draws buri's pictures, which it loads from buri's PNG files here.
rm -rf burippy burippymain
mkdir -p burippy/assets burippymain
for f in ../../games/burippy/*.go; do
 case "$f" in *platform_ikaten.go|*assets.go|*_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "burippy/$(basename "$f")"
done
for f in buri title beachfar beachnear; do cp "../../games/buri/assets/$f.png" burippy/assets/; done
cat > burippy/platform_ebitengine.go <<'EOF'
package burippy

import (
	"bytes"
	_ "embed"
	"image/png"

	"github.com/hajimehoshi/ebiten/v2"
)

var (
	//go:embed assets/buri.png
	buriPNG []byte
	//go:embed assets/title.png
	titlePNG []byte
	//go:embed assets/beachfar.png
	farPNG []byte
	//go:embed assets/beachnear.png
	nearPNG []byte
)

func loadAssets() (poses, title, far, near *ebiten.Image) {
	load := func(data []byte) *ebiten.Image {
		img, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			panic(err)
		}
		return ebiten.NewImageFromImage(img)
	}
	return load(buriPNG), load(titlePNG), load(farPNG), load(nearPNG)
}
EOF
cat > burippymain/main.go <<'EOF'
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"ikaten-compat/burippy"
)

func main() {
	ebiten.SetWindowSize(480, 480)
	ebiten.SetWindowTitle("ikaten burippy")
	if err := ebiten.RunGame(burippy.NewGame()); err != nil {
		log.Fatal(err)
	}
}
EOF
GOOS=js GOARCH=wasm go build -mod=mod -o ../burippy-ebitengine.wasm ./burippymain
# golf, like bomb, paints its course in code. Its main is written here.
rm -rf golf golfmain
mkdir -p golf golfmain
for f in ../../games/golf/*.go; do
 case "$f" in *_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "golf/$(basename "$f")"
done
cat > golfmain/main.go <<'EOF'
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"ikaten-compat/golf"
)

func main() {
	ebiten.SetWindowSize(480, 480)
	ebiten.SetWindowTitle("ikaten mini golf")
	if err := ebiten.RunGame(golf.NewGame()); err != nil {
		log.Fatal(err)
	}
}
EOF
GOOS=js GOARCH=wasm go build -mod=mod -o ../golf-ebitengine.wasm ./golfmain
# burinet draws the press kit's buri on its title, from buri's PNG file;
# the rest it paints in code.
rm -rf burinet burinetmain
mkdir -p burinet/assets burinetmain
for f in ../../games/burinet/*.go; do
 case "$f" in *platform_ikaten.go|*assets.go|*_test.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/pixtext"#"ikaten-compat/pixtext"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "burinet/$(basename "$f")"
done
cp ../../games/buri/assets/title.png burinet/assets/
cat > burinet/platform_ebitengine.go <<'EOF'
package burinet

import (
	"bytes"
	_ "embed"
	"image/png"

	"github.com/hajimehoshi/ebiten/v2"
)

//go:embed assets/title.png
var titlePNG []byte

func loadTitle() *ebiten.Image {
	img, err := png.Decode(bytes.NewReader(titlePNG))
	if err != nil {
		panic(err)
	}
	return ebiten.NewImageFromImage(img)
}
EOF
cat > burinetmain/main.go <<'EOF'
package main

import (
	"log"

	"github.com/hajimehoshi/ebiten/v2"
	"ikaten-compat/burinet"
)

func main() {
	ebiten.SetWindowSize(480, 480)
	ebiten.SetWindowTitle("ikaten buri net")
	if err := ebiten.RunGame(burinet.NewGame()); err != nil {
		log.Fatal(err)
	}
}
EOF
GOOS=js GOARCH=wasm go build -mod=mod -o ../burinet-ebitengine.wasm ./burinetmain
# all imports the games above from this module.
rm -rf all allmain
mkdir -p all allmain
for f in ../../games/all/*.go; do
 # The stack is cleared only for TinyGo on the ESP32s.
 case "$f" in *_test.go|*stack_xtensa.go) continue;; esac
 sed -e 's#"github.com/sat0ken/ikaten/games/\([a-z]*\)"#"ikaten-compat/\1"#' \
  -e 's#ebiten "github.com/sat0ken/ikaten"#"github.com/hajimehoshi/ebiten/v2"#' \
  -e 's#"github.com/sat0ken/ikaten/#"github.com/hajimehoshi/ebiten/v2/#' "$f" > "all/$(basename "$f")"
done
cp ../../compat/all_main.go.txt allmain/main.go
GOOS=js GOARCH=wasm go build -mod=mod -o ../all-ebitengine.wasm ./allmain
echo "Ebitengine compatibility build passed (bounce: shared game.go; snake, flappy, blocks, dungeon, shooter, kart, uboat, tank, train, air, fish, bomb, jump, buri, burippy, golf, burinet and all: import paths rewritten)"
