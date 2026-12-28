package paint

import (
	"errors"
	"image"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/geography"
	commonkit "remarkablepro-common/testkit"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/theme"
	"inkepoch/testkit"
)

// nowhere keeps no state.
type nowhere struct{}

func (nowhere) Read() (application.State, error) { return application.State{}, nil }
func (nowhere) Write(application.State) error    { return nil }

// open is a desk over what p draws.
func open(p *Painter) *application.Desk {
	return application.Open(p.atlas, p.built.Layers, nowhere{}, p.built.Log)
}

const (
	cityLayer  = application.CitiesLayer
	romanRoads = cityLayer + 1 + domain.Roman
)

// spot is a place on the map of page, in pixels of the frame.
func spot(d *application.Desk, page layout.MapPage, lon, lat float64) image.Point {
	x, y := d.Maps(page.Map.Size())[0].Frame.Pixel(geography.Place{Lon: lon, Lat: lat})
	return image.Pt(int(x), int(y)).Add(page.Map.Min)
}

// FR-053: roads lie on grey land; the states keep their borders and lose their
// colours. FR-056: the lines have their key under the map.
func TestRoadsLieOnGreyLand(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		p := painterIn(t, g)
		d := open(p)
		d.Go(117)
		coloured, _ := p.Alone(d)
		page := p.MapPage(d)
		if at := spot(d, page, 3, 17); coloured.RGBAAt(at.X, at.Y) != theme.Hue(3) {
			t.Errorf("%s: with no roads Ash is %v", g.Layout, coloured.RGBAAt(at.X, at.Y))
		}
		d.Set(romanRoads, true)
		img, dots := p.Alone(d)
		page = p.MapPage(d)
		for what, c := range map[string]struct {
			lon, lat float64
			want     any
		}{"Ash": {3, 17, theme.Land}, "a road": {15, 10, theme.Road}, "a river": {5, 15, theme.Water}, "a road that waits": {8, 5, theme.Land}} {
			at := spot(d, page, c.lon, c.lat)
			if got := img.RGBAAt(at.X, at.Y); any(got) != c.want {
				t.Errorf("%s: %s is %v, want %v", g.Layout, what, got, c.want)
			}
		}
		if len(dots) != 0 || page.Map == g.Single.Map && page.Key.Y+layout.KeyPx > g.Timeline.Top {
			t.Errorf("%s: %d cities, the key at %v", g.Layout, len(dots), page.Key)
		}
		if at := page.Key.Add(image.Pt(5, keyMiddle)); img.RGBAAt(at.X, at.Y) != theme.Road {
			t.Errorf("%s: the key begins with %v", g.Layout, img.RGBAAt(at.X, at.Y))
		}
	}
}

// FR-041, FR-042, FR-045: a dot is black, hollow when its figure is old; those
// that would touch another wait.
func TestTheCitiesDots(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		p := painterIn(t, g)
		d := open(p)
		d.Set(cityLayer, true)
		img, dots := p.Alone(d)
		page := p.MapPage(d)
		for what, c := range map[string]struct {
			city int
			want any
		}{"Ashford's": {testkit.Ashford, theme.Black}, "Birchwood's, hollow,": {testkit.Birchwood, theme.White}} {
			i := slices.IndexFunc(dots, func(o application.Dot) bool { return o.City == c.city })
			if i < 0 {
				t.Errorf("%s: %s dot is not drawn", g.Layout, what)
				continue
			}
			at := dots[i].At.Add(page.Map.Min)
			if got := img.RGBAAt(at.X, at.Y); any(got) != c.want {
				t.Errorf("%s: %s dot is %v", g.Layout, what, got)
			}
			if rim := img.RGBAAt(at.X+dots[i].Radius-2, at.Y); rim != theme.Black {
				t.Errorf("%s: %s rim is %v", g.Layout, what, rim)
			}
		}
		for i, a := range dots {
			for _, b := range dots[:i] {
				if application.Away(a.At, b.At) < float64(a.Radius+b.Radius) {
					t.Errorf("%s: two dots touch at %v and %v", g.Layout, a.At, b.At)
				}
			}
			if slices.ContainsFunc(page.Taken(), a.At.In) {
				t.Errorf("%s: the dot at %v is under a button", g.Layout, a.At)
			}
		}
	}
}

// Every spot of every page is on it and touches no other but for two numbers of
// a voyage's map; every page's words have room.
func TestThePagesBesideTheMap(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		p := painterIn(t, g)
		d := open(p)
		d.ShowCity(testkit.Ashford)
		pages := map[string]Drawn{
			"layers": p.Layers(d.LayersPage()), "figures": p.Figures(d.Figures(), 0, ""), "voyages": p.Voyages(d.VoyageRows()),
			"the guide": p.Voyage(d.Journey(0, 1), ""), "the voyage": p.Voyage(d.Journey(1, 0), "A note"),
			"old maps": p.OldMaps(d.Layers.OldMaps, d.OldMapsUnder(), 0), "the first map": p.OldMap(d.OldMap(testkit.DrawnMap), testkit.DrawnMap, 3, ""),
			"the last map": p.OldMap(d.OldMap(testkit.LostMap), testkit.LostMap, 3, ""), "closer": p.Closer(d.OldMap(testkit.DrawnMap), application.Closer, nil, application.SharperFailed),
		}
		d.ShowCity(testkit.Birchwood)
		pages["one figure"] = p.Figures(d.Figures(), 0, "")
		for name, page := range pages {
			if page.Frame.Rect != image.Rect(0, 0, g.Width, g.Height) || len(page.Cut) > 0 {
				t.Errorf("%s: %s is %v, cut %q", g.Layout, name, page.Frame.Rect, page.Cut)
			}
			for i, a := range page.Spots {
				if !a.Box.In(page.Frame.Rect) {
					t.Errorf("%s: %s has a spot at %v", g.Layout, name, a.Box)
				}
				for _, b := range page.Spots[:i] {
					if a.Box.Overlaps(b.Box) {
						t.Errorf("%s: %s has spots at %v and %v", g.Layout, name, a.Box, b.Box)
					}
				}
			}
			if _, on := page.Hit(image.Pt(g.Width/2, 5)); on {
				t.Errorf("%s: the head of %s answers a tap", g.Layout, name)
			}
		}
		acts := func(name string) (out []Act) {
			for _, s := range pages[name].Spots {
				out = append(out, s.Act)
			}
			return out
		}
		// FR-067: a map with no year leads to none; the ends of the list have
		// one arrow.
		if last := acts("the last map"); slices.Contains(last, World) || len(slices.DeleteFunc(slices.Clone(last), func(a Act) bool { return a != OldMap })) != 1 {
			t.Errorf("%s: the last map leads to %v", g.Layout, last)
		}
		if !slices.Contains(acts("the first map"), World) {
			t.Errorf("%s: the first map leads to no year", g.Layout)
		}
	}
}

