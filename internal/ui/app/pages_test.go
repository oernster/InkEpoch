package app

import (
	"image"
	"slices"
	"testing"

	"remarkablepro-common/domain/surface"
	commonkit "remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/paint"
	"inkepoch/testkit"
)

// beside is the painter and a desk as the rig has them, to know where a page's
// parts are.
type beside struct {
	*testing.T
	p *paint.Painter
	d *application.Desk
}

func besides(t *testing.T, g layout.Geometry) beside {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	atlas, layers := testkit.World(), testkit.Layers()
	return beside{t, paint.New(g, fonts, screens.About{}, atlas, paint.Built{Layers: layers, Picture: commonkit.Picture, Log: &commonkit.Log{}}), application.Open(atlas, layers, &store{}, &commonkit.Log{})}
}

// spot is where a page answers with act at number at.
func (b beside) spot(page paint.Drawn, act paint.Act, at int) image.Rectangle {
	b.Helper()
	for _, s := range page.Spots {
		if s.Act == act && s.At == at {
			return s.Box
		}
	}
	b.Fatalf("nothing on the page asks for %d at %d", act, at)
	return image.Rectangle{}
}

const northern = application.CitiesLayer + 1 + domain.Northern

// layered opens the Layers page.
func (r *rig) layered() {
	r.t.Helper()
	r.tap(geo.Single.Button(layout.Layers))
	r.sees("layers: What lies on the map of")
}

// FR-037 to FR-040: the Layers page puts what is chosen on the map; a set of
// another year leads to its year; both are there after a restart.
func TestTheLayersPage(t *testing.T) {
	t.Parallel()
	r, b := opened(t), besides(t, geo)
	r.layered()
	page := b.p.Layers(b.d.LayersPage())
	r.tap(b.spot(page, paint.Switch, paint.SwitchAt(application.CitiesLayer, true)))
	r.sees("layers", "1279 CE, 1 on offer, cities true")
	r.tap(b.spot(page, paint.Year, 1500))
	r.sees("layers", "1500 CE, 2 on offer")
	b.d.Go(1500)
	r.tap(b.spot(b.p.Layers(b.d.LayersPage()), paint.Switch, paint.SwitchAt(northern, true)))
	r.sees("layers", "1500 CE")
	r.screen.Tap(image.Pt(geo.Width/2, 5)) // nothing there
	r.tap(b.spot(page, paint.Back, 0))
	r.sees("map 1500 CE", "key of 0 dots: These are the roads of 1350 to 1650")
	r.tap(geo.Largest.Rows[0]) // no list of states with roads on
	r.tap(geo.Single.Earlier)
	r.sees("map 200 CE", "key of 0 dots: Roads of northern Europe: 1350 to 1650.")
	r.menu(layout.MenuClose)
	commonkit.Stopped(t, r.done)

	again := newRig(t)
	again.store = r.store
	again.start()
	again.sees("map 200 CE", "key of 0 dots")
}

// city is the app with Ashford's card showing.
func city(t *testing.T) (*rig, beside, layout.Card) {
	r, b := opened(t), besides(t, geo)
	b.d.Set(application.CitiesLayer, true)
	r.layered()
	r.tap(b.spot(b.p.Layers(b.d.LayersPage()), paint.Switch, paint.SwitchAt(application.CitiesLayer, true)))
	r.sees("cities true")
	r.tap(b.spot(b.p.Layers(b.d.LayersPage()), paint.Back, 0))
	r.sees("key of 4 dots")
	page := b.p.MapPage(b.d)
	dots := b.d.Maps(page.Map.Size())[0].Dots
	i := slices.IndexFunc(dots, func(d application.Dot) bool { return d.City == testkit.Ashford })
	r.screen.Tap(dots[i].At.Add(page.Map.Min))
	r.sees("card Ashford: About 30,000 people in 1250 CE")
	b.d.ShowCity(testkit.Ashford)
	b.d.World()
	return r, b, b.p.MapPage(b.d).CardParts()
}

