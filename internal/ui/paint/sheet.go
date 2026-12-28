package paint

import (
	"fmt"
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"

	"inkepoch/internal/application"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/theme"
)

// Act is what a tap on a page of its own asks for.
type Act int

const (
	Back Act = iota // to the page this one was opened from
	ToMap
	Switch // a layer; At is that of SwitchAt
	Year   // the year At, staying on the page
	World  // the map of the year At
	Voyages
	Voyage
	Stop
	OldMaps
	OldMap
	Closer
	Read
	Turn // to the page At
	In
	Out
	Whole
	Left
	Right
	Up
	Down
)

// SwitchAt is a layer put on, else off, as one number; Switched is what it
// says.
func SwitchAt(layer int, on bool) int {
	at := layer * 2
	if on {
		at++
	}
	return at
}

func Switched(at int) (layer int, on bool) { return at / 2, at%2 == 1 }

// Drawn is a page drawn with what answers a tap on it. Cut are its words that
// had no room; Seen is the part of an old map looked at.
type Drawn struct {
	Frame *image.RGBA
	Spots []spots.Spot[Act]
	Cut   []string
	Seen  application.Seen
}

// Hit is what the tap at a pixel asks for.
func (d Drawn) Hit(at image.Point) (spots.Spot[Act], bool) {
	return spots.Hit(d.Spots, at, func(Act) bool { return false })
}

// Labels of the ways to and from a page.
const (
	toMapLabel   = "Back to the map"
	backForm     = "Back to %s"
	mapLabel     = "Map"
	closerWord   = "Look closer"
	pageForm     = "Page %d of %d"
	onLabel      = "On"
	offLabel     = "Off"
	pagePx       = 44
	buttonPx     = 46
	pageMargin   = 60
	arrowWide    = 130
	arrowTall    = 90
	pagerReach   = 740 // from the right edge to the left arrow
	pagerMiddle  = 370
	pagerDrop    = 62
	pageTop      = 150
	pagerTopWide = 1300
	pagerTopTall = 1828
)

// sheet is a page being drawn.
type sheet struct {
	spots.Sheet[Act]
	p *Painter
}

func (p *Painter) sheet(title, under, note string) *sheet {
	const (
		mark, markTop     = 100, 14
		titleY, underY    = 68, 112
		titlePx, underPx  = 60, 32
		titleRoom, noteAt = 400, 320
		rule              = 128
	)
	s := &sheet{Sheet: spots.Sheet[Act]{Canvas: p.newFrame()}, p: p}
	if p.about.Mark != nil {
		size := canvas.Inside(p.about.Mark.Bounds().Size(), image.Pt(mark, mark))
		s.Picture(p.about.Mark, screens.Rect(layout.Margin, markTop, size.X, size.Y))
	}
	mid := p.g.Width / 2
	s.middle(title, image.Pt(mid, titleY), p.g.Width-titleRoom, titlePx, layout.ReadPx, canvas.SerifBold, false)
	if note != "" {
		s.middle(note, image.Pt(mid, underY), p.g.Width-noteAt, underPx, layout.NameLeast, canvas.SansBold, true)
	} else {
		s.middle(under, image.Pt(mid, underY), p.g.Width-noteAt, underPx, layout.NameLeast, canvas.SerifItalic, false)
	}
	s.Fill(image.Rect(0, rule, p.g.Width, rule+ruleWidth), theme.Black)
	return s
}

func (s *sheet) drawn() Drawn { return Drawn{Frame: s.Img, Spots: s.Spots, Cut: s.Cut} }

// size is the largest size of words from px down to least that room holds; the
// words are told as cut when none does.
func (s *sheet) size(words string, room, px, least int, st canvas.Style) int {
	px = largest(s.Canvas, words, room, px, least, st)
	if s.StyledWidth(words, px, st) > room {
		s.Cut = append(s.Cut, words)
	}
	return px
}

// largest is the largest size from px down to least at which room holds words,
// least where none does.
func largest(c canvas.Canvas, words string, room, px, least int, st canvas.Style) int {
	for px > least && c.StyledWidth(words, px, st) > room {
		px--
	}
	return px
}

