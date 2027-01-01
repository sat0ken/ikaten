package burinet

import (
	_ "embed"

	ebiten "github.com/sat0ken/ikaten"
)

// The press kit's buri, leaping, as BURI JUMP made it (see
// ../buri/assets/src), converted again here by go generate. It stays in
// flash.
//
//go:embed assets/title.ika
var titleData string

func loadTitle() *ebiten.Image {
	img, err := ebiten.NewImageFromString(titleData)
	if err != nil {
		panic(err)
	}
	return img
}
