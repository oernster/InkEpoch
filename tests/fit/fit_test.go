// Package fit draws every page of all that is built in, in both layouts. It
// holds each to showing its words whole (NFR-FIT-001).
package fit

import (
	"fmt"
	"image"
	"sync"
	"testing"

	"remarkablepro-common/domain/text"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/infrastructure/borders"
	"inkepoch/internal/infrastructure/packed"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/paint"
)

// nowhere keeps no state.
type nowhere struct{}

func (nowhere) Read() (application.State, error) { return application.State{}, nil }
func (nowhere) Write(application.State) error    { return nil }

// all is what is built in, read once.
var all = sync.OnceValues(func() (b struct {
	atlas  *domain.Atlas
	layers *domain.Layers
}, err error) {
	if b.atlas, err = borders.Load(); err != nil {
		return b, err
	}
	b.layers, err = packed.Load()
	return b, err
})

// fit is a painter in one layout with a desk of its own.
type fit struct {
	*testing.T
	g layout.Geometry
	p *paint.Painter
	d *application.Desk
	c canvas.Canvas // to measure on
}

// over runs test in both layouts, each in so many parts side by side.
func over(t *testing.T, parts int, test func(f fit, part int)) {
	t.Parallel()
	b, err := all()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range []layout.Geometry{layout.Landscape, layout.Portrait} {
		for part := range parts {
			t.Run(fmt.Sprintf("%s-%d", g.Layout, part), func(t *testing.T) {
				t.Parallel()
				fonts, err := canvas.NewFonts() // a set serves one hand at a time
				if err != nil {
					t.Fatal(err)
				}
				log := &commonkit.Log{}
				p := paint.New(g, fonts, screens.About{}, b.atlas, paint.Built{Layers: b.layers, Picture: packed.Picture, Log: log})
				test(fit{t, g, p, application.Open(b.atlas, b.layers, nowhere{}, log), canvas.New(fonts, 1, 1)}, part)
			})
		}
	}
}

// whole holds a page to showing its words whole, framing nothing that is not
// there and having no two places a tap could mean but the numbers of a
// voyage's map.
func (f fit) whole(what string, d paint.Drawn) {
	f.Helper()
	for _, words := range d.Cut {
		f.Errorf("%s: %q is cut", what, words)
	}
	for _, r := range atlaskit.EmptyBoxes(d.Frame) {
		f.Errorf("%s: the box at %v is empty", what, r)
	}
	for i, a := range d.Spots {
		if !a.Box.In(d.Frame.Rect) {
			f.Errorf("%s: a spot at %v is off the page", what, a.Box)
		}
		for _, b := range d.Spots[:i] {
			if a.Box.Overlaps(b.Box) {
				f.Errorf("%s: spots at %v and %v overlap", what, a.Box, b.Box)
			}
		}
	}
}

// line holds words to a line of room at px.
func (f fit) line(what, words string, room, px int, bold bool) {
	f.Helper()
	if text.FitWords(words, f.c.Fits(room, px, bold)) != words {
		f.Errorf("%s: %q is cut", what, words)
	}
}

// FR-049 to FR-051: every page of every city's figures.
func TestEveryCitysFigures(t *testing.T) {
	const parts = 12
	over(t, parts, func(f fit, part int) {
		for i := part; i < len(f.d.Layers.Cities); i += parts {
			f.d.ShowCity(i)
			figures := f.d.Figures()
			for page := range f.p.FiguresPages(len(figures.Rows)) {
				f.whole(fmt.Sprintf("%s, page %d", figures.Title, page+1), f.p.Figures(figures, page, ""))
			}
		}
	})
}

// FR-047, FR-048: every card a city can have: in each year of its figures, once
// they are old and once there is none. FR-052: its row in the search.
func TestEveryCitysCard(t *testing.T) {
	over(t, 1, func(f fit, _ int) {
		card := f.g.Page(1, layout.CityCard).CardParts()
		const words = 116 // where a row's words begin
		for i, c := range f.d.Layers.Cities {
			room := f.g.Found[0].Dx() - words
			f.line("the search", paint.Listed(f.c, c.Article, room), room, layout.NameLeast, true)
			f.d.ShowCity(i)
			f.line("the card", c.Name, card.NameRight-card.Name.X, layout.TitlePx, true)
			for _, known := range c.Figures {
				for _, later := range []domain.Year{0, domain.Fresh + 1, domain.Old + 1} {
					y := known.Year + later
					if !y.Held() {
						continue
					}
					f.d.Go(y)
					says := f.d.Maps(image.Pt(1, 1))[0].Card
					f.line(c.Name, says.Under, card.UnderRight-card.Under.X, layout.ReadPx, false)
					f.line(c.Name, says.Says, card.UnderRight-card.Says.X, layout.KeyPx, false)
				}
			}
		}
	})
}

// FR-058 to FR-062: the list of voyages and every stop of each.
func TestEveryStop(t *testing.T) {
	const parts = 9
	over(t, parts, func(f fit, part int) {
		if part == 0 {
			f.whole("the voyages", f.p.Voyages(f.d.VoyageRows()))
		}
		for i := part; i < len(f.d.Layers.Voyages); i += parts {
			for s := range f.d.Layers.Voyages[i].Stops {
				j := f.d.Journey(i, s)
				f.whole(j.Title+", "+j.Heading, f.p.Voyage(j, ""))
			}
		}
	})
}

// FR-063 to FR-067: every page of the list of old maps, every old map and the
// closer look at each, by each thing that can be said of its copy.
func TestEveryOldMap(t *testing.T) {
	const parts = 8
	over(t, parts, func(f fit, part int) {
		maps := f.d.Layers.OldMaps
		if pages := screens.Pages(len(maps), paint.PerPage); part < pages {
			f.whole(fmt.Sprintf("the old maps, page %d", part+1), f.p.OldMaps(maps, f.d.OldMapsUnder(), part))
		}
		for i := part; i < len(maps); i += parts {
			m := f.d.OldMap(i)
			f.whole(m.Title, f.p.OldMap(m, i, len(maps), ""))
			for _, tried := range []bool{false, true} {
				f.whole(m.Title+", closer", f.p.Closer(m, application.Closer, nil, application.Sharper(m, false, tried)))
			}
			f.whole(m.Title+", whole", f.p.Closer(m, application.Look{}, nil, ""))
		}
	})
}

// FR-038, FR-039: the Layers page in a year of each set of roads and in one of
// none; FR-044, FR-055: the key of each, which keeps clear of the timeline.
func TestEveryLayer(t *testing.T) {
	over(t, 1, func(f fit, _ int) {
		years := []domain.Year{domain.FirstYear, 1200, domain.LastYear}
		for _, s := range f.d.Layers.Roads {
			years = append(years, s.From, s.To)
		}
		for layer := range domain.RoadSets + 1 {
			f.d.Set(layer, true)
		}
		for _, y := range years {
			for zoom := range domain.World.MostZoom + 1 {
				f.d.World()
				f.d.Go(y)
				for range zoom {
					f.d.Zoom(f.g.Single.Map.Size(), 1)
				}
				page := f.p.MapPage(f.d)
				foot := page.Key.Y + f.p.KeyTall(f.d)
				if foot > f.g.Timeline.Top || page.Map.Dy() < f.g.Single.Map.Dy()/2 {
					f.Errorf("%s in %s at %d: the key ends at %d, the map is %d high", f.g.Layout, y, zoom, foot, page.Map.Dy())
				}
			}
			f.whole("the layers in "+y.String(), f.p.Layers(f.d.LayersPage()))
		}
	})
}
