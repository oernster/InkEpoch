// Command packpages holds the voyages and the old maps built into the atlas to
// their published sources (REQUIREMENTS.md 4.1) and makes the pictures. The two
// lists it reads are the ones built in, kept by hand in
// internal/infrastructure/packed/data: it changes neither and says what is
// wrong. Every answer is kept in build/sources, so a second run asks for
// nothing:
//
//	go run ./cmd/packpages
//	go run ./cmd/packpages -only photographs
//	go run ./cmd/packpages -kept
package main

import (
	"context"

	shared "remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/ui/canvas"

	"inkepoch/internal/infrastructure/packed"
	"inkepoch/internal/infrastructure/sources"
)

// agent is how the command names itself to the sites it asks.
const agent = "InkEpoch-research/0.1 (https://paperdev.ink/)"

// packer is what the parts work with.
type packer struct {
	shared.Holding
	all packed.Pages
}

// parts are what can be done alone, in the order it is done.
func (p packer) parts() []shared.Part {
	articles, pages := sources.Passages(p.all)
	return []shared.Part{
		{Name: "articles", Do: func(ctx context.Context) (string, error) { return p.Articles(ctx, articles) }},
		{Name: "pages", Do: func(ctx context.Context) (string, error) { return p.Pages(ctx, pages, shared.Reading{}) }},
		{Name: "photographs", Do: func(ctx context.Context) (string, error) {
			return p.Photographs(ctx, canvas.Whole, packed.Photographs, sources.Shots(p.all))
		}},
		{Name: "credits", Do: func(context.Context) (string, error) { return p.WriteCredits(sources.Credits(p.all)) }},
	}
}

func main() {
	shared.Command(agent, func(by shared.Holding) ([]shared.Part, error) {
		all, err := packed.LoadPages()
		return packer{by, all}.parts(), err
	})
}
