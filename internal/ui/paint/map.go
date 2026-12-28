package paint

import (
	"image"
	"math"
	"slices"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/plot"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/theme"
)

// Widths of the map's lines (FR-001, FR-016, FR-053).
const (
	coastWidth  = 2
	borderWidth = 3
	plainWidth  = 4 // of a border on a map whose land is all grey
	chosenWidth = 11
)

// ground is the land and the lakes as f draws them at origin, then the shape
// of each of some records.
func (p *Painter) ground(m application.Map, origin image.Point) (land, lakes plot.Shape, states []plot.Shape) {
	coasts := [][]int{p.atlas.Land, p.atlas.Lakes}
	shapes := make([]plot.Shape, len(coasts)+len(m.Records))
	canvas.Together(len(shapes), func(i int) {
		var of []int
		if i < len(coasts) {
			of = coasts[i]
		} else {
			of = p.atlas.Records[m.Records[i-len(coasts)]].Rings
		}
		shapes[i] = plot.Trace(p.atlas.Rings, of, m.Frame, origin)
	})
	return shapes[0], shapes[1], shapes[len(coasts):]
}

// chart draws the map of m in pn: the land, the states with the largest at
// the back, the lakes, the roads, the names, the cities, then the mark of the
// place tapped (FR-001 to FR-004, FR-016, FR-041, FR-053). Roads lie on grey
// land with the borders as lines. It writes no name in keep and answers the
// cities drawn.
func (p *Painter) chart(c canvas.Canvas, pn layout.Panel, m application.Map, keep []image.Rectangle) []application.Dot {
	land, lakes, states := p.ground(m, pn.Map.Min)
	ways := p.ways(m, pn.Map.Min)
	plain, width := m.Roads != nil, float32(borderWidth)
	if plain {
		width = plainWidth
	}
	bands := plot.Bands(c.Img, pn.Map)
	widest := make([][]plot.Run, len(bands))
	room := nameRoom(pn)
	canvas.Together(len(bands), func(i int) {
		b := bands[i]
		widest[i] = make([]plot.Run, len(states))
		if plain { // only to find where each is widest
			for j, s := range states {
				widest[i][j] = b.Fill(s, theme.White, room)
			}
		}
		b.Fill(land, theme.Land, image.Rectangle{})
		b.Outline(land, coastWidth)
		b.Paint(theme.Coast)
		for j, s := range states {
			if !plain {
				widest[i][j] = b.Fill(s, theme.Hue(p.atlas.States[p.atlas.Records[m.Records[j]].State].Hue), room)
			}
			b.Outline(s, width)
		}
		b.Paint(theme.Black)
		b.Fill(lakes, theme.White, image.Rectangle{})
		b.Outline(lakes, coastWidth)
		b.Paint(theme.Coast)
		for w, lines := range slices.Backward(ways[:]) { // the main roads over the rest
			l := lookOf(domain.Way(w), m.Frame.Zoom)
			for _, line := range lines {
				b.Trail(line, l.width)
			}
			b.Paint(l.col)
		}
		for j, s := range states {
			if m.Card != nil && m.Card.Recorded && m.Card.Record == m.Records[j] {
				b.Outline(s, chosenWidth)
			}
		}
		b.Paint(theme.Black)
	})
	dots := p.names(c, pn, m, widest, keep)
	if m.Card != nil && m.Card.Radius == 0 {
		plot.Mark(c, m.Card.Place, m.Frame, pn.Map)
	}
	return dots
}

// ways are the lines of m's roads that are in view, by their kind, each cut
// into its dashes.
func (p *Painter) ways(m application.Map, origin image.Point) (out [domain.Ways][]plot.Line) {
	if m.Roads == nil {
		return out
	}
	var in [domain.Ways][]domain.Line
	view := m.Frame.Box()
	for _, l := range m.Roads.Lines {
		if l.Shows(m.Frame.Zoom) && view.Meets(l.Box) {
			in[l.Way] = append(in[l.Way], l)
		}
	}
	canvas.Together(len(in), func(w int) {
		look := lookOf(domain.Way(w), m.Frame.Zoom)
		for _, l := range in[w] {
			out[w] = append(out[w], plot.Follow(l.Corners, m.Frame, origin).Dashes(look.on, look.off)...)
		}
	})
	return out
}

// The names on a map (FR-004).
const (
	nameEdge   = 4 // kept clear of the map's top and foot
	nameInset  = 10
	namePx     = 36
	namePairPx = 34
	cityPx     = layout.NameLeast
)

// nameRoom is where the middle of a name can go in pn: clear of its edges and
// its buttons.
func nameRoom(pn layout.Panel) image.Rectangle {
	return image.Rect(pn.Map.Min.X+nameInset, pn.Map.Min.Y+namePx, pn.Map.Max.X-layout.NamesClear-nameInset, pn.Map.Max.Y-nameInset)
}

// all is how many states are named with nothing lying on them.
const all = math.MaxInt

