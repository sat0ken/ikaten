package buri

import (
	_ "embed"

	ebiten "github.com/sat0ken/ikaten"
)

// The pictures made from the BuriKaigi 2027 press kit (see assets/src) stay
// in flash; NewGame copies the buri's poses to RAM, and each stage copies its
// backdrop strips there, since they are drawn every frame.
var (
	//go:embed assets/buri.ika
	buriData string
	//go:embed assets/title.ika
	titleData string
	//go:embed assets/beachfar.ika
	beachFarData string
	//go:embed assets/beachnear.ika
	beachNearData string
	//go:embed assets/deepfar.ika
	deepFarData string
	//go:embed assets/stormfar.ika
	stormFarData string
	//go:embed assets/stormnear.ika
	stormNearData string
)

// loadAssets returns the poses side by side, the title's buri, and each
// stage's far and near strips; the deep bay has no near strip.
func loadAssets() (poses, title *ebiten.Image, far, near [len(looks)]*ebiten.Image) {
	load := func(data string) *ebiten.Image {
		img, err := ebiten.NewImageFromString(data)
		if err != nil {
			panic(err)
		}
		return img
	}
	far = [len(looks)]*ebiten.Image{load(beachFarData), load(deepFarData), load(stormFarData)}
	near = [len(looks)]*ebiten.Image{load(beachNearData), nil, load(stormNearData)}
	return load(buriData), load(titleData), far, near
}
