package paint

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/theme"
)

// table is where the figures are listed: rows down of each of its columns.
type table struct {
	at              image.Point
	wide, columns   int
	rows, step      int
	yearPx, titlePx int
}

func (p *Painter) table(charted bool) table {
	t := of(p, table{at: image.Pt(1340, 200), wide: 780, columns: 1, rows: 15, step: 66}, table{at: image.Pt(60, 1225), wide: 1500, columns: 2, rows: 9, step: 62})
	t.yearPx, t.titlePx = 40, 36
	if !charted { // alone in the middle
		t.columns = 1
		t.wide = 780
		t.at = image.Pt((p.g.Width-t.wide)/2, 200)
	}
	return t
}

// Figures draws a page of a city's figures: the chart, none for one figure
// alone, then the table of them (FR-049, FR-050).
func (p *Painter) Figures(f application.Figures, page int, note string) Drawn {
	s := p.sheet(f.Title, application.FiguresUnder, note)
	if f.Chart != nil {
		s.figures(f, of(p, screens.Rect(250, 200, 1010, 940), screens.Rect(270, 190, 1290, 740)))
	}
	t := p.table(f.Chart != nil)
	per := t.rows * t.columns
	from, to := screens.OnPage(len(f.Rows), per, page)
	s.listed(t, f.Rows[from:to])
	s.pages(page, screens.Pages(len(f.Rows), per))
	s.credit(application.FiguresFrom)
	s.foot(way{toMapLabel, Back, 0}, way{application.ReadLabel, Read, 0})
	return s.drawn()
}

// FiguresPages is how many pages the table of n figures takes.
func (p *Painter) FiguresPages(n int) int {
	t := p.table(n > 1)
	return screens.Pages(n, t.rows*t.columns)
}

const (
	yearTitle   = "Year"
	peopleTitle = "People"
	sourceTitle = "Source"
)

func (s *sheet) listed(t table, rows []domain.Figure) {
	const (
		between   = 60
		ruleDrop  = 14
		firstDrop = 62
		rowRule   = 16
		people    = 0.66 // of a column's width, where the people end
		heavy     = 4
	)
	wide := (t.wide - between*(t.columns-1)) / t.columns
	reach := int(people * float64(wide))
	for i := range t.columns {
		x := t.at.X + i*(wide+between)
		s.Text(yearTitle, x, t.at.Y, t.titlePx, true, theme.Black, canvas.Start)
		s.Text(peopleTitle, x+reach, t.at.Y, t.titlePx, true, theme.Black, canvas.End)
		s.Text(sourceTitle, x+wide, t.at.Y, t.titlePx, true, theme.Black, canvas.End)
		s.Fill(screens.Rect(x, t.at.Y+ruleDrop, wide, heavy), theme.Black)
	}
	for i, f := range rows {
		x, y := t.at.X+i/t.rows*(wide+between), t.at.Y+firstDrop+i%t.rows*t.step
		s.Text(f.Year.String(), x, y, t.yearPx, false, theme.Black, canvas.Start)
		s.Text(application.People(f.People), x+reach, y, t.yearPx, true, theme.Black, canvas.End)
		s.Text(f.By.String(), x+wide, y, t.titlePx, false, theme.Black, canvas.End)
		s.rule(x, y+rowRule, wide)
	}
}

// figures draws the chart in r, then under it whose marks are which and how it
// is read.
func (s *sheet) figures(f application.Figures, r image.Rectangle) {
	const (
		axis                = 5
		tick, tickWide      = 14, 4
		labelGap, labelRise = 16, 12
		labelDrop           = 52
		keyDrop, keyBase    = 92, 34
		keyMark, keyWords   = 22, 28
		keyGap              = 60
		noteDrop, noteStep  = 88, 44
		noteMost, left      = 3, 60
	)
	ch := f.Chart
	for i, n := range ch.Levels() {
		y := r.Max.Y - i*r.Dy()/(ch.High-ch.Low)
		s.rule(r.Min.X, y, r.Dx())
		s.Text(application.Round(n), r.Min.X-labelGap, y+labelRise, layout.KeyPx, false, theme.Black, canvas.End)
	}
	for _, y := range ch.Ticks {
		x := r.Min.X + int(ch.Along(y)*float64(r.Dx()))
		s.Fill(screens.Rect(x-tickWide/2, r.Max.Y, tickWide, tick), theme.Black)
		s.Text(domain.StopLabel(y), x, r.Max.Y+labelDrop, layout.KeyPx, false, theme.Black, canvas.Middle)
	}
	s.Fill(screens.Rect(r.Min.X, r.Max.Y-axis/2, r.Dx(), axis), theme.Black)
	s.Fill(screens.Rect(r.Min.X-axis/2, r.Min.Y, axis, r.Dy()), theme.Black)
	for _, row := range f.Rows {
		along, up := ch.At(row)
		s.mark(float64(r.Min.X)+along*float64(r.Dx()), float64(r.Max.Y)-up*float64(r.Dy()), row.By)
	}
	x, top := left, r.Max.Y+keyDrop
	for _, t := range f.Tellers {
		s.mark(float64(x+keyMark), float64(top+keyMark), t)
		x = s.Text(t.String(), x+keyMark+keyWords, top+keyBase, layout.StopPx, false, theme.Black, canvas.Start) + keyGap
	}
	s.Block(application.FiguresNote, image.Pt(left, top+noteDrop), r.Max.X-left, noteStep, noteMost, layout.KeyPx, canvas.Sans)
}

// mark draws a figure's mark: its shape tells whose it is as well as its
// colour does.
func (s *sheet) mark(x, y float64, by domain.Teller) {
	const (
		disc, edge = 12, 3
		square     = 11
		point      = 17
	)
	ink := theme.Tellers[by]
	outline := [][2]float64{{x, y - point}, {x + point, y}, {x, y + point}, {x - point, y}, {x, y - point}}
	switch by {
	case domain.Chandler:
		s.Disc(x, y, disc+1, theme.Black)
		s.Disc(x, y, disc+1-edge, ink)
		return
	case domain.Buringh:
		outline = [][2]float64{{x - square, y - square}, {x + square, y - square}, {x + square, y + square}, {x - square, y + square}, {x - square, y - square}}
	}
	s.Polygon(outline, ink)
	screens.Strokes(s.Canvas, theme.Black, edge, outline)
}