// FR-047 to FR-051: a tap on a dot shows the city's card, which leads to its
// figures, to the article about it and to who held its place.
func TestACityOnTheMap(t *testing.T) {
	t.Parallel()
	r, b, parts := city(t)
	r.tap(parts.Figures)
	r.sees("figures of Ashford 0: ")
	figures := b.p.Figures(b.d.Figures(), 0, "")
	r.tap(b.spot(figures, paint.Read, 0))
	r.sees("article Ashford 0/")
	r.tap(geo.Reader.StoryBack)
	r.sees("figures of Ashford 0: ")
	r.tap(b.spot(figures, paint.Back, 0))
	r.sees("map 1279 CE", "card Ashford")
	r.tap(parts.Read)
	r.sees("article Ashford 0/")
	r.tap(geo.Reader.StoryBack)
	r.sees("card Ashford")
	r.tap(parts.History)
	r.sees("list " + application.PlaceTitle)
	r.tap(geo.Reader.StoryBack)
	r.sees("card Ashford")
	r.tap(parts.Close)
	r.sees("map 1279 CE", "key of 4 dots")
}

// FR-051: an article that cannot be had is said where it was asked for, on the
// card as on a page; one that comes once the reader has gone elsewhere is kept.
func TestAnArticleAskedForFromAPage(t *testing.T) {
	t.Parallel()
	r, b, parts := city(t)
	r.web.Set(func(w *commonkit.Web) { w.Err = commonkit.ErrDown })
	r.tap(parts.Read)
	r.sees("card Ashford: About 30,000 people in 1250 CE") // said on the third line
	r.tap(parts.Figures)
	r.sees("figures of Ashford")
	figures := b.p.Figures(b.d.Figures(), 0, "")
	r.tap(b.spot(figures, paint.Read, 0))
	r.sees("figures of Ashford 0: " + reader.SaysFetching)
	r.sees("figures of Ashford 0: " + reader.SaysOffline)
	gate := make(chan struct{})
	r.web.Set(func(w *commonkit.Web) { w.Err, w.Held = nil, gate })
	r.tap(b.spot(figures, paint.Read, 0))
	r.sees("figures of Ashford 0: " + reader.SaysFetching)
	r.tap(b.spot(figures, paint.Back, 0))
	r.sees("map 1279 CE")
	r.layered()
	close(gate)
	commonkit.Eventually(t, "the article", func() bool { return r.lib.Has("Ashford") })
	r.tap(b.spot(b.p.Layers(b.d.LayersPage()), paint.Voyages, 0))
	r.sees("voyages: 2")
}

// FR-058 to FR-062: a voyage is followed from its list or on its map; it leads
// to the atlas's own map of its year, to its article and back.
func TestAVoyage(t *testing.T) {
	t.Parallel()
	r, b := opened(t), besides(t, geo)
	r.layered()
	r.tap(b.spot(b.p.Layers(b.d.LayersPage()), paint.Voyages, 0))
	r.sees("voyages: 2")
	list := b.p.Voyages(b.d.VoyageRows())
	r.tap(b.spot(list, paint.Voyage, 1))
	r.sees("voyage Round the world at 1. Oak, 1 March 1279")
	voyage := b.p.Voyage(b.d.Journey(1, 0), "")
	r.tap(b.spot(voyage, paint.Stop, 2))
	r.sees("at 3. Fir")
	r.tap(b.spot(voyage, paint.Read, 0))
	r.sees("article Voyage (journey) 0/")
	r.tap(geo.Reader.StoryBack)
	r.sees("voyage Round the world at 3. Fir")
	r.tap(b.spot(voyage, paint.Back, 0))
	r.sees("voyages: 2")
	r.tap(b.spot(list, paint.Voyage, 0))
	r.sees("voyage A guide to the ports at 1. Oak")
	r.tap(b.spot(b.p.Voyage(b.d.Journey(0, 0), ""), paint.World, 150))
	r.sees("map 150 CE")
	r.layered()
	r.tap(b.spot(b.p.Layers(b.d.LayersPage()), paint.Voyages, 0))
	r.sees("voyages: 2")
	r.tap(b.spot(list, paint.Back, 0))
	r.sees("layers")
	r.tap(b.spot(b.p.Layers(b.d.LayersPage()), paint.Voyages, 0))
	r.sees("voyages: 2")
	r.tap(b.spot(list, paint.ToMap, 0))
	r.sees("map 150 CE")
}

