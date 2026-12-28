package sources

import (
	"fmt"
	"image"
	"maps"
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/infrastructure/sources"

	"inkepoch/internal/infrastructure/packed"
)

// room is the most an old map takes on its page, so what is built in is sharp
// there and no larger.
var room = image.Pt(2080, 960)

// Words are the sentences built in, each by what it is of.
func Words(all packed.Pages) (out []sources.Told) {
	for _, v := range all.Voyages {
		for i, s := range v.Stops {
			out = append(out, sources.Told{Of: fmt.Sprintf("%s, stop %d, %s", v.Name, i+1, s.Name), Words: cited.Words{Sentences: []string{s.Sentence}, From: v.Source}})
		}
	}
	for _, m := range all.OldMaps {
		out = append(out, sources.Told{Of: m.Key, Words: m.Words})
	}
	return out
}

// Passages are the sentences built in by the article or the page they are held to.
func Passages(all packed.Pages) (map[string]passage.Passage, map[string]cited.Words) {
	return sources.Passages(Words(all))
}

// Shots are the pictures built in.
func Shots(all packed.Pages) (out []sources.Shot) {
	for _, n := range named(all) {
		out = append(out, n.Shot)
	}
	return out
}

func named(all packed.Pages) (out []sources.Named) {
	for _, m := range all.OldMaps {
		out = append(out, sources.Named{Shot: sources.Shot{Key: m.Key, Picture: m.Picture, Room: room}, Name: m.Name})
	}
	return out
}

// heads are what stands over each part of the credits.
var heads = sources.Heads{
	Photographs: `# Pictures and sources of the voyages and the old maps

` + "Written by `go run ./cmd/packpages`" + `. Who the borders, the figures of the cities and the roads
are from is in [NOTICE.md](NOTICE.md).

## Old maps

Each picture is made smaller and is otherwise unchanged; looking closer fetches a larger copy of the
same file. Each is linked to the page that publishes it and to its licence. A picture in the public
domain has no licence to link: its page says why it is free.

| What | Picture | Maker | Licence |
|---|---|---|---|
`,
	Articles: `
## Articles

The words are whole sentences of these articles of the English Wikipedia, under
[CC BY-SA 4.0](https://creativecommons.org/licenses/by-sa/4.0/), each from the revision linked. The
place of a stop is that of the article about it.

`,
	Pages: `
## Other pages

| Source | Licence or terms |
|---|---|
`,
}

// Credits are the makers, licences and sources of all that is built in.
func Credits(all packed.Pages) string {
	from := map[string]cited.Source{}
	for _, w := range Words(all) {
		from[w.From.Address] = w.From
	}
	for _, v := range all.Voyages {
		for _, s := range v.Stops {
			if s.Place != nil {
				from[s.Found.Address] = s.Found
			}
		}
	}
	return sources.Credited(heads, named(all), slices.Collect(maps.Values(from)))
}
