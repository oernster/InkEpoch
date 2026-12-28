package layout

import (
	"fmt"
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/keys"

	"inkepoch/internal/domain"
)

var both = []Geometry{Landscape, Portrait}

// apart fails when any two of the places named overlap or one leaves within.
func apart(t *testing.T, screen string, within image.Rectangle, places ...image.Rectangle) {
	t.Helper()
	for i, r := range places {
		if r.Empty() || !r.In(within) {
			t.Errorf("%s: place %d at %v leaves %v", screen, i, r, within)
		}
		for j, o := range places[:i] {
			if r.Overlaps(o) {
				t.Errorf("%s: places %d at %v and %d at %v overlap", screen, j, o, i, r)
			}
		}
	}
}

// Nothing on the map page, one map or two, lies on anything else.
func TestTheMapPagesPartsStayApart(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		name, page := string(g.Layout), image.Rect(0, 0, g.Width, g.NavRule)
		line := g.Timeline
		single := append([]image.Rectangle{g.Mark, g.Single.Map, g.Single.Earlier, g.Single.Later,
			image.Rect(0, line.Top, g.Width, line.Top+timelineH)}, g.Largest.Rows...)
		apart(t, name, page, single...)
		var pair []image.Rectangle
		for _, p := range g.Pair {
			pair = append(pair, p.Map, p.Earlier, p.Later)
		}
		apart(t, name+" compared", page, pair...)
		for _, p := range append([]Panel{g.Single}, g.Pair[:]...) {
			var buttons []image.Rectangle
			for i := range p.Buttons {
				buttons = append(buttons, p.Button(i))
			}
			c := p.CardParts()
			apart(t, name+" card", p.Card, c.Swatch, c.Close, c.Read, c.History)
			if p.Card.Overlaps(p.Map) {
				buttons = append(buttons, p.Card)
			}
			apart(t, name+" map", p.Map, buttons...)
			if edge := p.Map.Max.X - p.Button(0).Min.X; edge > NamesClear {
				t.Errorf("%s: the buttons reach %d in from the edge, past the %d kept clear of names", name, edge, NamesClear)
			}
		}
		if len(g.Largest.Rows) > 0 && g.Single.Card.Overlaps(image.Rect(0, line.Top, g.Width, g.Height)) {
			t.Errorf("%s: the card is on the timeline", name)
		}
	}
	if len(Portrait.Largest.Rows) != domain.Largest {
		t.Errorf("portrait lists %d states", len(Portrait.Largest.Rows))
	}
}

// FR-044, FR-055: nor with a key of any height and any card; the map gives up
// no more than the key needs.
func TestThePartsOfAMapWithAKeyStayApart(t *testing.T) {
	t.Parallel()
	const tallest, letters = 420, 24
	for _, g := range both {
		page := image.Rect(0, 0, g.Width, g.CreditLines(2)[0]-letters)
		for tall := 0; tall <= tallest; tall += 30 {
			for shows := NoCard; shows <= CityCard; shows++ {
				name := fmt.Sprintf("%s, a key of %d, card %d", g.Layout, tall, shows)
				p := g.Page(tall, shows)
				line := image.Rect(0, g.Timeline.Top, g.Width, g.Timeline.Top+timelineH)
				parts := []image.Rectangle{p.Map, line, p.Earlier, p.Later}
				if tall > 0 {
					parts = append(parts, image.Rect(p.Key.X, p.Key.Y, p.Key.X+g.KeyWidth(), p.Key.Y+tall))
				}
				if shows == NoCard {
					parts = append(parts, p.Largest.Rows...)
				} else if !g.wide() {
					parts = append(parts, p.Card)
				}
				apart(t, name, page, parts...)
				if p.Map.Dy() < g.Single.Map.Dy()/2 {
					t.Errorf("%s: the map is %d high", name, p.Map.Dy())
				}
				if shows == NoCard {
					continue
				}
				c := p.CardParts()
				inside := []image.Rectangle{c.Close, c.Read, c.History}
				if shows == CityCard {
					dot := image.Rectangle{Min: c.Dot, Max: c.Dot}.Inset(-24)
					inside = append(inside, c.Figures, dot, image.Rect(c.Says.X, c.Says.Y-SaysPx, c.UnderRight, c.Says.Y))
				}
				apart(t, name+", its card", p.Card, inside...)
				if want := p.Buttons + 1; len(p.Taken()) != want {
					t.Errorf("%s: %d places are taken, want %d", name, len(p.Taken()), want)
				}
			}
		}
	}
	if n := len(Landscape.Page(100, NoCard).Taken()); n != MapButtons {
		t.Errorf("without a card %d places are taken", n)
	}
	if len(Landscape.CreditLines(1)) != 1 || len(Portrait.CreditLines(1)) != 1 {
		t.Error("one line of credits has no one place")
	}
}

