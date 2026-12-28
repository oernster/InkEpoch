package layout

import (
	"image"

	"inkepoch/internal/domain"
)

// Shows is what stands on the page of one map beside it: no card, that of a
// place or that of a city.
type Shows int

const (
	NoCard Shows = iota
	PlaceCard
	CityCard
)

// MapPage is where the page of one map has its parts: the map with its card,
// Shows what it does, the top left corner of the key under it and in portrait the largest states
// under that, with no rows where there is no room.
type MapPage struct {
	Panel
	Shows   Shows
	Key     image.Point
	Largest Largest
}

const (
	keyDropWide = 6  // from a landscape map's foot to its key
	keyDropTall = 20 // from a portrait map's
	keyEdgeTall = 60
	cardGap     = 12
	cityWide    = 1280
	cityTall    = 412
	cardFoot    = 1712 // the lowest a card or a key goes in portrait
	largestDrop = 64   // from the key's foot to the baseline of the title
)

// KeyWidth is how wide the key under the map is.
func (g Geometry) KeyWidth() int {
	if g.wide() {
		return g.Width - Margin - Margin
	}
	return g.Width - keyEdgeTall - keyEdgeTall
}

func (g Geometry) wide() bool { return g.Width > g.Height }

// Taken are the places of the map that its card and its buttons cover, from its
// corner: nothing is named or marked there.
func (p MapPage) Taken() (out []image.Rectangle) {
	for i := range p.Buttons {
		out = append(out, p.Button(i).Sub(p.Map.Min))
	}
	if p.Shows != NoCard {
		out = append(out, p.Card.Sub(p.Map.Min))
	}
	return out
}

// CreditLines are the baselines of so many lines of credits over the foot of
// any page.
func (g Geometry) CreditLines(n int) []int {
	switch {
	case g.wide() && n == 1:
		return []int{1424}
	case g.wide():
		return []int{1410, 1448}
	case n == 1:
		return []int{1964}
	}
	return []int{1922, 1964}
}

// Page places the page of one map with a key tall pixels high, none when it is
// 0. The landscape map gives up what the key takes; the portrait one does so
// only where the card would have no room.
func (g Geometry) Page(tall int, shows Shows) MapPage {
	p := MapPage{Panel: g.Single, Shows: shows, Largest: g.Largest}
	p.City = shows == CityCard
	if g.wide() {
		if tall > 0 {
			p.Map.Max.Y -= tall + keyDropWide
		}
		p.Key = image.Pt(Margin, p.Map.Max.Y+keyDropWide)
		p.Card = p.Card.Add(image.Pt(0, p.Map.Max.Y-g.Single.Map.Max.Y))
		if p.City {
			p.Card = rect(Margin, p.Map.Max.Y-cardGap-cityTall, cityWide, cityTall)
		}
		return p
	}
	if tall == 0 {
		return p
	}
	foot := p.Map.Max.Y + keyDropTall + tall // the key's
	least := foot
	if shows != NoCard {
		least += cardGap + p.Card.Dy()
	}
	if over := least - cardFoot; over > 0 {
		p.Map.Max.Y -= over
		foot -= over
	}
	p.Key = image.Pt(keyEdgeTall, p.Map.Max.Y+keyDropTall)
	p.Card = p.Card.Add(image.Pt(0, max(0, foot+cardGap-p.Card.Min.Y)))
	p.Largest = g.largestFrom(foot + largestDrop)
	return p
}

// largestFrom places as many of the largest states' rows as there is room for
// under a title at titleY, in two columns.
func (g Geometry) largestFrom(titleY int) Largest {
	const (
		drop    = 32
		step    = 86
		columns = 2
		column  = 780
		width   = 750
	)
	out, top := Largest{TitleY: titleY}, titleY+drop
	rows := min(domain.Largest/columns, max(0, cardFoot-top)/step)
	for i := range rows * columns {
		out.Rows = append(out.Rows, rect(Margin+i/rows*column, top+i%rows*step, width, step))
	}
	return out
}

// cityParts are the parts of a city's card.
func (p Panel) cityParts(c Card) Card {
	const (
		dotX, dotY = 60, 64
		saysDrop   = 58
		edge, gap  = 30, 24
		wideTop    = 276
		wideH      = 104
		tallTop    = 330
		tallH      = 110
	)
	r := p.Card
	c.Dot = r.Min.Add(image.Pt(dotX, dotY))
	c.Says = c.Under.Add(image.Pt(0, saysDrop))
	top, high, widths := wideTop, wideH, [...]int{284, 365, 523}
	if p.Tall {
		top, high, widths = tallTop, tallH, [...]int{360, 440, 632}
	}
	x := r.Min.X + edge
	for i, at := range []*image.Rectangle{&c.Figures, &c.Read, &c.History} {
		*at = rect(x, r.Min.Y+top, widths[i], high)
		x += widths[i] + gap
	}
	return c
}
