package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/theme"
)

const (
	headPx = 46 // of a part of a page
	itemPx = 48
	sayPx  = 36
)

// Layers draws the page of what lies on the map and of the pages beside it
// (FR-038, FR-039, FR-057).
func (p *Painter) Layers(l application.LayersPage) Drawn {
	const (
		top               = 190
		headDrop          = 20
		first             = 60
		nameDrop, sayDrop = 46, 96
		sayStep           = 44
		words             = 470 // kept clear of a row's words for its buttons
		pick, pickStep    = 195, 205
		buttonDrop, high  = 10, 100
		apart             = 20
		awayHead          = 30
		awayFirst         = 66
		awayRule, awayRow = 130, 146
		boxW, boxH        = 1000, 160
		boxStep           = 190
	)
	s := p.sheet(application.LayersTitle, l.Under, "")
	x, wide, y := pageMargin, p.g.Width-pageMargin-pageMargin, top
	right := x + wide - 400
	head := func(says string, drop int) {
		s.Words(says, image.Pt(x, y+drop), wide, headPx, canvas.SansBold)
	}
	named := func(name, says string, lines int) {
		s.Words(name, image.Pt(x, y+nameDrop), wide-words, itemPx, canvas.SansBold)
		s.Block(says, image.Pt(x, y+sayDrop), wide-words, sayStep, lines, sayPx, canvas.Sans)
	}
	head(application.ShownTitle, headDrop)
	y += first
	ruleDrop, row, lines := of(p, 140, 184), of(p, 156, 200), of(p, 1, 2)
	for _, w := range l.Switches {
		named(w.Name, w.Says, lines)
		s.button(screens.Rect(right, y+buttonDrop, pick, high), onLabel, buttonPx, w.On, Switch, SwitchAt(w.Layer, true))
		s.button(screens.Rect(right+pickStep, y+buttonDrop, pick, high), offLabel, buttonPx, !w.On, Switch, SwitchAt(w.Layer, false))
		s.rule(x, y+ruleDrop, wide)
		y += row
	}
	y += apart
	head(application.AwayTitle, awayHead)
	y += awayFirst
	for _, a := range l.Away {
		named(a.Name, a.Says, 1)
		s.button(screens.Rect(right, y+buttonDrop, wide+x-right, high), a.Go, buttonPx, false, Year, int(a.Year))
		s.rule(x, y+awayRule, wide)
		y += awayRow
	}
	y += apart
	head(application.PagesTitle, awayHead)
	y += first
	across, down := of(p, boxW+layout.Margin, 0), of(p, 0, boxStep)
	box := screens.Rect(x, y, of(p, boxW, wide), boxH)
	s.box(box, application.VoyagesTitle, l.Voyages, Voyages)
	s.box(box.Add(image.Pt(across, down)), application.OldMapsTitle, l.OldMaps, OldMaps)
	if p.wide() {
		s.credit(application.NoSource)
	} else {
		s.credit(screens.Wrapped(s.Canvas, application.NoSource, wide*2/3, 2, layout.CreditPx, canvas.Sans)...)
	}
	s.foot(way{toMapLabel, Back, 0})
	return s.drawn()
}

// box draws a large button that names a page and says what is on it.
func (s *sheet) box(r image.Rectangle, name, says string, act Act) {
	const (
		inset             = 40
		nameDrop, sayDrop = 72, 126
		namePx, sayPx     = 52, 38
		back, half, tip   = 80, 32, 34
		signs             = 100
	)
	screens.Boxed(s.Canvas, r, cardWidth)
	room := r.Dx() - inset - signs
	s.Words(name, r.Min.Add(image.Pt(inset, nameDrop)), room, namePx, canvas.SansBold)
	s.Words(says, r.Min.Add(image.Pt(inset, sayDrop)), room, sayPx, canvas.Sans)
	x, y := float64(r.Max.X-back), float64(r.Min.Y+r.Dy()/2)
	s.Polygon([][2]float64{{x, y - half}, {x + tip, y}, {x, y + half}}, theme.Black)
	s.Spot(r, act, 0)
}

// Voyages draws the list of journeys (FR-058).
func (p *Painter) Voyages(rows []application.VoyageRow) Drawn {
	const (
		nameDrop, wayDrop = 56, 106
		namePx            = 50
		rowRule           = 126
		words             = 0.68 // of the width
	)
	s := p.sheet(application.VoyagesTitle, application.VoyagesUnder, "")
	x, wide := pageMargin, p.g.Width-pageMargin-pageMargin
	y, step := pageTop, of(p, 138, 186)
	room := int(words * float64(wide))
	for i, r := range rows {
		s.Words(r.Name, image.Pt(x, y+nameDrop), room, namePx, canvas.SansBold)
		s.Words(r.Way, image.Pt(x, y+wayDrop), room, sayPx, canvas.Sans)
		s.Text(r.When, x+wide, y+nameDrop, itemPx, false, theme.Black, canvas.End)
		s.Text(r.Stops, x+wide, y+wayDrop, sayPx, false, theme.Black, canvas.End)
		s.rule(x, y+rowRule+of(p, 0, 26), wide)
		s.Spot(screens.Rect(x, y, wide, step), Voyage, i)
		y += step
	}
	s.credited(application.VoyageStops, application.VoyageGuide)
	s.foot(way{fmt.Sprintf(backForm, application.LayersTitle), Back, 0}, way{mapLabel, ToMap, 0})
	return s.drawn()
}
