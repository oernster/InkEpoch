package paint

import (
	"fmt"
	"image"
	"image/draw"
	"math"

	"remarkablepro-common/ui/album"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/theme"
)

// PerPage is how many old maps a page of the list of them holds.
const PerPage = 8

// framed draws a picture in the middle of room with a line round it; none when
// it could not be read.
func (s *sheet) framed(img image.Image, room image.Rectangle) {
	if img == nil {
		return
	}
	size := img.Bounds().Size()
	r := image.Rectangle{Max: size}.Add(room.Min.Add(room.Size().Sub(size).Div(2)))
	s.Picture(img, r)
	s.Panel(r, 0, ruleWidth, nil, theme.Black)
}

// OldMaps draws a page of the list of old maps (FR-063).
func (p *Painter) OldMaps(maps []domain.OldMap, under string, page int) Drawn {
	const (
		gap                          = 30
		words                        = 140
		nameDrop, whenDr             = 46, 94
		longDrop, longStep, longWhen = 36, 38, 114 // of a name on two lines
		namePx                       = 40
		hintPx                       = 38
	)
	s := p.sheet(application.OldMapsTitle, under, "")
	room := of(p, screens.Rect(40, pageTop, 2080, 1130), screens.Rect(60, pageTop, 1500, 1660))
	columns, rows := of(p, 4, 2), of(p, 2, 4)
	wide, tall := (room.Dx()-gap*(columns-1))/columns, room.Dy()/rows
	from, to := screens.OnPage(len(maps), PerPage, page)
	var want []album.Want[shown]
	for _, m := range maps[from:to] {
		want = append(want, album.Want[shown]{Key: shown{m.Key, true}, Room: image.Pt(wide, tall-words)})
	}
	pictures := p.album.All(want)
	for i, m := range maps[from:to] {
		r := screens.Rect(room.Min.X+i%columns*(wide+gap), room.Min.Y+i/columns*tall, wide, tall-words)
		s.framed(pictures[i], r)
		mid := r.Min.X + wide/2
		drop, when := nameDrop, whenDr
		name := []string{m.Name}
		if largest(s.Canvas, m.Name, wide, namePx, layout.KeyPx, canvas.SansBold) == layout.KeyPx {
			drop, when, name = longDrop, longWhen, s.Wrapped(m.Name, wide, 2, layout.KeyPx, canvas.SansBold)
		}
		for k, line := range name {
			s.middle(line, image.Pt(mid, r.Max.Y+drop+k*longStep), wide, namePx, layout.KeyPx, canvas.SansBold, false)
		}
		s.middle(m.When, image.Pt(mid, r.Max.Y+when), wide, layout.KeyPx, layout.NameLeast, canvas.Sans, false)
		s.Spot(screens.Rect(r.Min.X, r.Min.Y, wide, tall), OldMap, from+i)
	}
	s.pages(page, screens.Pages(len(maps), PerPage))
	s.Words(application.OldMapsHint, image.Pt(room.Min.X, of(p, 1362, 1890)), room.Dx()/2, hintPx, canvas.Sans)
	s.credit(application.OldMapsCredit)
	s.foot(way{fmt.Sprintf(backForm, application.LayersTitle), Back, 0}, way{mapLabel, ToMap, 0})
	return s.drawn()
}

