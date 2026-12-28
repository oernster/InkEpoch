package paint

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/plot"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/theme"
)

// The dashed line between two stops, in the key as on the map (FR-060).
var joins = screens.Dashes{On: 18, Off: 12}

const (
	joinWidth = 6
	joinHalo  = 11
)

// Voyage draws a voyage: its map with numbered stops, the list of the same
// numbers and the sentence of the one chosen (FR-059 to FR-062).
func (p *Painter) Voyage(j application.Journey, note string) Drawn {
	const few, more = 12, 18 // stops, for the portrait page's parts
	s := p.sheet(j.Title, j.Under, note)
	n := len(j.Stops)
	at := screens.Rect(40, pageTop, 1330, 760)
	list, rows := screens.Rect(1420, pageTop, 700, min(74*n, 1245)), n
	foot := 1385
	if !p.wide() {
		top, step, tall := 1430, 66, 800
		switch {
		case n > more:
			top, step, tall = 1290, 54, 690
		case n > few:
			top = 1360
		}
		rows = (n + 1) / 2
		at, list, foot = screens.Rect(60, pageTop, 1500, tall), screens.Rect(60, top, 1500, rows*step), top-30
	}
	s.seas(j, at)
	s.told(j, image.Rect(at.Min.X, at.Max.Y+of(p, 20, 16), at.Max.X, foot))
	s.stops(j, list, rows)
	s.credited(j.Credit, application.CoastsCredit)
	s.foot(way{fmt.Sprintf(backForm, application.VoyagesTitle), Back, 0}, way{application.WorldLabel(j.Opens), World, int(j.Opens)}, way{j.Read, Read, 0})
	return s.drawn()
}

// told draws what a dashed line is, then the sentence of the stop chosen, as
// large as r lets it be.
func (s *sheet) told(j application.Journey, r image.Rectangle) {
	const (
		sample, words = 80, 96
		middle, base  = 22, 34
		boxDrop       = 64
		inset         = 30
		headDrop      = 56
		firstDrop     = 112
		large         = 38
		clear         = 130
		linePx        = layout.KeyPx
		loose, tight  = 1.24, 1.12 // from line to line, by the size of the words
	)
	y := float64(r.Min.Y + middle)
	screens.Dashed(s.Canvas, [][2]float64{{float64(r.Min.X), y}, {float64(r.Min.X + sample), y}}, joinWidth, joins, theme.Joins)
	s.Words(application.Joins, r.Min.Add(image.Pt(words, base)), r.Dx()-words, linePx, canvas.Sans)
	r.Min.Y += boxDrop
	room := r.Dx() - inset - inset
	px, step, most := large, 0, 0
	fits := func(spacing float64) bool {
		step = int(math.Round(spacing * float64(px)))
		most = (r.Dy() - clear + px/2) / step
		return len(s.Wrapped(j.Told, room, most+1, px, canvas.Sans)) <= most
	}
	for !fits(loose) {
		if px == layout.KeyPx {
			fits(tight)
			break
		}
		px--
	}
	lines := len(s.Wrapped(j.Told, room, most, px, canvas.Sans))
	r.Max.Y = min(r.Max.Y, r.Min.Y+firstDrop+(lines-1)*step+inset)
	screens.Boxed(s.Canvas, r, cardWidth)
	s.Words(j.Heading, r.Min.Add(image.Pt(inset, headDrop)), room, pagePx, canvas.SansBold)
	s.Block(j.Told, r.Min.Add(image.Pt(inset, firstDrop)), room, step, most, px, canvas.Sans)
}

// stops lists the stops in r, rows down of each column, the one chosen white
// on black.
func (s *sheet) stops(j application.Journey, r image.Rectangle, rows int) {
	const (
		between         = 50
		numberX, nameX  = 52, 70
		rise            = 11
		edge            = 6
		clear           = 90
		namePx, leastPx = 36, layout.NameLeast
	)
	columns := (len(j.Stops) + rows - 1) / rows
	wide, step := (r.Dx()-between*(columns-1))/columns, r.Dy()/rows
	for i, stop := range j.Stops {
		at := screens.Rect(r.Min.X+i/rows*(wide+between), r.Min.Y+i%rows*step, wide, step)
		ink, base := theme.Black, at.Min.Y+step/2+rise
		if i == j.Chosen {
			ink = theme.White
			s.Fill(image.Rect(at.Min.X-edge, at.Min.Y, at.Max.X+edge, at.Max.Y-edge/2), theme.Black)
		} else {
			s.rule(at.Min.X, at.Max.Y-thin, wide)
		}
		s.Text(strconv.Itoa(i+1), at.Min.X+numberX, base, layout.KeyPx, true, ink, canvas.End)
		room := wide - s.TextWidth(stop.Short, layout.KeyPx, false) - clear
		s.Text(stop.Name, at.Min.X+nameX, base, s.size(stop.Name, room, namePx, leastPx, canvas.Sans), false, ink, canvas.Start)
		s.Text(stop.Short, at.Max.X-edge, base, layout.KeyPx, false, ink, canvas.End)
		s.Spot(at, Stop, i)
	}
}

// sight is the part of the world a voyage's map in r shows: as close as holds
// every stop with room for its number, else the whole world.
func sight(j application.Journey, r image.Rectangle) geography.Frame {
	const edge = 70
	if j.World {
		return domain.World.On(domain.WholeWorld, r.Dx(), r.Dy())
	}
	return domain.World.On(domain.World.Round(j.Box, r.Dx()-edge-edge, r.Dy()-edge-edge), r.Dx(), r.Dy())
}

