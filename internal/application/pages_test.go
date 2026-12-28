package application

import (
	"image"
	"math"
	"slices"
	"strings"
	"testing"

	"inkepoch/internal/domain"
	"inkepoch/testkit"
)

// FR-047, FR-048: a city's card says how many people it had, when and who says
// so; of two for one year it gives both; with no figure it names the nearest.
func TestACitysCard(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	d.Show(Found{City: true, Of: testkit.Ashford}, size)
	for y, want := range map[domain.Year]Card{
		900:  {Under: "About 9,000 people in 900 CE", Says: "This is Chandler's figure.", Radius: Radii[4]},
		1040: {Under: "About 125,000 people in 1000 CE", Says: "This is Chandler's figure; Modelski says 1,500,000.", Radius: Radii[2]},
		1279: {Under: "About 30,000 people in 1250 CE", Says: "This is Buringh's and Chandler's figure.", Radius: Radii[3]},
		1400: {Under: "About 30,000 people in 1250 CE", Says: "This is Buringh's and Chandler's figure.", Radius: Radii[3], Hollow: true},
		1600: {Under: noFigure, Says: "The nearest is of 1250 CE."},
	} {
		d.Go(y)
		want.Place, want.City, want.Name, want.Topic = d.Layers.Cities[testkit.Ashford].Place, true, "Ashford", "Ashford"
		if got := *d.Maps(size)[0].Card; got != want {
			t.Errorf("in %s the card is %+v, want %+v", y, got, want)
		}
	}
	three := []domain.Figure{{People: 1000, By: domain.Buringh}, {People: 2000, By: domain.Chandler}, {People: 3000, By: domain.Modelski}}
	if got := tellers(three); got != "Buringh's figure; Chandler says 2,000, Modelski 3,000." {
		t.Errorf("three figures read %q", got)
	}
}

// FR-052: a city is found by any of its names, listed by its article's; it is
// shown close in, in a year it has a figure for.
func TestFindingACity(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	l, found := d.FindList("birch")
	want := []Row{{Hue: 5, Name: "Birch Kingdom", Under: "200 CE to 1300 CE"}, {Hue: NoHue, City: true, Name: "Birchwood (city)", Under: "City, 1200 CE"}}
	if !slices.Equal(l.Rows, want) || !slices.Equal(found, []Found{{Of: 1}, {City: true, Of: testkit.Birchwood}}) {
		t.Errorf("found %v, %+v", found, l.Rows)
	}
	if l, _ := d.FindList("eskeford"); len(l.Rows) != 1 || l.Rows[0].Under != "City, 900 CE to 1250 CE" {
		t.Errorf("by an old name %+v", l.Rows)
	}
	d.Go(1900)
	d.Show(found[1], size)
	m := d.Maps(size)[0]
	if m.Year != 1200 || m.Card.Name != "Birchwood" || !d.Layered() || m.Frame.Zoom != cityZoom || !m.Dots[0].Chosen {
		t.Errorf("shown as %+v", m)
	}
	d.Zoom(size, 1)
	d.Show(Found{City: true, Of: testkit.Lakeside}, size)
	if m := d.Maps(size)[0]; m.Year != 1270 || m.Frame.Zoom != cityZoom+1 {
		t.Errorf("from closer in it is shown at %d in %s", m.Frame.Zoom, m.Year)
	}
	// Two years compared show the states' maps alone, so the card goes.
	d.Compare(1000)
	if d.Maps(size)[0].Card != nil && d.Maps(size)[0].Card.City {
		t.Error("a city's card stayed over two maps")
	}
}