// Nor on the lists, the search and the number pad, each over the buttons that
// turn pages.
func TestTheOtherScreensPartsStayApart(t *testing.T) {
	t.Parallel()
	boxes := func(keys []keys.Key) (out []image.Rectangle) {
		for _, k := range keys {
			out = append(out, k.Box)
		}
		return out
	}
	for _, g := range both {
		name, page := string(g.Layout), image.Rect(0, 0, g.Width, g.NavRule)
		bar := []image.Rectangle{g.Reader.StoryBack, g.Reader.StoryPrev, g.Reader.StoryNext}
		apart(t, name+" list", page, append(append([]image.Rectangle{g.Action}, g.Rows...), bar...)...)
		apart(t, name+" find", page, append(append(append([]image.Rectangle{g.Typed}, g.Found...), boxes(g.Keys)...), bar...)...)
		apart(t, name+" pad", page, append(append([]image.Rectangle{g.Pad.Digits}, boxes(g.Pad.Keys)...), bar...)...)
		if low := g.Pad.Keys[len(g.Pad.Keys)-1].Box.Max.Y; g.Pad.NoteY-ReadPx < low || g.Pad.NoteY > g.Reader.StoryBack.Min.Y {
			t.Errorf("%s: the pad's line at %d is not between the foot of its keys at %d and the buttons", name, g.Pad.NoteY, low)
		}
		if !g.MenuControl.In(image.Rect(0, g.NavRule, g.Width, g.Height)) {
			t.Errorf("%s: the menu's button is at %v", name, g.MenuControl)
		}
	}
}

// Every letter and digit has one key; the middle of each answers it.
func TestEveryKeyAnswers(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		for want, board := range map[string][]keys.Key{"abcdefghijklmnopqrstuvwxyz": g.Keys, "0123456789": g.Pad.Keys} {
			seen := map[string]int{}
			for _, k := range board {
				got, ok := keys.Pressed(board, k.Box.Min.Add(k.Box.Size().Div(2)))
				if !ok || got != k {
					t.Errorf("%s: %+v answers %+v", g.Layout, k, got)
				}
				seen[k.Types]++
			}
			for _, l := range want {
				if seen[string(l)] != 1 {
					t.Errorf("%s: %q has %d keys", g.Layout, l, seen[string(l)])
				}
			}
		}
		if _, ok := keys.Pressed(g.Keys, image.Pt(0, 0)); ok {
			t.Errorf("%s: a key answers in the corner", g.Layout)
		}
	}
}

// FR-014: every stop is found where it stands; no tap leaves the atlas's years.
func TestTheTimeline(t *testing.T) {
	t.Parallel()
	for _, g := range both {
		line := g.Timeline
		for _, s := range domain.Stops {
			if got := line.Year(line.X(s)); got != s {
				t.Errorf("%s: a tap on %s shows %s", g.Layout, s, got)
			}
		}
		for x := range g.Width {
			if !line.Year(x).Held() {
				t.Errorf("%s: a tap at %d shows %d", g.Layout, x, line.Year(x))
			}
		}
		if !line.Hit(image.Pt(0, line.Top)) || line.Hit(image.Pt(0, line.Top-1)) || line.Hit(image.Pt(0, line.Top+timelineH)) {
			t.Errorf("%s: the timeline answers outside itself", g.Layout)
		}
	}
}

// NFR-LEGIBLE-001.
func TestNoTextIsTooSmall(t *testing.T) {
	t.Parallel()
	const comfortable, least = 52, 30
	for _, px := range []int{ReadPx, TitlePx, AppPx, SignPx, keys.Px, DigitPx, Landscape.Single.YearPx, Portrait.Single.YearPx, Landscape.Pair[0].YearPx} {
		if px < comfortable {
			t.Errorf("text of %d px", px)
		}
	}
	for _, px := range []int{WorldPx, StopPx, CreditPx, NameLeast, KeyPx, CardPx, SaysPx, TagPx} {
		if px < least {
			t.Errorf("small text of %d px", px)
		}
	}
}

func TestEachLayoutHasItsGeometry(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		if For(l).Layout != l {
			t.Errorf("%s has the other's geometry", l)
		}
	}
}
