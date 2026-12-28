// Command screenshot draws the atlas's screens on a computer, for the pictures
// in the README and on the project site:
//
//	go run ./cmd/screenshot -out docs
//
// The folder must exist.
package main

import (
	"fmt"
	"log"

	"remarkablepro-common/infrastructure/pngfile"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/screens"

	"inkepoch"
	"inkepoch/internal/infrastructure/borders"
	"inkepoch/internal/infrastructure/packed"
	"inkepoch/internal/ui/paint"
	"inkepoch/internal/ui/shot"
)

func main() { pngfile.Command(draw) }

// draw draws every screen over what is built in.
func draw() ([]shots.Shot, error) {
	about, err := screens.NewAbout(inkepoch.Manifest, inkepoch.Logo)
	if err != nil {
		return nil, fmt.Errorf("about: %w", err)
	}
	atlas, err := borders.Load()
	if err != nil {
		return nil, err
	}
	layers, err := packed.Load()
	if err != nil {
		return nil, err
	}
	return shot.Draw(atlas, paint.Built{Layers: layers, Picture: packed.Picture, Log: log.Default()}, about)
}
