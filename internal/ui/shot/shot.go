// Package shot draws the atlas's screens as the tablet shows them, one of each
// in both layouts. They are the pictures in the README and on the project
// site, written by cmd/screenshot; they are also how a change to a screen is
// looked at.
package shot

import (
	"image"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/atlas/shots"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/paint"
)

// nowhere opens on a state and keeps none.
type nowhere struct{ application.State }

func (n nowhere) Read() (application.State, error) { return n.State, nil }
func (nowhere) Write(application.State) error      { return nil }

// The places and years shown.
var (
	rome   = geography.Place{Lon: 12.5, Lat: 41.9}
	mexico = geography.Place{Lon: -99.1, Lat: 19.4}
)

const (
	empire     = 117
	romeZoom   = 2
	revolution = 1914 // nothing is recorded in Mexico from 1913 to 1919
	firstEra   = 1
	secondEra  = 500
	sought     = "veni"
)

// Draw draws the screens over atlas and what is built in beside it.
func Draw(atlas *domain.Atlas, built paint.Built, about screens.About) ([]shots.Shot, error) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		return nil, err
	}
	var out []shots.Shot
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		p := paint.New(g, fonts, about, atlas, built)
		size := g.Single.Map.Size()
		open := func(st application.State) *application.Desk {
			return application.Open(atlas, built.Layers, nowhere{st}, built.Log)
		}
		d := open(application.State{})
		add := func(name string, img *image.RGBA) {
			out = append(out, shots.Shot{Name: "inkepoch-" + name + "-" + string(g.Layout) + ".png", Image: img})
		}
		alone := func(name string) { add(name, alone(p, d)) }
		alone("world")

		d.Go(empire)
		whole := domain.World.On(domain.WholeWorld, size.X, size.Y)
		x, y := whole.Pixel(rome)
		d.Tap(0, size, image.Pt(int(x), int(y)))
		for range romeZoom {
			d.Zoom(size, 1)
		}
		alone("place")
		history, _ := d.PlaceList()
		add("history", p.List(history, 0, "", screens.NoControl))
		note := d.Keep(size)
		add("bookmarks", p.List(d.BookmarkList(), 0, note, layout.NavBookmarks))

		d.World()
		d.Go(revolution)
		x, y = whole.Pixel(mexico)
		d.Tap(0, size, image.Pt(int(x), int(y)))
		alone("unrecorded")
		d.ShowBookmark(0)
		x, y = d.Maps(size)[0].Frame.Pixel(rome)
		d.Tap(0, size, image.Pt(int(x), int(y)))

		pair := func(name string) {
			img, _ := p.Maps(d.Maps(g.Pair[0].Map.Size()), layout.MapPage{}, d.Legend(), paint.Leads(d))
			add(name, img)
		}
		d.Go(firstEra)
		d.Compare(secondEra)
		pair("compare-card")
		d.Close()
		pair("compare")

		found, _ := d.FindList(sought)
		add("find", p.Find(sought, found, 0))
		add("pad", p.Pad(application.Pad{Title: application.YearTitle}.Typed("3").Typed("2"), layout.NavYear))
		drawer{p, open}.layered(add)
	}
	return out, nil
}