// FR-049 to FR-051: every figure of a city, on a chart when there is more than
// one, none of them worked out.
func TestACitysFigures(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	d.ShowCity(testkit.Ashford)
	f := d.Figures()
	if f.Title != "Ashford" || f.Article != "Ashford" || !slices.Equal(f.Rows, d.Layers.Cities[testkit.Ashford].Figures) ||
		!slices.Equal(f.Tellers, []domain.Teller{domain.Buringh, domain.Chandler, domain.Modelski}) || f.Chart == nil {
		t.Fatalf("figures %+v", f)
	}
	if !slices.Equal(f.Chart.Levels(), []int{1_000, 10_000, 100_000, 1_000_000, 10_000_000}) {
		t.Errorf("the chart's steps are %v", f.Chart.Levels())
	}
	for _, r := range f.Rows {
		if along, up := f.Chart.At(r); along <= 0 || along >= 1 || up < 0 || up > 1 {
			t.Errorf("%+v stands at %v, %v", r, along, up)
		}
	}
	if _, up := f.Chart.At(domain.Figure{Year: 1000, People: 100_000}); math.Abs(up-0.5) > 1e-9 {
		t.Errorf("100,000 stands %v up", up)
	}
	for _, y := range f.Chart.Ticks {
		if along := f.Chart.Along(y); along < 0 || along > 1 || y == 0 {
			t.Errorf("a year of the chart is %s at %v", y, along)
		}
	}
	d.ShowCity(testkit.Birchwood)
	if f := d.Figures(); f.Chart != nil || len(f.Rows) != 1 || !slices.Equal(f.Tellers, []domain.Teller{domain.Buringh}) {
		t.Errorf("one figure alone has %+v", f)
	}
	// Two of one year, the same power of ten, still make a chart with a height.
	c := chart([]domain.Figure{{Year: 1000, People: 1000}, {Year: 1000, People: 1000}})
	if c.High <= c.Low || c.To <= c.From || len(c.Ticks) == 0 {
		t.Errorf("a chart of one year is %+v", c)
	}
	if got := ticks(-2100, 2100); !slices.Equal(got, []domain.Year{-2000, -1000, 1, 1000, 2000}) {
		t.Errorf("either side of 1 CE the years are %v", got)
	}
}

// FR-058 to FR-062: the voyages, stop by stop.
func TestTheVoyages(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	want := []VoyageRow{{"A guide to the ports", "Ports named by a guide", "1st century", "3 stops"}, {"Round the world", "Oak to Oak", "1279 to 1281", "4 stops"}}
	if got := d.VoyageRows(); !slices.Equal(got, want) {
		t.Errorf("the voyages are %+v", got)
	}
	g := d.Journey(0, 1)
	if g.Heading != "2. Elm" || g.Told != "“Elm is the next.”" || g.Under != "Ports as a guide names them" || g.Read != "Read about the guide" || g.World ||
		g.Credit != guideCredit || g.Stops[1].Short != unsettled || g.Stops[1].Place != nil || g.Stops[0].Short != "" {
		t.Errorf("the guide's page is %+v", g)
	}
	v := d.Journey(1, 3)
	if v.Heading != "4. Oak, 2 May 1281" || v.Under != "1 March 1279 to 2 May 1281" || !v.World || v.Article != "Voyage (journey)" || v.Read != ReadLabel ||
		v.Credit != "Stops and words: Wikipedia, “Voyage”, CC BY-SA 4.0." {
		t.Errorf("the voyage's page is %+v", v)
	}
	var short []string
	for _, s := range v.Stops {
		short = append(short, s.Short)
	}
	if !slices.Equal(short, []string{"1 Mar 1279", "Aug 1280", "about 1280", "2 May 1281"}) {
		t.Errorf("the short dates are %q", short)
	}
	if WorldLabel(1519) != "The world in 1519" || WorldLabel(50) != "The world in 50 CE" || WorldLabel(-600) != "The world in 600 BCE" {
		t.Errorf("the buttons read %q, %q", WorldLabel(1519), WorldLabel(50))
	}
	d.Pick(0)
	d.ShowYear(v.Opens)
	if m := d.Maps(size)[0]; m.Year != 1279 || m.Card != nil {
		t.Errorf("the voyage opens on %+v", m)
	}
}

