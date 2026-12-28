// Package packed is what is built into the atlas besides its borders: the
// cities with their figures, the roads, the voyages and the old maps with
// their pictures. cmd/packlayers makes the first two from their published
// sources; cmd/packpages holds the rest to theirs and makes the pictures.
package packed

import (
	"embed"
	"errors"
	"image"
	"io/fs"

	"remarkablepro-common/infrastructure/packing"
	"remarkablepro-common/infrastructure/photographs"

	"inkepoch/internal/domain"
)

//go:embed data
var data embed.FS

// The files within the data.
const (
	folder       = "data"
	CitiesFile   = "cities.bin"
	RoadsFile    = "roads.bin"
	VoyagesFile  = "voyages.json"
	OldMapsFile  = "oldmaps.json"
	Photographs  = "photographs"
	photographed = folder + "/" + Photographs
)

// ErrData is data that the atlas cannot use: a build defect, since it is part
// of the binary.
var ErrData = errors.New("the data built in")

// Pages are the voyages and the old maps, which are kept by hand.
type Pages struct {
	Voyages []domain.Voyage
	OldMaps []domain.OldMap
}

// LoadPages reads the pages built in.
func LoadPages() (Pages, error) {
	in, err := fs.Sub(data, folder)
	if err != nil {
		return Pages{}, err
	}
	return ReadPages(in)
}

// ReadPages reads the pages in a folder.
func ReadPages(in fs.FS) (p Pages, err error) {
	err = errors.Join(packing.List(in, VoyagesFile, &p.Voyages, ErrData), packing.List(in, OldMapsFile, &p.OldMaps, ErrData))
	return p, err
}

// Load is all that is built in.
func Load() (*domain.Layers, error) {
	pages, err := LoadPages()
	if err != nil {
		return nil, err
	}
	l := domain.Layers{Voyages: pages.Voyages, OldMaps: pages.OldMaps}
	raw, err := data.ReadFile(folder + "/" + CitiesFile)
	if err != nil {
		return nil, err
	}
	if l.Cities, err = DecodeCities(raw); err != nil {
		return nil, err
	}
	if raw, err = data.ReadFile(folder + "/" + RoadsFile); err != nil {
		return nil, err
	}
	if l.Roads, err = DecodeRoads(raw); err != nil {
		return nil, err
	}
	return domain.NewLayers(l), nil
}

// Picture is the picture built in of the old map with a key, the small one for
// the list of them all.
func Picture(key string, small bool) (image.Image, error) {
	in, err := fs.Sub(data, photographed)
	if err != nil {
		return nil, err
	}
	return photographs.Read(in, key, small)
}
