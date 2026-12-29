package fit

import (
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/screens"

	"inkepoch"
	"inkepoch/internal/application"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/paint"
)

// FR-033: what About says of the app and its sources ends above Back, with a blank strip between them.
func TestAboutEndsAboveBack(t *testing.T) {
	info, err := screens.NewInfo(screens.Files{
		Manifest: inkepoch.Manifest, Logo: inkepoch.Logo, Subtitle: application.Subtitle, Version: inkepoch.Version,
		Licence: inkepoch.Licence, Address: inkepoch.LicenceAddress, Credits: paint.Credits,
	})
	if err != nil {
		t.Fatal(err)
	}
	atlaskit.Over(t, 1, func(f atlaskit.Fit, l surface.Layout, _ int) {
		g := layout.For(l)
		f.AboutDrawn(paint.New(g, f.Fonts, info.About, nil, paint.Built{}).About(info.About), g.AboutBack, info.About)
	})
}
