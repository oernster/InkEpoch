package application

import (
	"cmp"
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/domain/geography"

	"inkepoch/internal/domain"
)

// Radii are those of the dots in pixels, by the size of a city (FR-041).
var Radii = [len(domain.Sizes)]int{24, 19, 14, 10, 6}

const (
	finger = 36 // how far from a small dot's middle a tap still counts as on it
	// noCityChosen is the number of the city chosen when none is.
	noCityChosen = -1
	// cityZoom is the least a city found is shown at.
	cityZoom = 3
)

// Dot is a city to be marked on a map: where its middle is, how large it is and
// whether its last figure is old (FR-041, FR-042).
type Dot struct {
	City   int
	At     image.Point
	Radius int
	Hollow bool
	Chosen bool
}

// Away is how far apart two places of a map are.
func Away(p, q image.Point) float64 { return math.Hypot(float64(p.X-q.X), float64(p.Y-q.Y)) }

// dots are the cities with a figure on the map f draws, the one chosen first,
// then the largest.
func (d *Desk) dots(f geography.Frame, y domain.Year) (out []Dot) {
	for _, k := range d.Layers.In(y, f.Box()) {
		x, down := f.Pixel(d.Layers.Cities[k.City].Place)
		p := Dot{City: k.City, At: image.Pt(int(math.Round(x)), int(math.Round(down))), Radius: Radii[domain.SizeOf(k.Shown().People)],
			Hollow: k.Shown().Stale(y), Chosen: k.City == d.city}
		if !p.At.In(image.Rect(0, 0, f.Width, f.Height).Inset(p.Radius)) {
			continue
		}
		if p.Chosen {
			out = slices.Insert(out, 0, p)
		} else {
			out = append(out, p)
		}
	}
	return out
}

// at is the city whose dot, of those drawn, is at a pixel; negative for none.
func at(drawn []Dot, pixel image.Point) int {
	best, near := noCityChosen, 0.0
	for _, p := range drawn {
		if off := Away(p.At, pixel); off <= max(finger, float64(p.Radius)) && (best < 0 || off < near) {
			best, near = p.City, off
		}
	}
	return best
}

// City is the city chosen; false when none is.
func (d *Desk) City() (domain.City, bool) {
	if d.city == noCityChosen {
		return domain.City{}, false
	}
	return d.Layers.Cities[d.city], true
}

// choose marks a city and shows its card.
func (d *Desk) choose(city int) {
	p := d.Layers.Cities[city].Place
	d.city, d.place = city, &p
}

// The words of a city's card (FR-047, FR-048).
const (
	aboutForm    = "About %s people in %s"
	ownForm      = "%s's figure"
	thisIs       = "This is " // left out where two others follow
	saysForm     = "%s says %s"
	noFigure     = "No figure for this year"
	nearestForm  = "The nearest is of %s."
	joinsTellers = "'s and "
	saysToo      = ", %s %s" // of a second, in short
)

// cityCard is the card of the city chosen in y.
func (d *Desk) cityCard(y domain.Year) *Card {
	c := d.Layers.Cities[d.city]
	card := &Card{Place: c.Place, City: true, Name: c.Name, Topic: c.Article, Under: noFigure}
	known := c.Known(y)
	if len(known) == 0 {
		card.Says = fmt.Sprintf(nearestForm, c.Nearest(y))
		return card
	}
	shown := known[0]
	card.Radius, card.Hollow = Radii[domain.SizeOf(shown.People)], shown.Stale(y)
	card.Under = fmt.Sprintf(aboutForm, People(shown.People), shown.Year)
	card.Says = tellers(known)
	return card
}

// tellers says whose figure is shown and what others say of the same year.
func tellers(known []domain.Figure) string {
	var same []string
	others := ""
	for _, f := range known {
		if f.People == known[0].People {
			same = append(same, f.By.String())
		} else {
			form := saysToo
			if others == "" {
				form = "; " + saysForm
			}
			others += fmt.Sprintf(form, f.By, People(f.People))
		}
	}
	says := fmt.Sprintf(ownForm, strings.Join(same, joinsTellers)) + others + "."
	if len(known)-len(same) < 2 {
		says = thisIs + says
	}
	return says
}

