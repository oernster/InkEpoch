package paint

import (
	"image"
	"image/color"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/theme"
)

// look is how a kind of line is drawn: On and Off are its dashes, 0 for none.
type look struct {
	col            color.RGBA
	width, on, off float32
}

var looks = [domain.Ways]look{
	domain.MainRoad:      {col: theme.Road, width: 5},
	domain.SecondaryRoad: {col: theme.LesserRoad, width: 3},
	domain.Road:          {col: theme.Road, width: 5},
	domain.UnsureRoad:    {col: theme.Road, width: 4, on: 10, off: 8},
	domain.SeaLane:       {col: theme.Water, width: 4, on: 16, off: 9},
	domain.River:         {col: theme.Water, width: 5},
	domain.Water:         {col: theme.Water, width: 5},
}

// lookOf is the look of a kind of line at some doublings: thinner from far
// off, a sea lane the thinnest.
func lookOf(w domain.Way, zoom int) look {
	const far, farLane = 3, 2
	l := looks[w]
	switch {
	case zoom >= domain.CloseIn:
	case w == domain.SeaLane:
		l.width = farLane
	default:
		l.width = min(l.width, far)
	}
	return l
}

const (
	keyDrop     = 34 // from the top of a row of the key to its baseline
	keyMiddle   = 22 // and to the middle of its marks
	keyLineStep = 44
	keyRowStep  = 48
)

// MapPage is where the page of one map has its parts, with the key and the card
// that d asks for.
func (p *Painter) MapPage(d *application.Desk) layout.MapPage {
	shows := layout.NoCard
	if _, card := d.Place(); card {
		shows = layout.PlaceCard
	}
	if _, city := d.City(); city {
		shows = layout.CityCard
	}
	return p.g.Page(p.KeyTall(d), shows)
}

// KeyTall is how tall the key under d's map is, 0 for none.
func (p *Painter) KeyTall(d *application.Desk) int {
	return p.key(canvas.New(p.fonts, 1, 1), image.Point{}, 0, 0, 0, d.Legend())
}

// Alone draws the page of the one map d shows; it answers its cities as Maps
// does.
func (p *Painter) Alone(d *application.Desk) (*image.RGBA, []application.Dot) {
	page := p.MapPage(d)
	return p.Maps(d.Maps(page.Map.Size()), page, d.Legend(), Leads(d))
}

// Leads is which of the map's buttons lead anywhere; for Layers, whether any is
// on.
func Leads(d *application.Desk) (leads [layout.MapButtons]bool) {
	leads[layout.World], leads[layout.Layers] = true, d.Layered()
	leads[layout.Closer], leads[layout.Further] = d.Zooms()
	return leads
}

// key draws the key under a map at some doublings, with drawn of its cities
// marked, from the corner at; it answers how tall it is (FR-044, FR-055,
// FR-056).
func (p *Painter) key(c canvas.Canvas, at image.Point, zoom, drawn, of int, l application.Legend) (tall int) {
	const said = 10 // under the words of the roads
	y, room := at.Y, p.g.KeyWidth()
	if l.Roads != nil {
		y = p.keyWays(c, image.Pt(at.X, y), room, zoom, l.Ways)
	}
	if l.Says != "" {
		y = screens.Lines(c, l.Says, at.X, y+keyDrop, keyLineStep, room, y+p.g.Height, layout.KeyPx, canvas.Sans) - keyDrop + said
	}
	if l.Cities {
		y = p.keyDots(c, image.Pt(at.X, y), room, application.CitySays(drawn, of))
	}
	return y - at.Y
}

func (p *Painter) keyText(c canvas.Canvas, s string, x, top int, bold bool) (end int) {
	return c.Text(s, x, top+keyDrop, layout.KeyPx, bold, theme.Black, canvas.Start)
}

// keyWays draws a sample of each kind of line as the map has it.
func (p *Painter) keyWays(c canvas.Canvas, at image.Point, room, zoom int, ways []domain.Way) (y int) {
	const long, words, gap = 70, 84, 44
	x, y := at.X, at.Y
	for _, w := range ways {
		name := application.WayName(w)
		wide := words + c.TextWidth(name, layout.KeyPx, false)
		if x > at.X && x+wide > at.X+room {
			x, y = at.X, y+keyRowStep
		}
		l := lookOf(w, zoom)
		line := [][2]float64{{float64(x), float64(y + keyMiddle)}, {float64(x + long), float64(y + keyMiddle)}}
		if l.off > 0 {
			screens.Dashed(c, line, float64(l.width), screens.Dashes{On: float64(l.on), Off: float64(l.off)}, l.col)
		} else {
			screens.Strokes(c, l.col, float64(l.width), line)
		}
		p.keyText(c, name, x+words, y, false)
		x += wide + gap
	}
	return y + keyRowStep
}

// keyDots draws a dot of each size, a hollow one and how many are drawn.
func (p *Painter) keyDots(c canvas.Canvas, at image.Point, room int, says string) (y int) {
	const (
		titleGap, wordGap, gap = 24, 10, 30
		rowStep                = 52
		sample, sampleX        = 12, 14
		wordsX                 = 40
	)
	y = at.Y
	x := p.keyText(c, application.DotsTitle, at.X, y, true) + titleGap
	for i, r := range application.Radii {
		dot(c, image.Pt(x+r, y+keyMiddle), r, false)
		x = p.keyText(c, application.SizeLabel(i), x+r+r+wordGap, y, false) + gap
	}
	y += rowStep
	dot(c, image.Pt(at.X+sampleX, y+keyMiddle), sample, true)
	p.keyText(c, application.HollowSays(), at.X+wordsX, y, false)
	if len(p.g.Largest.Rows) == 0 { // landscape: beside it
		c.Text(says, at.X+room, y+keyDrop, layout.KeyPx, false, theme.Black, canvas.End)
	} else {
		y += keyRowStep
		p.keyText(c, says, at.X, y, false)
	}
	return y + keyLineStep
}

// dot draws a city's mark: black, else hollow, with white round it.
func dot(c canvas.Canvas, at image.Point, r int, hollow bool) {
	const round, edge = 3, 5
	x, y := float64(at.X), float64(at.Y)
	c.Disc(x, y, float64(r+round), theme.White)
	if hollow {
		c.Ring(x, y, float64(r), edge, theme.Black)
		return
	}
	c.Disc(x, y, float64(r), theme.Black)
}