// OldMap draws one old map whole with what is known of it (FR-064); i is its
// place among the of there are.
func (p *Painter) OldMap(m application.OldMap, i, count int, note string) Drawn {
	const (
		factX, factPx, factStep = 220, 42, 60
		toldPx, toldStep        = 40, 54
		toldMost                = 7
		toldGap, fromGap        = 20, 10
		clear                   = 24 // from the words to the buttons
		under                   = 70
		mostEnlarged            = 2
	)
	s := p.sheet(m.Title, m.Under, note)
	room := of(p, image.Rect(40, pageTop, 2120, pagerTopWide-clear), image.Rect(60, 160, 1560, pagerTopTall-clear))
	told := len(s.Wrapped(m.Told, room.Dx(), toldMost, toldPx, canvas.Sans))
	words := under + len(m.Facts)*factStep + toldGap + (told-1)*toldStep + toldStep + fromGap
	pic := room
	pic.Max.Y = min(room.Max.Y-words, room.Min.Y+of(p, 780, 900))
	img := p.album.All([]album.Want[shown]{{Key: shown{m.Key, false}, Room: pic.Size(), Most: mostEnlarged}})[0]
	if img != nil {
		pic.Max.Y = pic.Min.Y + img.Bounds().Dy()
	}
	s.framed(img, pic)
	y := pic.Max.Y + under
	for _, f := range m.Facts {
		s.Words(f.Label, image.Pt(room.Min.X, y), factX, factPx, canvas.SansBold)
		s.Words(f.Says, image.Pt(room.Min.X+factX, y), room.Dx()-factX, factPx, canvas.Sans)
		y += factStep
	}
	y = s.Block(m.Told, image.Pt(room.Min.X, y+toldGap), room.Dx(), toldStep, toldMost, toldPx, canvas.Sans) + fromGap
	s.Words(m.From, image.Pt(room.Min.X, y), room.Dx(), layout.KeyPx, canvas.Sans)
	s.pager(m.Place, i, count, OldMap)
	s.credit(m.Credit)
	ways := []way{{fmt.Sprintf(backForm, application.OldMapsTitle), Back, 0}, {closerWord, Closer, 0}}
	if m.Opens != 0 {
		ways = append(ways, way{application.WorldLabel(m.Opens), World, int(m.Opens)})
	}
	if m.Article != "" {
		ways = append(ways, way{application.ReadLabel, Read, 0})
	}
	s.foot(ways...)
	return s.drawn()
}

// CloserRoom is where the part of an old map looked at closer is shown.
func (p *Painter) CloserRoom() image.Rectangle {
	return of(p, screens.Rect(0, 128, 2160, 1250), screens.Rect(0, 128, 1620, 1756))
}

// Closer draws the part l of an old map from sharper, else from the picture
// built in when that is nil, with a small one that marks the part (FR-065).
func (p *Painter) Closer(m application.OldMap, l application.Look, sharper image.Image, note string) Drawn {
	s := p.sheet(m.Title, m.Under, note)
	img := sharper
	if img == nil {
		img = p.unscaled(m.Key)
	}
	back := way{fmt.Sprintf(backForm, m.Title), Back, 0}
	if img == nil {
		s.credit(m.Credit)
		s.foot(back)
		return s.drawn()
	}
	room, b := p.CloserRoom(), img.Bounds()
	seen := l.See(b.Size(), room.Size())
	at := image.Rectangle{Max: seen.Drawn}.Add(room.Min.Add(room.Size().Sub(seen.Drawn).Div(2)))
	s.Picture(part(img, seen.Part.Add(b.Min)), at)
	if seen.Out {
		s.inset(m.Key, seen, b.Size(), at)
		s.credited(application.BoxSays, m.Credit)
	} else {
		s.credit(m.Credit)
	}
	s.steer(seen, room)
	s.foot(back)
	d := s.drawn()
	d.Seen = seen
	return d
}

// whole keeps the one picture last looked at closer: to read it anew at every
// step would slow each.
type whole struct {
	key string
	img image.Image
}

func (p *Painter) unscaled(key string) image.Image {
	if p.near.key != key {
		img, err := p.built.Picture(key, false)
		if err != nil {
			p.built.Log.Printf("picture %s: %v", key, err)
			return nil
		}
		p.near = whole{key, img}
	}
	return p.near.img
}

// part is the part r of a picture.
func part(img image.Image, r image.Rectangle) image.Image {
	if cut, ok := img.(interface {
		SubImage(image.Rectangle) image.Image
	}); ok {
		return cut.SubImage(r)
	}
	out := image.NewRGBA(image.Rectangle{Max: r.Size()})
	draw.Draw(out, out.Bounds(), img, r.Min, draw.Src)
	return out
}