// oldMap is the app with an old map's page showing.
func oldMap(t *testing.T, i int) (*rig, beside, paint.Drawn) {
	r, b := opened(t), besides(t, geo)
	r.layered()
	r.tap(b.spot(b.p.Layers(b.d.LayersPage()), paint.OldMaps, 0))
	r.sees("old maps 0 of 3")
	maps := b.d.Layers.OldMaps
	r.tap(b.spot(b.p.OldMaps(maps, "", 0), paint.OldMap, i))
	r.sees("old map " + maps[i].Name + ": ")
	return r, b, b.p.OldMap(b.d.OldMap(i), i, len(maps), "")
}

// FR-063 to FR-066: an old map, those beside it and the closer look, which
// fetches the sharper copy and moves by its buttons and by the finger.
func TestAnOldMap(t *testing.T) {
	t.Parallel()
	r, b, page := oldMap(t, testkit.DrawnMap)
	if n := r.web.Requests(); n != 0 {
		t.Errorf("%d requests before any was asked for", n) // NFR-NET-002
	}
	r.tap(b.spot(page, paint.OldMap, testkit.WornMap))
	r.sees("old map The worn map: ")
	r.tap(b.spot(page, paint.OldMap, testkit.WornMap)) // its right arrow, at the same place
	r.sees("old map The lost map: ")
	lost := b.p.OldMap(b.d.OldMap(testkit.LostMap), testkit.LostMap, 3, "")
	r.tap(b.spot(lost, paint.OldMap, testkit.WornMap))
	r.sees("old map The worn map: ")
	r.tap(b.spot(lost, paint.OldMap, testkit.WornMap))
	r.sees("old map The drawn map: ")
	r.tap(b.spot(page, paint.Closer, 0))
	r.sees("closer The drawn map at ", "sharper false: "+application.SharperComing)
	r.sees("closer The drawn map at ", "sharper true: ")
	if n := r.web.Requests(); n != 1 {
		t.Errorf("%d requests for one sharper copy", n)
	}
	r.web.Set(func(w *commonkit.Web) { w.Err = commonkit.ErrDown })
	copied, err := commonkit.NewWeb().Picture(t.Context(), testkit.SharperCopy)
	if err != nil {
		t.Fatal(err)
	}
	seen := b.p.Closer(b.d.OldMap(testkit.DrawnMap), application.Closer, copied, "")
	r.tap(b.spot(seen, paint.Whole, 0))
	r.sees("at 0, 0.50 0.50, sharper true")
	whole := b.p.Closer(b.d.OldMap(testkit.DrawnMap), application.Look{}, copied, "")
	r.tap(b.spot(whole, paint.In, 0))
	r.sees("at 1, 0.50 0.50")
	r.tap(b.spot(seen, paint.Right, 0))
	r.sees("at 1, 0.75 0.50")
	r.tap(b.spot(seen, paint.Left, 0))
	r.sees("at 1, 0.50 0.50")
	from := b.p.CloserRoom().Min.Add(image.Pt(300, 600))
	r.screen.Drag(surface.Drag{From: from, To: from.Add(image.Pt(200, 0))})
	r.sees("at 1, 0.4")
	r.tap(b.spot(seen, paint.Out, 0))
	r.sees("at 0, 0.50 0.50")
	r.tap(b.spot(whole, paint.Back, 0))
	r.sees("old map The drawn map: ")
	r.tap(b.spot(page, paint.Closer, 0)) // kept: no Wi-Fi is needed
	r.sees("closer The drawn map at ", "sharper true: ")
	r.tap(b.spot(seen, paint.Back, 0))
	r.sees("old map The drawn map: ")
	r.tap(b.spot(page, paint.World, 1279))
	r.sees("map 1279 CE")
}

