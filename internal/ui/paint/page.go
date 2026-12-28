package paint

import (
	"image"
	"image/color"
	"slices"

	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/theme"
)

// Wording of the map page's own buttons.
const (
	appName      = "InkEpoch"
	closerLabel  = "+"
	furtherLabel = "\u2212"
	worldLabel   = "World"
	historyLabel = "This place over time"
	layersLabel  = "Layers"
	figuresLabel = "Its figures"
	largestTitle = "Largest states on this map"
)

// Credits are what About says the atlas ships from others (FR-033).
var Credits = []screens.Credit{
	{Project: "Borders: Cliopatria, one research project's account", Terms: "Seshat project; CC BY 4.0, simplified; creativecommons.org/licenses/by/4.0"},
	{Project: "Coasts: Natural Earth", Terms: "Public domain"},
	{Project: "City figures: Chandler; Modelski; Reba and others, 2016", Terms: "CC BY 4.0, simplified"},
	{Project: "City figures: Eltjo Buringh, 2021", Terms: "CC0"},
	{Project: "Roman roads: Itiner-e", Terms: "CC BY 4.0, simplified; itiner-e.org"},
	{Project: "Roads of the Islamic lands: al-Thurayyā, after Cornu's atlas", Terms: "CC BY 4.0, simplified; althurayya.github.io"},
	{Project: "Roads of northern Europe: Viabundus 2.1", Terms: "CC BY 4.0, simplified; viabundus.eu"},
	{Project: "Voyages, places and words: Wikipedia", Terms: "CC BY-SA 4.0; creativecommons.org/licenses/by-sa/4.0"},
	{Project: "Old maps: Wikimedia Commons", Terms: "each credited on its page"},
}

// Maps draws the map page: one map with its card, its timeline and in portrait
// its largest states; else two compared (FR-001 to FR-006, FR-011, FR-014,
// FR-024), under one map, whose parts are where page says, the key l (FR-044,
// FR-055). leads is what Leads says. It answers the cities
// drawn on that map.
func (p *Painter) Maps(maps []application.Map, page layout.MapPage, l application.Legend, leads [layout.MapButtons]bool) (img *image.RGBA, dots []application.Dot) {
	c := p.newFrame()
	alone := len(maps) == 1
	panels := p.g.Pair[:]
	if alone {
		panels = []layout.Panel{page.Panel}
	}
	for i, m := range maps {
		dots = p.panel(c, panels[i], page, m)
	}
	p.mapButtons(c, panels[len(panels)-1], leads)
	if alone {
		m := maps[0]
		if p.icon != nil {
			c.Picture(p.icon, p.g.Mark)
		}
		c.StyledText(appName, p.g.Name.X, p.g.Name.Y, layout.AppPx, canvas.SerifBold, theme.Black, canvas.Middle)
		c.StyledText(application.Subtitle, p.g.Tag.X, p.g.Tag.Y, layout.TagPx, canvas.SerifItalic, theme.Black, canvas.Middle)
		c.Text(application.Count(m), p.g.Count.X, p.g.Count.Y, layout.ReadPx, false, theme.Black, canvas.Middle)
		p.timeline(c, m.Year)
		p.key(c, page.Key, m.Frame.Zoom, len(dots), len(m.Dots), l)
		if m.Card == nil && m.Roads == nil {
			p.largest(c, m, page.Largest)
		}
	}
	p.credits(c, application.Credits(l, p.g.Width > p.g.Height))
	p.foot(c, screens.NoControl, !alone)
	return c.Img, dots
}

// panel draws a map in its place with its year, its arrows and its card; it
// answers the cities drawn.
func (p *Painter) panel(c canvas.Canvas, pn layout.Panel, page layout.MapPage, m application.Map) (dots []application.Dot) {
	keep := page.Taken()
	for i := range keep {
		keep[i] = keep[i].Add(pn.Map.Min)
	}
	if m.Card != nil && len(keep) == 0 { // two maps compared
		keep = append(keep, pn.Card)
	}
	dots = p.chart(c, pn, m, keep)
	c.Panel(pn.Map, 0, ruleWidth, nil, theme.Black)
	c.Text(m.Year.String(), pn.Year.X, pn.Year.Y, pn.YearPx, true, theme.Black, canvas.Middle)
	screens.Arrow(c, pn.Earlier, -1, m.Earlier)
	screens.Arrow(c, pn.Later, 1, m.Later)
	if m.Card != nil {
		p.card(c, pn, *m.Card)
	}
	return dots
}

func (p *Painter) mapButtons(c canvas.Canvas, pn layout.Panel, leads [layout.MapButtons]bool) {
	const signDrop, wordDrop = 84, 70
	for i, b := range []struct {
		label    string
		px, drop int
	}{
		layout.Closer:  {closerLabel, layout.SignPx, signDrop},
		layout.Further: {furtherLabel, layout.SignPx, signDrop},
		layout.World:   {worldLabel, layout.WorldPx, wordDrop},
		layout.Layers:  {layersLabel, layout.NameLeast, wordDrop},
	}[:pn.Buttons] {
		r := pn.Button(i)
		ground, ink := color.Color(theme.White), screens.InkOf(leads[i])
		if i == layout.Layers {
			ink = theme.Black
			if leads[i] {
				ground, ink = theme.Black, theme.White
			}
		}
		edge := ink
		if ground == theme.Black {
			edge = theme.Black
		}
		c.Panel(r, 0, screens.ButtonEdge, ground, edge)
		c.Text(b.label, r.Min.X+r.Dx()/2, r.Min.Y+b.drop, b.px, true, ink, canvas.Middle)
	}
}