// mostNames is how many states and cities are named on m: fewer beside a
// layer, so that both can be read, fewer still on the whole world.
func mostNames(m application.Map, layered bool) (states, cities int) {
	const few, some, many, least = 5, 8, 12, 2
	cities = many
	if m.Frame.Zoom > 0 {
		cities += many
	}
	switch {
	case layered && m.Roads != nil:
		return least, cities
	case m.Roads != nil:
		return many, 0
	case layered && m.Frame.Zoom == 0:
		return few, cities
	case layered:
		return some, cities
	}
	return all, 0
}

// names writes the states' names on the map in pn, the largest state first,
// each where its state is widest: at the full size, else the least; not at all
// where it would touch another, a button, keep or the dot of one of the largest
// cities. The cities follow, clear of them; it answers those drawn.
func (p *Painter) names(c canvas.Canvas, pn layout.Panel, m application.Map, widest [][]plot.Run, keep []image.Rectangle) []application.Dot {
	full := namePx
	if pn.Map.Dx() < layout.Landscape.Width {
		full = namePairPx
	}
	n := plot.Names{
		Canvas: c, Sizes: []int{full, layout.NameLeast}, Taken: slices.Clone(keep),
		Room: image.Rect(pn.Map.Min.X, pn.Map.Min.Y+nameEdge, pn.Map.Max.X-layout.NamesClear, pn.Map.Max.Y-nameEdge),
	}
	states, cities := mostNames(m, len(m.Dots) > 0)
	for _, d := range m.Dots[:min(cities, len(m.Dots))] {
		n.Taken = append(n.Taken, spotOf(d, pn))
	}
	before := len(n.Taken)
	most := before + states
	for j, record := range m.Records {
		if states != all && len(n.Taken) >= most {
			break
		}
		var span plot.Run
		for _, band := range widest {
			if band[j].Width() > span.Width() {
				span = band[j]
			}
		}
		n.Write(p.atlas.States[p.atlas.Records[record].State].Name, span)
	}
	return p.cities(c, pn, m.Dots, slices.Concat(keep, n.Taken[before:]), cities)
}

// spotOf is what the dot of d takes of the map in pn.
func spotOf(d application.Dot, pn layout.Panel) image.Rectangle {
	at := d.At.Add(pn.Map.Min)
	return image.Rectangle{Min: at, Max: at}.Inset(-d.Radius)
}

// cities draws the cities' dots, the one chosen ringed; it names the first
// most of them that have room. One that would touch another, a name or what
// stands on the map waits for a closer look (FR-041, FR-045); it answers those
// drawn.
func (p *Painter) cities(c canvas.Canvas, pn layout.Panel, dots []application.Dot, taken []image.Rectangle, most int) (drawn []application.Dot) {
	const ring, ringWidth, apart = 15, 7, 5
	room := pn.Map.Inset(nameInset)
	for _, d := range dots {
		at := d.At.Add(pn.Map.Min)
		box := spotOf(d, pn)
		if !d.Chosen && slices.ContainsFunc(taken, box.Overlaps) ||
			slices.ContainsFunc(drawn, func(o application.Dot) bool { return application.Away(o.At, d.At) < float64(o.Radius+d.Radius+apart) }) {
			continue
		}
		drawn, taken = append(drawn, d), append(taken, box)
		dot(c, at, d.Radius, d.Hollow)
		if d.Chosen {
			c.Ring(float64(at.X), float64(at.Y), float64(d.Radius+ring), ringWidth, theme.Black)
		}
		if most == 0 {
			continue
		}
		if name, ok := p.called(c, p.built.Layers.Cities[d.City].Name, d, at, room, taken); ok {
			taken = append(taken, name)
			most--
		}
	}
	return drawn
}

// called writes a city's name beside its dot at a pixel, right of it, left, over
// or under; it answers its box, false where it would touch something each way.
func (p *Painter) called(c canvas.Canvas, name string, d application.Dot, at image.Point, room image.Rectangle, taken []image.Rectangle) (image.Rectangle, bool) {
	const (
		near, nearChosen = 8, 20
		drop, rise       = 11, 2
		under            = 24
		up, down         = 24, 6 // a line's box about its baseline
		apart            = 2
		halo, around     = 4, 8
	)
	gap := d.Radius + near
	if d.Chosen {
		gap = d.Radius + nearChosen
	}
	wide := c.TextWidth(name, cityPx, false)
	for _, from := range []image.Point{{gap, drop}, {-gap - wide, drop}, {-wide / 2, -gap - rise}, {-wide / 2, gap + under}} {
		x, y := at.X+from.X, at.Y+from.Y
		box := image.Rect(x, y-up, x+wide, y+down)
		if !box.In(room) || slices.ContainsFunc(taken, box.Inset(-apart).Overlaps) {
			continue
		}
		for i := range around {
			dy, dx := math.Sincos(2 * math.Pi * float64(i) / around)
			c.Text(name, x+int(math.Round(halo*dx)), y+int(math.Round(halo*dy)), cityPx, false, theme.White, canvas.Start)
		}
		c.Text(name, x, y, cityPx, false, theme.Black, canvas.Start)
		return box, true
	}
	return image.Rectangle{}, false
}