// FR-066: with no network the copy built in is shown and said to be; a map with
// no sharper copy asks for none.
func TestLookingCloserOffline(t *testing.T) {
	t.Parallel()
	r, b, page := oldMap(t, testkit.DrawnMap)
	r.web.Set(func(w *commonkit.Web) { w.Err = commonkit.ErrDown })
	r.tap(b.spot(page, paint.Closer, 0))
	r.sees("sharper false: " + application.SharperFailed)
	asked := r.web.Requests()
	seen := b.p.Closer(b.d.OldMap(testkit.DrawnMap), application.Closer, nil, "")
	r.tap(b.spot(seen, paint.Down, 0))
	r.sees("at 1, 0.50 0.64")
	r.tap(b.spot(seen, paint.Up, 0))
	r.sees("at 1, 0.50 0.36")
	// A finger that slides on a button taps it.
	out := b.spot(seen, paint.Out, 0)
	r.screen.Drag(surface.Drag{From: out.Min.Add(image.Pt(5, 5)), To: out.Min.Add(image.Pt(60, 60))})
	r.sees("at 0, 0.50 0.50")
	// One across the foot does not move the map.
	low := image.Pt(geo.Width/2, geo.NavRule-5)
	r.screen.Drag(surface.Drag{From: low, To: low.Add(image.Pt(90, 0))})
	r.tap(b.spot(seen, paint.Back, 0))
	r.sees("old map The drawn map: ")
	r.tap(b.spot(page, paint.OldMap, testkit.WornMap))
	r.sees("old map The worn map: ")
	r.tap(b.spot(page, paint.Closer, 0))
	r.sees("closer The worn map at ", application.SharperNone)
	if n := r.web.Requests(); n != asked {
		t.Errorf("%d requests for a copy there is not", n-asked)
	}
}

// The list of old maps is turned; the way back from a map leads to its page of
// the list.
func TestTheListOfOldMaps(t *testing.T) {
	t.Parallel()
	b := besides(t, geo)
	r := newRig(t)
	for len(r.layers.OldMaps) <= paint.PerPage {
		r.layers.OldMaps = append(r.layers.OldMaps, r.layers.OldMaps[testkit.WornMap])
	}
	r.start()
	r.sees("map")
	r.layered()
	b.d.Layers.OldMaps = r.layers.OldMaps
	r.tap(b.spot(b.p.Layers(b.d.LayersPage()), paint.OldMaps, 0))
	r.sees("old maps 0 of 9")
	first := b.p.OldMaps(r.layers.OldMaps, "", 0)
	r.tap(b.spot(first, paint.Turn, 1))
	r.sees("old maps 1 of 9")
	second := b.p.OldMaps(r.layers.OldMaps, "", 1)
	r.tap(b.spot(second, paint.OldMap, paint.PerPage))
	r.sees("old map The worn map")
	r.tap(b.spot(second, paint.Back, 0))
	r.sees("old maps 1 of 9")
	r.tap(b.spot(second, paint.Turn, 0))
	r.sees("old maps 0 of 9")
}

// FR-034: every page beside the map is drawn for the way the tablet is turned
// and answers taps there.
func TestThePagesTurn(t *testing.T) {
	t.Parallel()
	r, _, page := oldMap(t, testkit.DrawnMap)
	wide := besides(t, layout.Landscape)
	r.screen.Turn(t, surface.Landscape)
	if f := r.sees("old map The drawn map: "); f.Layout != surface.Landscape {
		t.Error("the page was not drawn turned")
	}
	turned := wide.p.OldMap(wide.d.OldMap(testkit.DrawnMap), testkit.DrawnMap, 3, "")
	r.tap(wide.spot(turned, paint.Closer, 0))
	r.sees("closer The drawn map", "sharper true")
	r.screen.Turn(t, surface.Portrait)
	r.sees("closer The drawn map", "sharper true")
	r.tap(besides(t, geo).spot(page, paint.Back, 0))
	r.sees("old map The drawn map: ")
	r.screen.Turn(t, surface.Landscape)
	r.sees("old map The drawn map: ")
	r.tap(wide.spot(turned, paint.Back, 0))
	r.sees("old maps 0 of 3")
	list := wide.p.OldMaps(wide.d.Layers.OldMaps, "", 0)
	r.tap(wide.spot(list, paint.Back, 0))
	r.sees("layers")
	voyages := wide.spot(wide.p.Layers(wide.d.LayersPage()), paint.Voyages, 0)
	r.tap(voyages)
	r.sees("voyages: 2")
}

// A panic while a sharper copy is read is a screen that says so.
func TestAFaultWhileLookingCloser(t *testing.T) {
	t.Parallel()
	r, b, page := oldMap(t, testkit.DrawnMap)
	r.web.Set(func(w *commonkit.Web) { w.Boom = true })
	r.tap(b.spot(page, paint.Closer, 0))
	r.sees("message " + InternalFault + ": web bug")
}