// ShowCity shows a city found, with its card, in the year showing when it has
// a figure for it, else in the year of its nearest (FR-052).
func (d *Desk) ShowCity(city int) {
	c := d.Layers.Cities[city]
	d.cities = true
	d.choose(city)
	d.view = domain.World.Usable(geography.View{Middle: c.Place, Zoom: max(d.view.Zoom, cityZoom)})
	d.Go(c.Nearest(d.years[d.own]))
}

// Chart is where a city's figures stand: the years along the foot from From to
// To, the people up the side from ten to the Low to ten to the High, each step
// ten times the one below.
type Chart struct {
	From, To  float64
	Low, High int
	Ticks     []domain.Year
}

// Figures is every figure of a city (FR-049). Chart is nil when there is one
// alone (FR-050).
type Figures struct {
	Title, Article string
	Rows           []domain.Figure
	Chart          *Chart
	// Tellers are whose figures these are, each once.
	Tellers []domain.Teller
}

// The words of the page of figures.
const (
	FiguresUnder = "How many people lived there"
	FiguresNote  = "Each step up the side is ten times the one below. No line joins the marks: what lay between them is not known."
	FiguresFrom  = peopleCredit
)

// Figures are those of the city chosen.
func (d *Desk) Figures() Figures {
	c, _ := d.City()
	out := Figures{Title: c.Name, Article: c.Article, Rows: c.Figures}
	for t := range domain.Tellers {
		if slices.ContainsFunc(c.Figures, func(f domain.Figure) bool { return f.By == t }) {
			out.Tellers = append(out.Tellers, t)
		}
	}
	if len(c.Figures) > 1 {
		out.Chart = chart(c.Figures)
	}
	return out
}

const (
	ten    = 10
	margin = 0.04 // of the years, left empty at each side
)

func chart(of []domain.Figure) *Chart {
	people := func(a, b domain.Figure) int { return cmp.Compare(a.People, b.People) }
	first, last := float64(of[0].Year), float64(of[len(of)-1].Year)
	side := max(1, (last-first)*margin)
	c := &Chart{From: first - side, To: last + side,
		Low:  int(math.Floor(math.Log10(float64(slices.MinFunc(of, people).People)))),
		High: int(math.Ceil(math.Log10(float64(slices.MaxFunc(of, people).People))))}
	c.High = max(c.High, c.Low+1)
	c.Ticks = ticks(c.From, c.To)
	return c
}

// ticks are round years between two, few enough for their labels.
func ticks(from, to float64) (out []domain.Year) {
	most := 7
	if from < 0 { // a label with its era is twice as long
		most = 5
	}
	for _, step := range []int{1, 2, 5, 10, 20, 50, 100, 200, 500, 1000, 2000} {
		if int((to-from)/float64(step))+1 > most {
			continue
		}
		for y := int(math.Ceil(from/float64(step))) * step; float64(y) <= to; y += step {
			out = append(out, domain.Year(cmp.Or(y, 1)))
		}
		break
	}
	return out
}

// At is where a figure stands: how far along the chart and how far up it, from
// 0 to 1.
func (c Chart) At(f domain.Figure) (along, up float64) {
	return c.Along(f.Year), (math.Log10(float64(f.People)) - float64(c.Low)) / float64(c.High-c.Low)
}

// Along is how far along the chart a year stands.
func (c Chart) Along(y domain.Year) float64 { return (float64(y) - c.From) / (c.To - c.From) }

// Levels are the people at each step up the side, the least first.
func (c Chart) Levels() (out []int) {
	for p := c.Low; p <= c.High; p++ {
		out = append(out, int(math.Pow10(p)))
	}
	return out
}
