package sources

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/testkit/atlaskit"

	"inkepoch/internal/domain"
	"inkepoch/internal/infrastructure/packed"
	"inkepoch/testkit"
)

// omitted is how an article marks words left out of what it quotes.
const omitted = " ...."

func builtIn(t *testing.T) *domain.Layers {
	t.Helper()
	l, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	return l
}

// FR-059, FR-064, FR-068: every sentence built in is whole and has nothing of
// its page's own about it; every picture has its maker, a licence that lets it
// be passed on and its page; the sharper copy is one of the same file.
func TestWhatIsBuiltInIsClean(t *testing.T) {
	t.Parallel()
	l := builtIn(t)
	all := packed.Pages{Voyages: l.Voyages, OldMaps: l.OldMaps}
	for _, w := range Words(all) {
		for i, s := range w.Sentences {
			w.Sentences[i] = strings.ReplaceAll(s, omitted, "")
		}
		if wrong := atlaskit.Faults(w.Words); len(wrong) > 0 {
			t.Errorf("%s has %q: %q", w.Of, wrong, w.Sentences)
		}
	}
	for _, s := range Shots(all) {
		if wrong := atlaskit.Unfit(s.Picture); len(wrong) > 0 {
			t.Errorf("%s: %q of %+v", s.Key, wrong, s.Picture)
		}
	}
	for i, m := range l.OldMaps {
		if m.Name == "" || m.When == "" || m.Article == "" || len(m.Words.Sentences) != 1 || m.Opens != 0 && !m.Opens.Held() {
			t.Errorf("%s lacks something: %+v", m.Key, m)
		}
		if i > 0 && m.Opens != 0 && l.OldMaps[i-1].Opens > m.Opens {
			t.Errorf("%s comes after %s", m.Key, l.OldMaps[i-1].Key)
		}
		if m.Sharper != "" && !strings.HasPrefix(m.Sharper, "https://") {
			t.Errorf("%s has its sharper copy at %q", m.Key, m.Sharper)
		}
	}
}

// FR-061: a place of a stop has the article it is from; one with none is said
// not to be settled, which only the guide has. A voyage's stops are all dated
// and its dates are those of its page.
func TestTheVoyagesBuiltIn(t *testing.T) {
	t.Parallel()
	for i, v := range builtIn(t).Voyages {
		if v.Guide != (i == 0) || !v.Opens.Held() || v.Article == "" || len(v.Stops) < 2 {
			t.Errorf("%s: %+v", v.Name, v)
		}
		for _, s := range v.Stops {
			if (s.Place != nil) != (s.Found.Address != "") || s.Place == nil && !v.Guide || (s.When == "") != v.Guide || s.Name == "" {
				t.Errorf("%s: the stop %+v", v.Name, s)
			}
		}
	}
}

// FR-041 to FR-043, NFR-DATA-002: every figure built in is at least a thousand,
// has its teller once a year and is none of those refused; every city has its
// place, an article of its own and at least one figure.
func TestTheCitiesBuiltIn(t *testing.T) {
	t.Parallel()
	const measured, told = 2852, 21927
	articles, figures := map[string]bool{}, 0
	l := builtIn(t)
	for _, c := range l.Cities {
		if c.Name == "" || c.Article == "" || articles[c.Article] || len(c.Figures) == 0 || !domain.World.Has(c.Place) {
			t.Errorf("%+v", c)
		}
		articles[c.Article] = true
		figures += len(c.Figures)
		for i, f := range c.Figures {
			if f.People < least || f.Year == 0 || f.Year > domain.LastYear || slices.Contains(refused[c.Name], f.Year) {
				t.Errorf("%s has %+v", c.Name, f)
			}
			if i > 0 && (c.Figures[i-1].Year > f.Year || c.Figures[i-1].Year == f.Year && c.Figures[i-1].By >= f.By) {
				t.Errorf("%s has %+v after %+v", c.Name, f, c.Figures[i-1])
			}
		}
	}
	if len(l.Cities) != measured || figures != told {
		t.Errorf("%d cities with %d figures", len(l.Cities), figures)
	}
}

// FR-053, FR-054: each set has the years its makers give and lines of its own
// kinds, some for every map.
func TestTheRoadsBuiltIn(t *testing.T) {
	t.Parallel()
	kinds := [domain.RoadSets][]domain.Way{
		domain.Roman: {domain.MainRoad, domain.SecondaryRoad, domain.SeaLane, domain.River}, domain.Islamic: {domain.Road},
		domain.Northern: {domain.Road, domain.UnsureRoad, domain.Water},
	}
	for i, s := range builtIn(t).Roads {
		if s.From != spans[i].From || s.To != spans[i].To {
			t.Errorf("set %d is of %s to %s", i, s.From, s.To)
		}
		ways, waits := s.Ways(domain.CloseIn)
		if !slices.Equal(ways, kinds[i]) || waits {
			t.Errorf("set %d has the kinds %v", i, ways)
		}
		if far, _ := s.Ways(0); len(far) == 0 {
			t.Errorf("set %d has nothing for a wide map", i)
		}
	}
}

// FR-068: every sentence is checked and every picture made; the credits name
// each source once.
func TestTheCreditsNameEverySource(t *testing.T) {
	t.Parallel()
	l := testkit.Layers()
	all := packed.Pages{Voyages: l.Voyages, OldMaps: l.OldMaps}
	articles, pages := Passages(all)
	const ofArticles, ofPages = 4 + 3, 3
	if n := sources.Sentences(articles); n != ofArticles || len(pages) != ofPages {
		t.Errorf("%d sentences of articles are checked and those of %d pages", n, len(pages))
	}
	if n := len(Shots(all)); n != len(l.OldMaps) {
		t.Errorf("%d pictures are made", n)
	}
	text := Credits(all)
	for _, want := range []string{"| The drawn map | [A map.jpg](https://example.com/map) | A mapmaker | Public domain |", "| [A guide](https://example.com/guide) | Public domain |", "](https://en.wikipedia.org/w/index.php?oldid=7)"} {
		if strings.Count(text, want) != 1 {
			t.Errorf("the credits have %q %d times", want, strings.Count(text, want))
		}
	}
}