// seas draws a voyage's map in r: the land as it is today, the straight lines
// that join the stops, then the numbers.
func (s *sheet) seas(j application.Journey, r image.Rectangle) {
	f := sight(j, r)
	land, lakes, _ := s.p.ground(application.Map{Frame: f}, r.Min)
	bands := plot.Bands(s.Img, r)
	canvas.Together(len(bands), func(i int) {
		b := bands[i]
		b.Fill(land, theme.Land, image.Rectangle{})
		b.Outline(land, coastWidth)
		b.Paint(theme.Coast)
		b.Fill(lakes, theme.White, image.Rectangle{})
		b.Outline(lakes, coastWidth)
		b.Paint(theme.Coast)
	})
	inside := canvas.Over(s.p.fonts, s.Img.SubImage(r).(*image.RGBA))
	pixel := func(p geography.Place) [2]float64 {
		x, y := f.Pixel(p)
		return [2]float64{float64(r.Min.X) + x, float64(r.Min.Y) + y}
	}
	var marks []*numbered
	var line [][2]float64
	for i, stop := range j.Stops {
		if stop.Place == nil {
			continue
		}
		at := pixel(*stop.Place)
		line = append(line, at)
		if k := slices.IndexFunc(marks, func(m *numbered) bool {
			return math.Round(m.of[0]) == math.Round(at[0]) && math.Round(m.of[1]) == math.Round(at[1])
		}); k >= 0 {
			marks[k].stops = append(marks[k].stops, i)
			continue
		}
		marks = append(marks, &numbered{of: at, stops: []int{i}})
	}
	const halfRound, round = 180, 360
	world := pixel(geography.Place{Lon: halfRound})[0] - pixel(geography.Place{Lon: -halfRound})[0]
	for i, to := range line[1:] {
		join(inside, line[i], to, world)
	}
	s.number(marks, j.Chosen, r)
	s.Panel(r, 0, ruleWidth, nil, theme.Black)
}

// join draws the line between two stops, round the edge of the world where that
// is the shorter way.
func join(c canvas.Canvas, a, b [2]float64, world float64) {
	legs := [][][2]float64{{a, b}}
	if off := b[0] - a[0]; math.Abs(off) > world/2 {
		over := math.Copysign(world, -off)
		legs = [][][2]float64{{a, {b[0] + over, b[1]}}, {{a[0] - over, a[1]}, b}}
	}
	for _, leg := range legs {
		screens.Strokes(c, theme.White, joinHalo, leg)
		screens.Dashed(c, leg, joinWidth, joins, theme.Joins)
	}
}

// numbered is a place with the stops made there; at is the middle of its
// numbers, which step aside where they would touch others.
type numbered struct {
	of, at [2]float64
	stops  []int
	label  string
	half   float64
}

const pill = 23 // half of how tall a number's mark is

// number places the numbers, the nearest free room to each stop first, then
// draws them.
func (s *sheet) number(marks []*numbered, chosen int, r image.Rectangle) {
	const (
		px, edge, rise    = 30, 4, 11
		round, few        = 12, 2
		thread, dot, halo = 4, 8, 2
	)
	for i, m := range marks {
		var says []string
		for _, n := range m.stops {
			says = append(says, strconv.Itoa(n+1))
		}
		if len(says) > few {
			says = []string{says[0], says[len(says)-1]}
		}
		m.label = strings.Join(says, " ")
		m.half = max(pill, float64(s.TextWidth(m.label, px, true))/2+round)
		if !m.settle(marks, i, r) {
			s.Cut = append(s.Cut, "stop "+m.label)
		}
	}
	for _, m := range marks {
		if m.at != m.of {
			screens.Strokes(s.Canvas, theme.Black, thread, [][2]float64{m.of, m.at})
			screens.Dot(s.Canvas, m.of, dot, halo, theme.Black, theme.White)
		}
	}
	for _, m := range marks {
		ground, ink, next := theme.White, theme.Black, m.stops[0]
		if k := slices.Index(m.stops, chosen); k >= 0 {
			ground, ink, next = theme.Black, theme.White, m.stops[(k+1)%len(m.stops)]
		}
		x, y := int(math.Round(m.at[0])), int(math.Round(m.at[1]))
		box := image.Rect(x-int(m.half), y-pill, x+int(m.half), y+pill)
		s.Panel(box, pill, edge, ground, theme.Black)
		s.Text(m.label, x, y+rise, px, true, ink, canvas.Middle)
		s.Spot(box, Stop, next)
	}
}

// settle finds room in r for the numbers of marks[i], those before it placed;
// false when there is none near.
func (m *numbered) settle(marks []*numbered, i int, r image.Rectangle) bool {
	const (
		edge, apart, clear = 4, 5, 8
		ways               = 16
		first              = -1.2 // radians: a little left of straight up
	)
	free := func(x, y float64) bool {
		if x < float64(r.Min.X)+m.half+edge || x > float64(r.Max.X)-m.half-edge || y < float64(r.Min.Y+pill+edge) || y > float64(r.Max.Y-pill-edge) {
			return false
		}
		for k, o := range marks {
			if k < i && math.Abs(o.at[0]-x) < o.half+m.half+apart && math.Abs(o.at[1]-y) < pill+pill+apart ||
				k != i && math.Abs(o.of[0]-x) < m.half+clear && math.Abs(o.of[1]-y) < pill+clear {
				return false
			}
		}
		return true
	}
	for _, reach := range []float64{0, 40, 58, 76, 96, 120, 150, 185} {
		for w := range ways {
			dy, dx := math.Sincos(first + 2*math.Pi*float64(w)/ways)
			if x, y := m.of[0]+reach*dx, m.of[1]+reach*dy; free(x, y) {
				m.at = [2]float64{x, y}
				return true
			}
		}
	}
	m.at = m.of
	return false
}