// FR-063, FR-064, FR-067: an old map's page has what is known of it and
// nothing for what is not.
func TestAnOldMap(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	if u := d.OldMapsUnder(); u != "3 maps by their makers, the oldest first" {
		t.Errorf("the list is of %q", u)
	}
	m := d.OldMap(testkit.DrawnMap)
	if m.Title != "The drawn map" || m.Under != "About 1279" || m.Place != "Map 1 of 3" || m.Told != "“It was drawn by a mapmaker.”" || m.From != "Wikipedia, “Drawn map”, CC BY-SA 4.0" ||
		m.Credit != "Picture: A mapmaker, public domain, by way of Wikimedia Commons." || m.Opens != 1279 || m.Sharper != testkit.SharperCopy ||
		!slices.Equal(m.Facts, []Fact{{"Maker", "A mapmaker"}, {"Made", "about 1279"}, {"Kept at", "A library"}}) {
		t.Errorf("the drawn map is %+v", m)
	}
	l := d.OldMap(testkit.LostMap)
	if l.Opens != 0 || l.Sharper != "" || !slices.Equal(l.Facts, []Fact{{"Made", "undated"}, {"Fate", "Burnt"}}) {
		t.Errorf("the lost map is %+v", l)
	}
	d.Layers.OldMaps[testkit.WornMap].Picture.Licence = "CC BY 4.0"
	if w := d.OldMap(testkit.WornMap); !strings.Contains(w.Credit, "CC BY 4.0") {
		t.Errorf("a licence is not named: %q", w.Credit)
	}
}

// FR-066: which copy is looked at is said, save for the sharper one.
func TestWhichCopyIsLookedAt(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		at         string
		had, tried bool
		want       string
	}{{"", false, false, SharperNone}, {"x", false, false, SharperComing}, {"x", false, true, SharperFailed}, {"x", true, true, ""}} {
		if got := Sharper(OldMap{Sharper: c.at}, c.had, c.tried); got != c.want {
			t.Errorf("%+v says %q", c, got)
		}
	}
}

// FR-065: the closer look fills its room, stays on the picture and offers no way
// where there is none.
func TestLookingCloser(t *testing.T) {
	t.Parallel()
	own, room := image.Pt(4000, 1000), image.Pt(2000, 1600)
	s := Closer.See(own, room)
	if s.Drawn != room || !s.Left || !s.Right || !s.In || !s.Out || s.X != middle {
		t.Errorf("the first look is %+v", s)
	}
	whole := s
	for range 9 {
		whole = whole.Zoomed(-1).See(own, room)
	}
	if whole.Level != 0 || whole.Part != image.Rectangle(image.Rect(0, 0, 4000, 1000)) || whole.Drawn != image.Pt(2000, 500) || whole.Out || whole.Left || whole.Right || whole.Up || whole.Dn {
		t.Errorf("the whole of it is %+v", whole)
	}
	near := s
	for range 9 {
		near = near.Zoomed(1).See(own, room)
	}
	if near.In || float64(near.Drawn.X)/float64(near.Part.Dx()) > Coarsest+0.1 {
		t.Errorf("the closest look is %+v", near)
	}
	corner := near
	for range 40 {
		corner = corner.Moved(-0.5, -0.5).See(own, room)
	}
	if corner.Part.Min != (image.Point{}) || corner.Left || corner.Up || !corner.Right || !corner.Dn {
		t.Errorf("the first corner is %+v", corner)
	}
	for range 80 {
		corner = corner.Moved(0.5, 0.5).See(own, room)
	}
	if corner.Part.Max != own || corner.Right || corner.Dn || !corner.Left || !corner.Up {
		t.Errorf("the last corner is %+v", corner)
	}
	// A copy smaller than its room can still be drawn once larger, not more.
	small := Closer.See(image.Pt(300, 200), room)
	if small.Level != 1 || small.In || !small.Out {
		t.Errorf("a small copy is %+v", small)
	}
}