// swatch draws a state's colour.
func swatch(c canvas.Canvas, r image.Rectangle, hue int) {
	c.Panel(r, 0, ruleWidth, theme.Hue(hue), theme.Black)
}

// card draws the card of the place tapped (FR-016, FR-017), else of the city
// (FR-047).
func (p *Painter) card(c canvas.Canvas, pn layout.Panel, card application.Card) {
	const crossUp, reach = 6, 22
	at := pn.CardParts()
	screens.Boxed(c, pn.Card, cardWidth)
	name, under := at.Name, at.Under
	px := layout.ReadPx
	switch {
	case card.City:
		px = layout.CardPx
		if card.Radius > 0 {
			dot(c, at.Dot, card.Radius, card.Hollow)
		}
		screens.Button(c, at.Figures, figuresLabel, px)
		room := at.UnderRight - at.Says.X
		small := largest(c, card.Says, room, layout.SaysPx, layout.KeyPx, canvas.Sans)
		c.Text(text.FitWords(card.Says, c.Fits(room, small, false)), at.Says.X, at.Says.Y, small, false, theme.Black, canvas.Start)
	case card.Recorded:
		swatch(c, at.Swatch, p.atlas.States[p.atlas.Records[card.Record].State].Hue)
	default:
		name.X, under.X = at.Swatch.Min.X, at.Swatch.Min.X
	}
	if card.Topic != "" {
		screens.Button(c, at.Read, application.ReadLabel, px)
	}
	c.Text(text.FitWords(card.Name, c.Fits(at.NameRight-name.X, layout.TitlePx, true)), name.X, name.Y, layout.TitlePx, true, theme.Black, canvas.Start)
	c.Text(text.FitWords(card.Under, c.Fits(at.UnderRight-under.X, layout.ReadPx, false)), under.X, under.Y, layout.ReadPx, false, theme.Black, canvas.Start)
	screens.Button(c, at.History, historyLabel, px)
	mid := at.Close.Min.Add(at.Close.Size().Div(2))
	screens.Cross(c, float64(mid.X), float64(mid.Y+crossUp), reach)
}

// largest lists the largest states on the map under it (FR-006).
func (p *Painter) largest(c canvas.Canvas, m application.Map, at layout.Largest) {
	const side, nameX, nameDrop = 58, 80, 48
	rows := at.Rows
	if len(rows) == 0 {
		return
	}
	c.Text(largestTitle, layout.Margin, at.TitleY, layout.TitlePx, true, theme.Black, canvas.Start)
	for i, record := range m.Records[:min(len(m.Records), len(rows))] {
		r, st := rows[i], p.atlas.States[p.atlas.Records[record].State]
		swatch(c, screens.Rect(r.Min.X, r.Min.Y, side, side), st.Hue)
		c.Text(text.FitWords(st.Name, c.Fits(r.Dx()-nameX, layout.ReadPx, false)), r.Min.X+nameX, r.Min.Y+nameDrop, layout.ReadPx, false, theme.Black, canvas.Start)
	}
}

// timeline draws the line of years with a tick for each year a state starts
// in, the stops named and a marker over the year shown (FR-014).
func (p *Painter) timeline(c canvas.Canvas, y domain.Year) {
	const (
		axisWidth              = 6
		tickTop, tickH, tickW  = 34, 14, 2
		stopTop, stopH, stopW  = 30, 36, 5
		labelDrop              = 104
		tipDrop, markH, markW2 = 42, 46, 26
	)
	t := p.g.Timeline
	upright := func(year domain.Year, top, h, w int) {
		c.Fill(screens.Rect(t.X(year)-w/2, t.Top+top, w, h), theme.Black)
	}
	c.Fill(screens.Rect(t.Left, t.Top+layout.AxisDrop-axisWidth/2, t.Right-t.Left, axisWidth), theme.Black)
	for _, from := range p.starts() {
		upright(from, tickTop, tickH, tickW)
	}
	for _, s := range domain.Stops {
		upright(s, stopTop, stopH, stopW)
		c.Text(domain.StopLabel(s), t.X(s), t.Top+labelDrop, layout.StopPx, false, theme.Black, canvas.Middle)
	}
	x, tip := float64(t.X(y)), float64(t.Top+tipDrop)
	marker := [][2]float64{{x, tip}, {x - markW2, tip - markH}, {x + markW2, tip - markH}}
	c.Polygon(marker, theme.Marker)
	screens.Strokes(c, theme.Black, ruleWidth, append(marker, marker[0]))
}

// starts are the years a record starts in, each once.
func (p *Painter) starts() []domain.Year {
	var out []domain.Year
	for _, r := range p.atlas.Records {
		out = append(out, r.From)
	}
	slices.Sort(out)
	return slices.Compact(out)
}

// credits writes the credits of a page over its foot, a little smaller where
// they need it (FR-011).
func (p *Painter) credits(c canvas.Canvas, said []string) {
	const edge = 20
	for i, y := range p.g.CreditLines(len(said)) {
		px := layout.CreditPx
		for px > layout.NameLeast && c.TextWidth(said[i], px, false) > p.g.Width-edge-edge {
			px--
		}
		c.Text(said[i], p.g.Width/2, y, px, false, theme.Black, canvas.Middle)
	}
}