// inset draws the whole map small at the foot of what is seen in at, a red box
// round that part of it.
func (s *sheet) inset(key string, seen application.Seen, own image.Point, at image.Rectangle) {
	const (
		edge, border = 40, 10
		box          = 7
	)
	img := s.p.album.All([]album.Want[shown]{{Key: shown{key, true}, Room: of(s.p, image.Pt(520, 400), image.Pt(480, 480))}})[0]
	if img == nil {
		return
	}
	size := img.Bounds().Size()
	r := image.Rectangle{Max: size}.Add(image.Pt(edge, s.p.CloserRoom().Max.Y-edge-size.Y))
	screens.Boxed(s.Canvas, r.Inset(-border), cardWidth)
	s.Picture(img, r)
	k := func(of, own, to int) int { return int(math.Round(float64(of) * float64(to) / float64(own))) }
	red := image.Rect(k(seen.Part.Min.X, own.X, size.X), k(seen.Part.Min.Y, own.Y, size.Y), k(seen.Part.Max.X, own.X, size.X), k(seen.Part.Max.Y, own.Y, size.Y))
	s.Panel(red.Add(r.Min), 0, box, nil, theme.Seen)
}

// steer draws the buttons that step closer and further off, then an arrow to
// each side where there is more.
func (s *sheet) steer(seen application.Seen, room image.Rectangle) {
	const (
		side, right      = 116, 140
		top, step        = 24, 126
		signDrop, wordDr = 84, 70
	)
	for i, b := range []struct {
		label    string
		px, drop int
		leads    bool
		act      Act
	}{
		{closerLabel, layout.SignPx, signDrop, seen.In, In},
		{furtherLabel, layout.SignPx, signDrop, seen.Out, Out},
		{wholeLabel, wholePx, wordDr, seen.Out, Whole},
	} {
		r := screens.Rect(room.Max.X-right, room.Min.Y+top+i*step, side, side)
		s.Panel(r, 0, screens.ButtonEdge, theme.White, screens.InkOf(b.leads))
		s.Text(b.label, r.Min.X+side/2, r.Min.Y+b.drop, b.px, true, screens.InkOf(b.leads), canvas.Middle)
		if b.leads {
			s.Spot(r, b.act, 0)
		}
	}
	mid := room.Min.Add(room.Size().Div(2))
	const before, after = 200, 40 // of the middle, clear of the other buttons
	for _, a := range []struct {
		at     image.Point
		points image.Point
		leads  bool
		act    Act
	}{
		{image.Pt(room.Min.X+top, mid.Y-before), image.Pt(-1, 0), seen.Left, Left},
		{image.Pt(room.Max.X-right, mid.Y+after), image.Pt(1, 0), seen.Right, Right},
		{image.Pt(mid.X-side/2, room.Min.Y+top), image.Pt(0, -1), seen.Up, Up},
		{image.Pt(mid.X-side/2, room.Max.Y-right), image.Pt(0, 1), seen.Dn, Down},
	} {
		if a.leads {
			s.pointing(image.Rectangle{Max: image.Pt(side, side)}.Add(a.at), a.points, a.act)
		}
	}
}

const (
	wholeLabel = "Whole"
	wholePx    = 31
)

// pointing draws an arrow to any of the four sides.
func (s *sheet) pointing(r image.Rectangle, to image.Point, act Act) {
	const tip, back, half = 30, 22, 36
	s.Panel(r, 0, screens.ButtonEdge, theme.White, theme.Black)
	mid := r.Min.Add(r.Size().Div(2))
	at := func(along, across int) [2]float64 {
		return [2]float64{float64(mid.X + along*to.X + across*to.Y), float64(mid.Y + along*to.Y + across*to.X)}
	}
	s.Polygon([][2]float64{at(tip, 0), at(-back, half), at(-back, -half)}, theme.Black)
	s.Spot(r, act, 0)
}
