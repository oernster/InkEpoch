package domain

import (
	"cmp"
	"slices"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/domain/letters"
)

// Teller is who states how many people a city had; of two for one year the
// first here sizes its dot.
type Teller int

const (
	Buringh Teller = iota
	Chandler
	Modelski
	Tellers
)

// String is the name a page gives a teller.
func (t Teller) String() string { return [Tellers]string{"Buringh", "Chandler", "Modelski"}[t] }

// The ages of a figure in years: up to Fresh its city's dot is solid, up to
// Old it is hollow; past that there is none (FR-041, FR-042).
const (
	Fresh = 50
	Old   = 200
)

// Figure is how many people a source says a city had in a year. None is ever
// worked out from others (FR-043).
type Figure struct {
	Year   Year
	People int
	By     Teller
}

// Stale reports whether f is too old in y for a solid dot (FR-042).
func (f Figure) Stale(y Year) bool { return y.Since(f.Year) > Fresh }

// Sizes are the least people of each size of dot, the largest first (FR-041).
var Sizes = [...]int{1_000_000, 250_000, 100_000, 25_000, 1_000}

// SizeOf is the place in Sizes of a city of some people.
func SizeOf(people int) int {
	i := slices.IndexFunc(Sizes[:], func(least int) bool { return people >= least })
	if i < 0 {
		return len(Sizes) - 1
	}
	return i
}

// City is a place with every figure its sources state, the earliest first and
// those of one year in the order of their tellers. Article titles its page;
// Also are its names in the sources where they are others.
type City struct {
	Name, Article string
	Place         geography.Place
	Also          []string
	Figures       []Figure
}

// Known are the last figures c has in y, those of one year; none when the
// last is older than Old.
func (c City) Known(y Year) []Figure {
	to, _ := slices.BinarySearchFunc(c.Figures, y.Next(), func(f Figure, y Year) int { return cmp.Compare(f.Year, y) })
	if to == 0 || y.Since(c.Figures[to-1].Year) > Old {
		return nil
	}
	from := to - 1
	for from > 0 && c.Figures[from-1].Year == c.Figures[to-1].Year {
		from--
	}
	return c.Figures[from:to]
}

// Nearest is y when c has a figure to show in it, else the year of the figure
// nearest to it.
func (c City) Nearest(y Year) Year {
	if len(c.Known(y)) > 0 {
		return y
	}
	away := func(f Figure) int { return max(y.Since(f.Year), f.Year.Since(y)) }
	return max(FirstYear, slices.MinFunc(c.Figures, func(f, g Figure) int { return cmp.Compare(away(f), away(g)) }).Year)
}

// Dot is a city with the figures it has in a year.
type Dot struct {
	City  int
	Known []Figure
}

// Shown is the figure that sizes d.
func (d Dot) Shown() Figure { return d.Known[0] }

// Layers is what can lie on the atlas's map and the pages beside it. It never
// changes once made.
type Layers struct {
	Cities  []City
	Roads   [RoadSets]RoadSet
	Voyages []Voyage
	OldMaps []OldMap

	folded []string // each city's names as Find reads them
}

// NewLayers readies l to be looked up.
func NewLayers(l Layers) *Layers {
	for _, c := range l.Cities {
		names := c.Name + " " + c.Article
		for _, a := range c.Also {
			names += " " + a
		}
		l.folded = append(l.folded, letters.Fold(names))
	}
	return &l
}

// Find are the cities with a word starting with typed among their names
// (FR-052).
func (l *Layers) Find(typed string) []int { return letters.Find(l.folded, typed) }

// Telling is how many cities have a figure in y.
func (l *Layers) Telling(y Year) (n int) {
	for _, c := range l.Cities {
		if c.Known(y) != nil {
			n++
		}
	}
	return n
}

// In are the cities within b with figures in y, the largest first.
func (l *Layers) In(y Year, b geography.Box) []Dot {
	var out []Dot
	for i, c := range l.Cities {
		x, up := c.Place.Units()
		if x < b.West || x > b.East || up < b.South || up > b.North {
			continue
		}
		if known := c.Known(y); known != nil {
			out = append(out, Dot{City: i, Known: known})
		}
	}
	slices.SortStableFunc(out, func(a, b Dot) int { return cmp.Compare(b.Shown().People, a.Shown().People) })
	return out
}
