package application

import (
	"image"
	"slices"
	"strings"
	"testing"

	"inkepoch/internal/domain"
	"inkepoch/testkit"
)

const (
	romanLayer    = firstRoadSet + domain.Roman
	islamicLayer  = firstRoadSet + domain.Islamic
	northernLayer = firstRoadSet + domain.Northern
)

// FR-037 to FR-040: nothing lies on the map until it is asked for; what is on
// stays on, over a restart too.
func TestTheLayersAreKept(t *testing.T) {
	t.Parallel()
	m := &memory{}
	d, _ := desk(m)
	if d.Layered() || !d.Legend().Empty() || d.Maps(size)[0].Dots != nil || d.Maps(size)[0].Roads != nil {
		t.Error("something lies on the map unasked")
	}
	d.Set(CitiesLayer, true)
	d.Set(northernLayer, true)
	d.Set(romanLayer, true)
	d.Set(romanLayer, false)
	if !m.Cities || !slices.Equal(m.State.Roads, []string{"northern"}) {
		t.Errorf("kept %+v", m.State)
	}
	d, _ = desk(m)
	p := d.LayersPage()
	if !d.Layered() || p.Under != "What lies on the map of 1279 CE" || p.Voyages != "2 journeys, stop by stop" || p.OldMaps != "3 maps, the oldest of 1279 CE" {
		t.Errorf("after a restart the page is %+v", p)
	}
	if want := []Switch{{Name: "Cities", Says: "4 cities have a figure of 1279 CE or of the 200 years before it.", On: true, Layer: CitiesLayer}}; !slices.Equal(p.Switches, want) {
		t.Errorf("in 1279 the switches are %+v", p.Switches)
	}
	if len(p.Away) != domain.RoadSets || p.Away[0] != (AwayRoads{Name: "Roman roads and sea lanes", Says: "Known for 312 BCE to 400 CE.", Go: "Go to 117", Year: 117}) {
		t.Errorf("in 1279 the sets away are %+v", p.Away)
	}
	d.Go(p.Away[2].Year)
	p = d.LayersPage()
	if want := (Switch{Name: "Roads of northern Europe", Says: "Shown for any year from 1350 to 1650.", On: true, Layer: northernLayer}); len(p.Switches) != 2 || p.Switches[1] != want {
		t.Errorf("in 1500 the switches are %+v", p.Switches)
	}
	d.Set(CitiesLayer, false)
	d.Set(northernLayer, false)
	if d.Layered() {
		t.Error("something is still on")
	}
}

// FR-053 to FR-056: the key says what the roads of the year are, how well they
// are known and that more show closer in; for another year it says which years
// they are of.
func TestTheKeyOfTheRoads(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	d.Set(romanLayer, true)
	d.Set(islamicLayer, true)
	if l := d.Legend(); l.Roads != nil || l.Ways != nil || l.Says != "Roman roads: 312 BCE to 400 CE. Roads of the Islamic lands: 801 to 1000." || l.Empty() {
		t.Errorf("in 1279 the key is %+v", l)
	}
	d.Go(117)
	l := d.Legend()
	if l.Roads == nil || d.Maps(size)[0].Roads != l.Roads || !slices.Equal(l.Ways, []domain.Way{domain.MainRoad, domain.SeaLane, domain.River}) {
		t.Errorf("in 117 the key is %+v", l)
	}
	for _, says := range []string{"conjectured", "from 312 BCE to 400 CE.", "drawn once.", "closer in.", linesAre} {
		if !strings.Contains(l.Says, says) {
			t.Errorf("the key does not say %q: %q", says, l.Says)
		}
	}
	for range domain.CloseIn {
		d.Zoom(size, 1)
	}
	if l := d.Legend(); strings.Contains(l.Says, "closer in") || !slices.Contains(l.Ways, domain.SecondaryRoad) {
		t.Errorf("close in the key is %+v", l)
	}
	d.Go(900)
	if l := d.Legend(); !strings.HasPrefix(l.Says, "These are the roads of the 9th and 10th centuries;") || strings.Contains(l.Says, "closer in") {
		t.Errorf("in 900 the key is %+v", l)
	}
	d.Compare(117)
	if l := d.Legend(); !l.Empty() || d.Maps(size)[0].Roads != nil {
		t.Errorf("two maps compared have a key: %+v", l)
	}
	if WayName(domain.Water) != "River, canal or ferry" || Run(-300, -200) != "300 BCE to 200 BCE" {
		t.Error("a kind of line or a run of years is misnamed")
	}
}

// FR-044 to FR-046, FR-042: the words of the key of the dots.
func TestTheKeyOfTheCities(t *testing.T) {
	t.Parallel()
	for want, c := range map[string][2]int{noCity: {0, 0}, oneCity: {1, 1}, "70 of 1,850 cities drawn: zoom in for more.": {70, 1850}, "0 of 1 cities drawn: zoom in for more.": {0, 1}, "All 24 cities here are drawn.": {24, 24}} {
		if got := CitySays(c[0], c[1]); got != want {
			t.Errorf("%d of %d: %q, want %q", c[0], c[1], got, want)
		}
	}
	var sizes []string
	for i := range domain.Sizes {
		sizes = append(sizes, SizeLabel(i))
	}
	if !slices.Equal(sizes, []string{"1 million", "250,000", "100,000", "25,000", "1,000"}) || HollowSays() != "Hollow: the last figure is 51 to 200 years old." {
		t.Errorf("the key's sizes are %q, hollow is %q", sizes, HollowSays())
	}
}

