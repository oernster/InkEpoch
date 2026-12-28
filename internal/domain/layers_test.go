package domain_test

import (
	"slices"
	"testing"

	"remarkablepro-common/domain/geography"

	"inkepoch/internal/domain"
	"inkepoch/testkit"
)

// Years apart are counted without a year 0.
func TestYearsApart(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		y, o domain.Year
		want int
	}{{1000, 900, 100}, {900, 1000, -100}, {1, -1, 1}, {-1, 1, -1}, {50, -50, 99}, {-300, -500, 200}} {
		if got := c.y.Since(c.o); got != c.want {
			t.Errorf("%s is %d years after %s, want %d", c.y, got, c.o, c.want)
		}
	}
}

// FR-041 to FR-043: a city has its last figures for two hundred years, stale
// after fifty; a figure is never another than one that was given.
func TestWhatIsKnownOfACity(t *testing.T) {
	t.Parallel()
	c := testkit.Layers().Cities[testkit.Ashford]
	for _, w := range []struct {
		y     domain.Year
		known int
		of    domain.Year
		stale bool
	}{{899, 0, 0, false}, {900, 1, 900, false}, {950, 1, 900, false}, {951, 1, 900, true}, {1000, 2, 1000, false}, {1250, 2, 1250, false},
		{1300, 2, 1250, false}, {1301, 2, 1250, true}, {1450, 2, 1250, true}, {1451, 0, 0, false}} {
		known := c.Known(w.y)
		if len(known) != w.known {
			t.Errorf("in %s there are %d figures, want %d", w.y, len(known), w.known)
			continue
		}
		for _, f := range known {
			if f.Year != w.of || f.Stale(w.y) != w.stale || !slices.Contains(c.Figures, f) {
				t.Errorf("in %s the figure is %+v, stale %v", w.y, f, f.Stale(w.y))
			}
		}
	}
	for y, want := range map[domain.Year]domain.Year{800: 900, 1260: 1260, 1600: 1250} {
		if got := c.Nearest(y); got != want {
			t.Errorf("nearest to %s is %s, want %s", y, got, want)
		}
	}
	// A figure from before the atlas's first year leads to that year.
	early := domain.City{Figures: []domain.Figure{{Year: -3700, People: 5000}}}
	if y := early.Nearest(1000); y != domain.FirstYear {
		t.Errorf("a city known in 3700 BCE leads to %s", y)
	}
}

func TestTheSizesOfDots(t *testing.T) {
	t.Parallel()
	for people, want := range map[int]int{23_000_000: 0, 1_000_000: 0, 999_999: 1, 250_000: 1, 100_000: 2, 25_000: 3, 24_999: 4, 1_000: 4, 10: 4} {
		if got := domain.SizeOf(people); got != want {
			t.Errorf("%d people are size %d, want %d", people, got, want)
		}
	}
	if domain.Buringh.String() != "Buringh" || domain.Chandler.String() != "Chandler" || domain.Modelski.String() != "Modelski" {
		t.Error("a teller has another's name")
	}
}

// FR-041, FR-052: the cities on a part of the map, the largest first; those
// a word finds.
func TestTheCitiesOfAYear(t *testing.T) {
	t.Parallel()
	l := testkit.Layers()
	named := func(ds []domain.Dot) (out []int) {
		for _, d := range ds {
			out = append(out, d.City)
		}
		return out
	}
	const u = geography.UnitsPerDegree
	all := geography.Box{West: -180 * u, South: -90 * u, East: 180 * u, North: 90 * u}
	if got := named(l.In(1279, all)); !slices.Equal(got, []int{testkit.Birchwood, testkit.Ashford, testkit.Farwell, testkit.Lakeside}) {
		t.Errorf("in 1279 the cities are %v", got)
	}
	east := geography.Box{West: 40 * u, South: 0, East: 50 * u, North: 10 * u}
	if got := named(l.In(1279, east)); !slices.Equal(got, []int{testkit.Birchwood}) {
		t.Errorf("in the east the cities are %v", got)
	}
	if n := l.Telling(1279); n != 4 {
		t.Errorf("%d cities have a figure in 1279", n)
	}
	if n := l.Telling(200); n != 0 {
		t.Errorf("%d cities have a figure in 200", n)
	}
	for typed, want := range map[string][]int{"ash": {testkit.Ashford}, "esk": {testkit.Ashford}, "city": {testkit.Birchwood}, "zz": nil} {
		if got := l.Find(typed); !slices.Equal(got, want) {
			t.Errorf("%q finds %v, want %v", typed, got, want)
		}
	}
}

// FR-053, FR-054: a set of roads has its years; its small lines wait for a
// closer map.
func TestRoads(t *testing.T) {
	t.Parallel()
	roman := testkit.Layers().Roads[domain.Roman]
	for y, want := range map[domain.Year]bool{-313: false, -312: true, 117: true, 400: true, 401: false} {
		if roman.Covers(y) != want {
			t.Errorf("the roads cover %s: %v", y, !want)
		}
	}
	ways, waits := roman.Ways(domain.CloseIn - 1)
	if !slices.Equal(ways, []domain.Way{domain.MainRoad, domain.SeaLane, domain.River}) || !waits {
		t.Errorf("far out the ways are %v, waiting %v", ways, waits)
	}
	ways, waits = roman.Ways(domain.CloseIn)
	if !slices.Equal(ways, []domain.Way{domain.MainRoad, domain.SecondaryRoad, domain.SeaLane, domain.River}) || waits {
		t.Errorf("close in the ways are %v, waiting %v", ways, waits)
	}
}

// FR-061: the box of a voyage holds every stop that has a place and no other.
func TestTheBoxOfAVoyage(t *testing.T) {
	t.Parallel()
	const u = geography.UnitsPerDegree
	if b := testkit.Layers().Voyages[0].Box(); b != (geography.Box{West: 0, South: -10 * u, East: 30 * u, North: 0}) {
		t.Errorf("the guide's box is %+v", b)
	}
}