// middle writes words about at, smaller where they need it; red is a note's.
func (s *sheet) middle(words string, at image.Point, room, px, least int, st canvas.Style, red bool) {
	ink := theme.Black
	if red {
		ink = theme.Note
	}
	s.StyledText(words, at.X, at.Y, s.size(words, room, px, least, st), st, ink, canvas.Middle)
}

// button draws a button whose label shrinks to fit; on is one that stands out.
func (s *sheet) button(r image.Rectangle, label string, px int, on bool, act Act, at int) {
	const inside = 20
	px = s.size(label, r.Dx()-inside, px, layout.KeyPx, canvas.SansBold)
	if on {
		screens.ButtonOn(s.Canvas, r, label, px)
	} else {
		screens.Button(s.Canvas, r, label, px)
	}
	s.Spot(r, act, at)
}

// way is a button of a page's foot.
type way struct {
	label string
	act   Act
	at    int
}

// foot draws the foot of a page of its own: the way back, what else it leads
// to, then the menu's button.
func (s *sheet) foot(of ...way) {
	const (
		drop, high   = 24, 108
		gap          = 24
		loose, tight = 60, 50
		most         = 90
	)
	g, px := s.p.g, buttonPx
	s.Fill(image.Rect(0, g.NavRule, g.Width, g.NavRule+ruleWidth), theme.Black)
	room := g.MenuControl.Min.X - layout.Margin - gap*len(of)
	var wide []int
	measure := func(px, around int) (sum int) {
		wide = wide[:0]
		for _, w := range of {
			wide = append(wide, s.TextWidth(w.label, px, true)+around)
			sum += wide[len(wide)-1]
		}
		return sum
	}
	sum := measure(px, loose)
	for sum > room {
		px--
		sum = measure(px, tight)
	}
	more, x := min(most, (room-sum)/len(of)), layout.Margin
	for i, w := range of {
		s.button(screens.Rect(x, g.NavRule+drop, wide[i]+more, high), w.label, px, false, w.act, w.at)
		x += wide[i] + more + gap
	}
	screens.MenuControl(s.Canvas, g.MenuControl)
}

// pager draws an arrow to the page before and one to that after, where there
// is one, with says between them.
func (s *sheet) pager(says string, at, of int, act Act) {
	edge, top := s.p.g.Width-pageMargin, pagerTopTall
	if s.p.wide() {
		edge, top = s.p.g.Width-layout.Margin, pagerTopWide
	}
	s.Text(says, edge-pagerMiddle, top+pagerDrop, pagePx, true, theme.Black, canvas.Middle)
	if at > 0 {
		s.Arrow(screens.Rect(edge-pagerReach, top, arrowWide, arrowTall), -1, true, act, at-1)
	}
	if at < of-1 {
		s.Arrow(screens.Rect(edge-arrowWide, top, arrowWide, arrowTall), 1, true, act, at+1)
	}
}

// pages draws the pager of a list of pages, none for one alone.
func (s *sheet) pages(page, of int) {
	if of > 1 {
		s.pager(fmt.Sprintf(pageForm, page+1, of), page, of, Turn)
	}
}

// credit writes the page's credits, told as cut when they have no room.
func (s *sheet) credit(said ...string) {
	const edge = 40
	for _, words := range said {
		s.size(words, s.p.g.Width-edge, layout.CreditPx, layout.NameLeast, canvas.Sans)
	}
	s.p.credits(s.Canvas, said)
}

// credited writes two credits on one line where they fit it, else on two.
func (s *sheet) credited(one, two string) {
	const edge = 40
	if both := one + " " + two; s.TextWidth(both, layout.NameLeast, false) <= s.p.g.Width-edge {
		s.credit(both)
		return
	}
	s.credit(one, two)
}

// rule draws a thin line between rows.
func (s *sheet) rule(x, y, wide int) { s.Fill(screens.Rect(x, y, wide, thin), theme.Line) }

const thin = 2

func (p *Painter) wide() bool { return p.g.Width > p.g.Height }

// of is the first of two, in landscape, else the second.
func of[T any](p *Painter, wide, tall T) T {
	if p.wide() {
		return wide
	}
	return tall
}
