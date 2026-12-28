// Package speed times the maps; it holds no checks (TESTING.md says how to run it
// on the tablet).
package speed

import (
	"fmt"
	"image"
	"log"
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/infrastructure/borders"
	"inkepoch/internal/infrastructure/packed"
	"inkepoch/internal/ui/layout"
	"inkepoch/internal/ui/paint"
)

// opened opens the atlas on one state and keeps none.
type opened struct{ application.State }

func (o opened) Read() (application.State, error) { return o.State, nil }
func (opened) Write(application.State) error      { return nil }

// The maps timed (REQUIREMENTS.md 2.3): three views in four years.
var (
	timedYears = []domain.Year{117, 1650, 1914, 2000}
	timedViews = []struct {
		name string
		view geography.View
	}{
		{"world", domain.WholeWorld},
		{"mediterranean", geography.View{Middle: geography.Place{Lon: 17.5, Lat: 40}, Zoom: 2}},
		{"italy", geography.View{Middle: geography.Place{Lon: 12.5, Lat: 41.5}, Zoom: 4}},
	}
)

// The layers on: none, each and both (NFR-SPEED-002).
var timedLayers = []struct {
	name string
	on   []int
}{{"", nil}, {"+cities", []int{0}}, {"+roads", []int{1}}, {"+both", []int{0, 1}}}

// NFR-SPEED-001, NFR-SPEED-002: from a tap to the frame handed to AppLoad.
func BenchmarkMaps(b *testing.B) {
	fonts, err := canvas.NewFonts()
	if err != nil {
		b.Fatal(err)
	}
	atlas, err := borders.Load()
	if err != nil {
		b.Fatal(err)
	}
	layers, err := packed.Load()
	if err != nil {
		b.Fatal(err)
	}
	size := image.Pt(layout.Portrait.Width, layout.Portrait.Height)
	surface := make([]byte, qtfb.Bytes(size))
	time := func(b *testing.B, name string, turn qtfb.Turn, draw func() *image.RGBA) {
		b.Run(name, func(b *testing.B) {
			for b.Loop() {
				if err := qtfb.Pack(surface, draw(), size, turn); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
	for turn, g := range map[qtfb.Turn]layout.Geometry{qtfb.TurnNone: layout.Portrait, qtfb.TurnLeft: layout.Landscape} {
		p := paint.New(g, fonts, screens.About{}, atlas, paint.Built{Layers: layers, Picture: packed.Picture, Log: log.Default()})
		for _, v := range timedViews {
			for _, year := range timedYears {
				for _, l := range timedLayers {
					d := application.Open(atlas, layers, opened{application.State{Year: year, View: v.view}}, log.Default())
					for _, layer := range l.on {
						d.Set(layer, true)
					}
					time(b, fmt.Sprintf("%s/%s/%d%s", g.Layout, v.name, year, l.name), turn, func() *image.RGBA { frame, _ := p.Alone(d); return frame })
				}
			}
		}
		d := application.Open(atlas, layers, opened{}, log.Default())
		time(b, string(g.Layout)+"/voyage", turn, func() *image.RGBA { return p.Voyage(d.Journey(1, 0), "").Frame })
	}
}

// NFR-START-001: what is read before the first map.
func BenchmarkLoad(b *testing.B) {
	for b.Loop() {
		if _, err := packed.Load(); err != nil {
			b.Fatal(err)
		}
		if _, err := borders.Load(); err != nil {
			b.Fatal(err)
		}
	}
}
