package shot

import (
	"image"

	"remarkablepro-common/domain/geography"

	"inkepoch/internal/application"
	"inkepoch/internal/domain"
	"inkepoch/internal/ui/paint"
)

// The layers as Desk.Set takes them, in their order on the Layers page.
const (
	cities = iota
	roman
	islamic
	northern
)

// scene is a map with layers on it.
type scene struct {
	name string
	year domain.Year
	view geography.View
	on   []int
	city string // whose card is showing
}

func at(lon, lat float64, zoom int) geography.View {
	return geography.View{Middle: geography.Place{Lon: lon, Lat: lat}, Zoom: zoom}
}

var scenes = []scene{
	{name: "cities-world", year: 1500, view: domain.WholeWorld, on: []int{cities}},
	{name: "cities-close", year: 1500, view: at(9, 46, 3), on: []int{cities}},
	{name: "city-card", year: 1000, view: at(46, 32, 2), on: []int{cities}, city: "Baghdad"},
	{name: "roads-roman", year: 117, view: at(18, 41, 2), on: []int{roman}},
	{name: "roads-close", year: 117, view: at(13, 42, 4), on: []int{cities, roman}},
	{name: "roads-islamic", year: 900, view: at(40, 32, 2), on: []int{islamic}},
	{name: "roads-northern", year: 1500, view: at(14, 55, 3), on: []int{northern}},
	{name: "roads-away", year: 1279, view: domain.WholeWorld, on: []int{roman}},
}

// layered draws the maps with layers, then the pages beside the map.
func (d drawer) layered(add func(string, *image.RGBA)) {
	for _, s := range scenes {
		desk := d.desk(application.State{Year: s.year, View: s.view})
		for _, l := range s.on {
			desk.Set(l, true)
		}
		if s.city != "" {
			_, found := desk.FindList(s.city)
			desk.Show(found[len(found)-1], image.Point{})
			desk.Go(s.year)
		}
		add(s.name, alone(d.p, desk))
		if s.city != "" {
			add("city-figures", d.p.Figures(desk.Figures(), 0, "").Frame)
		}
	}
	const magellan, tidore, darwin, cocos, muziris, catalan = 4, 10, 8, 12, 8, 16
	desk := d.desk(application.State{Year: empire, View: domain.WholeWorld})
	desk.Set(cities, true)
	add("layers", d.p.Layers(desk.LayersPage()).Frame)
	add("voyages", d.p.Voyages(desk.VoyageRows()).Frame)
	add("voyage", d.p.Voyage(desk.Journey(magellan, tidore), "").Frame)
	add("voyage-long", d.p.Voyage(desk.Journey(darwin, cocos), "").Frame)
	add("ports", d.p.Voyage(desk.Journey(0, muziris), "").Frame)
	add("old-maps", d.p.OldMaps(desk.Layers.OldMaps, desk.OldMapsUnder(), catalan/paint.PerPage).Frame)
	m := desk.OldMap(catalan)
	add("old-map", d.p.OldMap(m, catalan, len(desk.Layers.OldMaps), "").Frame)
	add("old-map-close", d.p.Closer(m, application.Closer, nil, "").Frame)
	add("old-map-offline", d.p.Closer(m, application.Closer, nil, application.Sharper(m, false, true)).Frame)
}

func alone(p *paint.Painter, d *application.Desk) *image.RGBA {
	img, _ := p.Alone(d)
	return img
}

// drawer draws desks in one layout.
type drawer struct {
	p    *paint.Painter
	desk func(application.State) *application.Desk
}
