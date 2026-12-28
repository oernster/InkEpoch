package main

import (
	"os"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/pinned"
	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/testkit/sourcekit"

	"inkepoch/internal/infrastructure/packed"
	"inkepoch/internal/infrastructure/sources"
)

const (
	aPage    = "https://example.com/guide"
	aPicture = "https://example.com/map.jpg"
)

// bench is a packer of one old map and one guide, written as the files of the
// data are. Each plant is a pair of words, the first replaced by the second.
func bench(t *testing.T, plant ...string) packer {
	t.Helper()
	shot := sourcekit.Photograph(t)
	has := sourcekit.Site{Article: shared.Page{Title: "Map", Plain: "Itwasdrawnbyhand."}, At: map[string]string{aPage: "<p>Oak is the first.</p>", aPicture: shot}}
	swap := strings.NewReplacer(append(plant, "SHOT", pinned.Sum([]byte(shot)))...)
	files := map[string]string{
		packed.OldMapsFile: swap.Replace(`[{"Key": "drawn", "Name": "The drawn map",
"Words": {"Sentences": ["It was drawn by hand."], "From": {"Name": "Wikipedia: Map", "Address": "https://en.wikipedia.org/w/index.php?oldid=7", "Licence": "CC BY-SA 4.0", "Revision": 7}},
"Picture": {"File": "Map.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}}]`),
		packed.VoyagesFile: swap.Replace(`[{"Name": "A guide", "Guide": true, "Source": {"Name": "A guide", "Address": "` + aPage + `", "Licence": "Public domain"},
"Stops": [{"Name": "Oak", "Sentence": "Oak is the first."}]}]`),
	}
	all, err := packed.ReadPages(os.DirFS(sourcekit.Files(t, files)))
	if err != nil {
		t.Fatal(err)
	}
	return packer{Holding: sourcekit.Holding(t, has), all: all}
}

// FR-059, FR-068: a good list passes each part, makes its pictures alone and
// writes its credits.
func TestAGoodListPasses(t *testing.T) {
	t.Parallel()
	p := bench(t)
	sourcekit.Good{In: packed.Photographs, Key: "drawn", Credit: "| The drawn map | "}.Passes(t, p.Holding, p.parts())
}

// Whatever its source does not have stops the part that checks it, with the
// name of what it is of.
func TestEachPartFindsItsFault(t *testing.T) {
	t.Parallel()
	sourcekit.Found(t, func(plant ...string) []shared.Part { return bench(t, plant...).parts() }, map[string]sourcekit.Fault{
		"a sentence":          {Part: "articles", Of: "drawn", Plant: []string{"It was drawn by hand.", "It was drawn by foot."}},
		"a revision":          {Part: "articles", Of: "drawn", Plant: []string{`"Revision": 7`, `"Revision": 8`}},
		"a page's sentence":   {Part: "pages", Of: "Oak", Plant: []string{"Oak is the first.", "Oak is the last."}},
		"a page":              {Part: "pages", Of: "nothing is at", Plant: []string{aPage, aPage + "2"}},
		"a picture's sum":     {Part: "photographs", Of: "drawn", Plant: []string{"SHOT", pinned.Sum([]byte("another"))}},
		"a picture's licence": {Part: "photographs", Of: "drawn", Plant: []string{"Public domain", "CC BY-NC 4.0"}},
	})
}

// FR-004, FR-041: the fonts have every letter of the words built in, so none is
// drawn as a box.
func TestTheFontsHaveEveryLetter(t *testing.T) {
	t.Parallel()
	held := atlaskit.Letters(t, "a map (圖)")
	l, err := packed.Load()
	if err != nil {
		t.Fatal(err)
	}
	all := packed.Pages{Voyages: l.Voyages, OldMaps: l.OldMaps}
	for _, w := range sources.Words(all) {
		held(w.Of, append(w.Sentences, w.From.Name)...)
	}
	for _, c := range l.Cities {
		held(c.Article, c.Name, c.Article)
	}
	for _, v := range l.Voyages {
		held(v.Name, v.Name, v.When, v.Way, v.Under, v.Article)
		for _, s := range v.Stops {
			held(v.Name, s.Name, s.When)
		}
	}
	for _, m := range l.OldMaps {
		held(m.Key, m.Name, m.Maker, m.When, m.Holder, m.Fate, m.Article, m.Picture.Maker, m.Picture.Licence)
	}
}
