package burippy

import (
	_ "embed"

	ebiten "github.com/sat0ken/ikaten"
)

// The pictures BURI JUMP made from the BuriKaigi 2027 press kit (see
// ../buri/assets/src), converted again here by go generate. They stay in
// flash; NewGame copies the two strips to RAM, as they are drawn every frame.
var (
	//go:embed assets/buri.ika
	buriData string
	//go:embed assets/title.ika
	titleData string
	//go:embed assets/beachfar.ika
	farData string
	//go:embed assets/beachnear.ika
	nearData string
)

// loadAssets returns the poses side by side, the title's buri, and the far
// and near strips.
func loadAssets() (poses, title, far, near *ebiten.Image) {
	load := func(data string) *ebiten.Image {
		img, err := ebiten.NewImageFromString(data)
		if err != nil {
			panic(err)
		}
		return img
	}
	return load(buriData), load(titleData), load(farData), load(nearData)
}