// FR-011, FR-068: every source on the map is credited under it, in two lines at
// most, in both layouts.
func TestTheCreditsNameWhatIsDrawn(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	names := map[int]string{domain.Roman: "Itiner-e", domain.Islamic: "al-Thurayyā", domain.Northern: "Viabundus"}
	for _, cities := range []bool{false, true} {
		d.Set(CitiesLayer, cities)
		for set := -1; set < domain.RoadSets; set++ {
			d.Go(1279)
			if set >= 0 {
				d.Set(firstRoadSet+set, true)
				d.Go(roadWords[set].Go)
			}
			for _, wide := range []bool{false, true} {
				lines := Credits(d.Legend(), wide)
				all := strings.Join(lines, " ")
				if len(lines) > 2 || !strings.Contains(all, "Borders: Cliopatria") || !strings.Contains(all, "Coasts: Natural Earth") {
					t.Errorf("set %d, cities %v: the credits are %q", set, cities, lines)
				}
				if strings.Contains(all, "Chandler and Modelski (Reba and others, 2016), CC BY 4.0; Buringh, CC0.") != cities {
					t.Errorf("set %d, cities %v: the figures' credit is wrong: %q", set, cities, lines)
				}
				for i, name := range names {
					if strings.Contains(all, name+", CC BY 4.0") != (i == set) && strings.Contains(all, name) != (i == set) {
						t.Errorf("set %d, cities %v: %s is wrongly credited: %q", set, cities, name, lines)
					}
				}
				// Grey land is nothing recorded only while the states have colours.
				if strings.Contains(all, greyCredit) != (set < 0) {
					t.Errorf("set %d, cities %v: the words on grey are wrong: %q", set, cities, lines)
				}
			}
			if set >= 0 {
				d.Set(firstRoadSet+set, false)
			}
		}
	}
}

// FR-041, FR-042, FR-047: the dots drawn; a tap on one, else near it, shows its
// card; one on the land beside does not.
func TestTheDots(t *testing.T) {
	t.Parallel()
	d, _ := desk(&memory{})
	d.Set(CitiesLayer, true)
	dots := d.Maps(size)[0].Dots
	want := []Dot{
		{City: testkit.Birchwood, At: pixel(d, 45, 5), Radius: Radii[1], Hollow: true}, {City: testkit.Ashford, At: pixel(d, 10, 10), Radius: Radii[3]},
		{City: testkit.Farwell, At: pixel(d, 0, 35), Radius: Radii[4], Hollow: true}, {City: testkit.Lakeside, At: pixel(d, 13, 10), Radius: Radii[4]},
	}
	if len(dots) != len(want) {
		t.Fatalf("the dots are %+v", dots)
	}
	for i, p := range dots {
		if Away(p.At, want[i].At) > 2 {
			t.Errorf("dot %d is at %v, want %v", i, p.At, want[i].At)
		}
		if p.At = want[i].At; p != want[i] {
			t.Errorf("dot %d is %+v, want %+v", i, p, want[i])
		}
	}
	tap := func(by image.Point) { d.Tap(0, size, dots[3].At.Add(by), dots...) }
	tap(image.Pt(20, 0))
	if c, ok := d.City(); !ok || c.Name != "Lakeside" {
		t.Errorf("a tap beside Lakeside chose %q", c.Name)
	}
	if again := d.Maps(size)[0]; again.Dots[0].City != testkit.Lakeside || !again.Dots[0].Chosen || again.Card.Name != "Lakeside" {
		t.Errorf("the city chosen is not first: %+v", again.Dots)
	}
	tap(image.Pt(40, 0))
	if _, ok := d.City(); ok || !d.Maps(size)[0].Card.Recorded {
		t.Error("a tap away from every dot chose a city, else no state")
	}
	d.Tap(0, size, dots[1].At, dots...)
	if c, _ := d.City(); c.Name != "Ashford" {
		t.Errorf("a tap on Ashford chose %q", c.Name)
	}
	d.Set(CitiesLayer, false)
	if m := d.Maps(size)[0]; m.Card != nil || m.Dots != nil {
		t.Error("a city's card stayed without the cities")
	}
	// A dot that the map's edge would cut is not drawn.
	d.Set(CitiesLayer, true)
	for range 3 {
		d.Zoom(size, 1)
	}
	d.Drag(size, image.Pt(0, 1000))
	p := pixel(d, 0, 35)
	d.Drag(size, image.Pt(4-p.X, 0))
	if at := pixel(d, 0, 35); at.X < 0 || at.X >= Radii[4] || at.Y < 0 || at.Y > size.Y {
		t.Fatalf("Farwell is at %v, not at the edge", at)
	}
	for _, dot := range d.Maps(size)[0].Dots {
		if dot.City == testkit.Farwell {
			t.Errorf("a dot at the edge is drawn at %v", dot.At)
		}
	}
}
