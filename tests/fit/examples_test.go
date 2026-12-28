package fit

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
)

// Years the requirements name.
const (
	empire     = 117
	millennium = 1000
	discovery  = 1500
)

// has holds what is said to a requirement's example.
func (f fit) has(what, got, want string) {
	f.Helper()
	if !strings.Contains(got, want) {
		f.Errorf("%s: %q does not have %q", what, got, want)
	}
}

// city is the number of the city whose article is so called.
func (f fit) city(article string) int {
	f.Helper()
	i := slices.IndexFunc(f.d.Layers.Cities, func(c domain.City) bool { return c.Article == article })
	if i < 0 {
		f.Fatalf("there is no %s", article)
	}
	return i
}

// The examples REQUIREMENTS.md gives of the cities, over what is built in
// (FR-041, FR-042, FR-045 to FR-050, FR-052).
func TestTheCitiesExamples(t *testing.T) {
	over(t, 1, func(f fit, _ int) {
		f.d.Set(application.CitiesLayer, true)
		f.d.Go(discovery)
		_, dots := f.p.Alone(f.d)
		want := "82 of 850"
		if f.g.Layout == layout.Portrait.Layout {
			want = "61 of 850"
		}
		if got := fmt.Sprintf("%d of %d", len(dots), f.d.Layers.Telling(discovery)); got != want {
			f.Errorf("in 1500 the whole world has %s cities drawn, want %s", got, want)
		}
		f.d.ShowCity(f.city("Paris"))
		f.d.Close()
		f.d.Go(discovery)
		f.d.Zoom(f.g.Single.Map.Size(), -1)
		_, dots = f.p.Alone(f.d)
		for _, article := range []string{"London", "Paris", "Istanbul"} {
			i := f.city(article)
			at := slices.IndexFunc(dots, func(d application.Dot) bool { return d.City == i })
			if at < 0 || dots[at].Hollow {
				f.Errorf("close in, %s has no solid dot in 1500", article)
			}
		}

		damascus, london := f.d.Layers.Cities[f.city("Damascus")], f.d.Layers.Cities[f.city("London")]
		if known := damascus.Known(millennium); len(known) == 0 || !known[0].Stale(millennium) {
			f.Errorf("Damascus has %+v in 1000", known)
		}
		if known := london.Known(millennium); len(known) != 0 {
			f.Errorf("London has %+v in 1000", known)
		}

		f.d.ShowCity(f.city("Baghdad"))
		card := func(y domain.Year) application.Card {
			f.d.Go(y)
			return *f.d.Maps(image.Pt(1, 1))[0].Card
		}
		f.has("Baghdad", card(millennium).Under, "125,000 people in 1000 CE")
		f.has("Baghdad", card(millennium).Says, "Chandler's figure; Modelski says 1,500,000")
		f.has("Baghdad in 1050", card(1050).Under, "in 1000 CE")
		if n := len(f.d.Figures().Rows); n != 33 {
			f.Errorf("Baghdad has %d figures", n)
		}
		f.d.ShowCity(f.city("London, Ontario"))
		if figures := f.d.Figures(); len(figures.Rows) != 1 || figures.Chart != nil {
			f.Errorf("London, Ontario has %+v", figures)
		}
		for typed, want := range map[string]bool{"baghdad": true, "constantinople": false} {
			_, found := f.d.FindList(typed)
			if got := slices.ContainsFunc(found, func(o application.Found) bool { return o.City }); got != want {
				f.Errorf("%q finds a city: %v", typed, got)
			}
		}
	})
}

// The examples of the layers, the roads and the pages beside the map (FR-038,
// FR-039, FR-054 to FR-056, FR-058, FR-059, FR-061 to FR-064, FR-067).
func TestTheOtherLayersExamples(t *testing.T) {
	over(t, 1, func(f fit, _ int) {
		f.d.Go(empire)
		page := f.d.LayersPage()
		if len(page.Switches) != 2 || len(page.Away) != 2 {
			f.Fatalf("in 117 the page has %+v", page)
		}
		f.has("the Roman roads", page.Switches[1].Says, "312 BCE to 400 CE")
		f.has("the northern roads", page.Away[1].Says, "Known for 1350 to 1650.")
		f.has("the northern roads", page.Away[1].Go, "1500")

		f.d.Set(page.Switches[1].Layer, true)
		f.has("the whole empire", f.d.Legend().Says, "Smaller roads and sea lanes show closer in.")
		if slices.Contains(f.d.Legend().Ways, domain.SecondaryRoad) {
			f.Error("the whole world shows secondary roads")
		}
		for range domain.CloseIn {
			f.d.Zoom(f.g.Single.Map.Size(), 1)
		}
		if !slices.Contains(f.d.Legend().Ways, domain.SecondaryRoad) {
			f.Error("no secondary road shows close in")
		}
		f.d.Go(401)
		if l := f.d.Legend(); l.Roads != nil || l.Says != "Roman roads: 312 BCE to 400 CE." {
			f.Errorf("in 401 the key says %q", l.Says)
		}

		l := f.d.Layers
		if len(l.Voyages) != 9 || len(l.OldMaps) != 59 {
			f.Fatalf("there are %d voyages and %d old maps", len(l.Voyages), len(l.OldMaps))
		}
		magellan := f.d.Journey(4, 10)
		f.has("Magellan", magellan.Heading, "11. Tidore, 8 November 1521")
		if magellan.Opens != 1519 {
			f.Errorf("Magellan's opens %s", magellan.Opens)
		}
		if ocelis := l.Voyages[0].Stops[3]; ocelis.Name != "Ocelis" || ocelis.Place != nil {
			f.Errorf("the fourth port is %+v", ocelis)
		}
		opens := map[string]domain.Year{"catalan-atlas": 1375, "marshall-islands-stick-chart": 0}
		for i, m := range l.OldMaps {
			if want, named := opens[m.Key]; named && f.d.OldMap(i).Opens != want {
				f.Errorf("%s opens %s", m.Name, m.Opens)
			}
			if m.Key == "behaim-globe-laid-flat" && m.Holder != "" {
				f.Errorf("%s is kept at %q", m.Name, m.Holder)
			}
		}
		if last := l.OldMaps[len(l.OldMaps)-1]; last.Key != "marshall-islands-stick-chart" {
			f.Errorf("the last map is %s", last.Name)
		}
	})
}
