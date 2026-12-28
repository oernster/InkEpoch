package main

import (
	"testing"

	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/screens"

	"inkepoch"
	"inkepoch/internal/infrastructure/borders"
	"inkepoch/internal/infrastructure/packed"
	"inkepoch/internal/ui/paint"
	"inkepoch/internal/ui/shot"
)

// Every screen in both layouts over what is built in, each inspected against
// its mock-up before it was kept (FR-001 to FR-006, FR-011, FR-024).
func TestTheScreensMatchTheirGoldens(t *testing.T) {
	about, err := screens.NewAbout(inkepoch.Manifest, inkepoch.Logo)
	if err != nil {
		t.Fatal(err)
	}
	atlas, err := borders.Load()
	if err != nil {
		t.Fatal(err)
	}
	layers, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	// A plain picture stands for every old map's, so that packing one afresh
	// changes no golden; the pictures are looked at on their own.
	shots, err := shot.Draw(atlas, paint.Built{Layers: layers, Picture: commonkit.Picture, Log: &commonkit.Log{}}, about)
	if err != nil {
		t.Fatal(err)
	}
	commonkit.Goldens(t, shots)
}