// FR-061: a stop whose place is not settled is in the list and not on the map; a
// place stopped at twice has one mark, which leads from one stop to the other.
func TestTheStopsOfAVoyage(t *testing.T) {
	t.Parallel()
	p := painterIn(t, layout.Landscape)
	d := open(p)
	stops := func(voyage, chosen int) map[int]int {
		out := map[int]int{}
		for _, s := range p.Voyage(d.Journey(voyage, chosen), "").Spots {
			if s.Act == Stop {
				out[s.At]++
			}
		}
		return out
	}
	if n := stops(0, 0); n[0] != 2 || n[1] != 1 || n[2] != 2 {
		t.Errorf("the guide's stops answer at %v", n)
	}
	if n := stops(1, 0); n[0] != 1 || n[3] != 2 {
		t.Errorf("at the first stop the mark of both leads to %v", n)
	}
	if n := stops(1, 3); n[0] != 2 || n[3] != 1 {
		t.Errorf("at the last stop the mark of both leads to %v", n)
	}
}

// A picture that cannot be read leaves its page without one, with no empty
// frame; a line in the log says so.
func TestAPictureThatCannotBeRead(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		p, log := painterIn(t, g), &commonkit.Log{}
		p = New(g, p.fonts, p.about, p.atlas, Built{Layers: p.built.Layers, Log: log, Picture: func(string, bool) (image.Image, error) { return nil, errors.New("torn") }})
		d := open(p)
		m := d.OldMap(testkit.DrawnMap)
		closer := p.Closer(m, application.Closer, nil, "")
		for name, page := range map[string]Drawn{"the list": p.OldMaps(d.Layers.OldMaps, "", 0), "the map": p.OldMap(m, 0, 3, ""), "closer": closer} {
			if _, on := page.Hit(image.Pt(layout.Margin+20, g.NavRule+60)); !on {
				t.Errorf("%s: %s has no way back", g.Layout, name)
			}
		}
		if !log.Says("torn") || closer.Seen.Drawn != (image.Point{}) {
			t.Errorf("%s: a torn picture is looked at as %+v", g.Layout, closer.Seen)
		}
	}
}

// opaque is a picture that cannot be cut.
type opaque struct{ image.Image }

// Any kind of picture can be looked at closer.
func TestAPartOfAnyPicture(t *testing.T) {
	t.Parallel()
	whole := image.NewRGBA(image.Rect(0, 0, 40, 30))
	whole.SetRGBA(20, 10, theme.Road)
	got := part(opaque{whole}, image.Rect(20, 10, 40, 30))
	if got.Bounds().Size() != image.Pt(20, 20) || got.At(0, 0) != theme.Road {
		t.Errorf("the part is %v with %v at its corner", got.Bounds(), got.At(0, 0))
	}
}

// FR-011, FR-068: the credits of every mix of layers fit two lines at a size
// that can be read.
func TestTheMapsCreditsFit(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		p := painterIn(t, g)
		d := open(p)
		c := p.newFrame()
		for _, cities := range []bool{false, true} {
			for set := range domain.RoadSets + 1 {
				d.Set(cityLayer, cities)
				if set < domain.RoadSets {
					d.Set(cityLayer+1+set, true)
					d.Go(d.Layers.Roads[set].From)
				} else {
					d.Go(application.FirstYear)
				}
				for _, line := range application.Credits(d.Legend(), p.wide()) {
					if wide := c.TextWidth(line, layout.NameLeast, false); wide > g.Width-layout.Margin {
						t.Errorf("%s: %q is %d wide", g.Layout, line, wide)
					}
				}
				if set < domain.RoadSets {
					d.Set(cityLayer+1+set, false)
				}
			}
		}
	}
}

// FR-033: About names whoever's work is built in.
func TestAboutNamesTheSources(t *testing.T) {
	t.Parallel()
	var all strings.Builder
	for _, c := range Credits {
		all.WriteString(c.Project + " " + c.Terms + " ")
	}
	for _, name := range []string{"Cliopatria", "Natural Earth", "Chandler", "Modelski", "Reba", "Buringh", "Itiner-e", "al-Thurayyā", "Viabundus", "Wikipedia", "Wikimedia Commons"} {
		if !strings.Contains(all.String(), name) {
			t.Errorf("About does not name %s", name)
		}
	}
}
