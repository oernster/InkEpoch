package application

import (
	"fmt"
	"slices"
	"strings"

	"remarkablepro-common/domain/figures"

	"inkepoch/internal/domain"
)

// roads are the words of a set of roads. Kept is its name in the state's file,
// which stays as it is. Go is the year its button on the Layers page leads to.
type roads struct {
	Kept, Name, Short string
	Says, Waits       string
	Credit            string
	Go                domain.Year
}

var roadWords = [domain.RoadSets]roads{
	domain.Roman: {
		Kept: "roman", Name: "Roman roads and sea lanes", Short: "Roman roads",
		Says:   "Most are conjectured and have no date of their own: every one is drawn for any year from %s. Sea lanes that run together are drawn once.",
		Waits:  "Smaller roads and sea lanes show closer in.",
		Credit: "Roads: Itiner-e, CC BY 4.0, simplified.", Go: 117,
	},
	domain.Islamic: {
		Kept: "islamic", Name: "Roads of the Islamic lands", Short: "Roads of the Islamic lands",
		Says:   "These are the roads of the 9th and 10th centuries; every one is drawn for any year from %s.",
		Credit: "Roads: al-Thurayyā, CC BY 4.0, after Cornu's atlas, simplified.", Go: 900,
	},
	domain.Northern: {
		Kept: "northern", Name: "Roads of northern Europe", Short: "Roads of northern Europe",
		Says:   "These are the roads of %s; every one is drawn for any year between them.",
		Waits:  "Smaller roads show closer in.",
		Credit: "Roads: Viabundus 2.1, CC BY 4.0, simplified.", Go: 1500,
	},
}

// linesAre says what the map's own lines are once roads take its colours away.
const linesAre = "Black lines are borders."

// wayNames name the kinds of line in the key.
var wayNames = [domain.Ways]string{
	domain.MainRoad: "Main road", domain.SecondaryRoad: "Secondary road", domain.Road: "Road", domain.UnsureRoad: "Road, course unsure",
	domain.SeaLane: "Sea lane", domain.River: "River with boats", domain.Water: "River, canal or ferry",
}

// WayName is the key's name for a kind of line.
func WayName(w domain.Way) string { return wayNames[w] }

// Legend is what the key under the map tells: the dots when Cities is on, the
// kinds of line of the Roads drawn, none when that is nil; Says is what they are;
// else, in Says, when the sets that are on are known for.
type Legend struct {
	Cities bool
	Roads  *domain.RoadSet
	Ways   []domain.Way
	Says   string
	credit string
}

// Empty reports whether there is nothing to tell.
func (l Legend) Empty() bool { return !l.Cities && l.Says == "" }

// Legend is the key of the map showing. Nothing lies on two maps compared.
func (d *Desk) Legend() Legend {
	if d.Comparing() {
		return Legend{}
	}
	l, away := Legend{Cities: d.cities}, []string{}
	for i, on := range d.roads {
		if !on {
			continue
		}
		set, w := &d.Layers.Roads[i], roadWords[i]
		if !set.Covers(d.years[0]) {
			away = append(away, fmt.Sprintf(awayForm, w.Short, d.runOf(i)))
			continue
		}
		l.Roads, l.credit = set, w.Credit
		waits := false
		l.Ways, waits = set.Ways(d.view.Zoom)
		l.Says = fmt.Sprintf(w.Says, d.runOf(i))
		if waits {
			l.Says += " " + w.Waits
		}
		l.Says += " " + linesAre
	}
	if l.Roads == nil {
		l.Says = strings.Join(away, " ")
	}
	return l
}

const awayForm = "%s: %s."

// runOf is the years a set of roads is known for.
func (d *Desk) runOf(set int) string {
	s := d.Layers.Roads[set]
	return Run(s.From, s.To)
}

// Run is a run of years with the era said once where one is enough: "1350 to
// 1650", "312 BCE to 400 CE".
func Run(from, to domain.Year) string {
	if from > 0 {
		return fmt.Sprintf(runForm, int(from), int(to))
	}
	return fmt.Sprintf(spanForm, from, to)
}

// Layered reports whether any layer is on (FR-037).
func (d *Desk) Layered() bool { return d.cities || slices.Contains(d.roads[:], true) }

// What the key says of the dots (FR-044 to FR-046).
const (
	DotsTitle   = "People, at least:"
	drawnForm   = "%s of %s cities drawn: zoom in for more."
	allForm     = "All %s cities here are drawn."
	oneCity     = "1 city has a figure here."
	noCity      = "No figures for this part of the map in this year."
	hollowForm  = "Hollow: the last figure is %d to %d years old."
	nameMillion = " million"
	million     = 1_000_000
)

// SizeLabel is the least people of a dot of size i.
func SizeLabel(i int) string { return Round(domain.Sizes[i]) }

// HollowSays is what a hollow dot means (FR-042).
func HollowSays() string { return fmt.Sprintf(hollowForm, domain.Fresh+1, domain.Old) }

// CitySays is how many of the cities in view are drawn.
func CitySays(drawn, of int) string {
	switch {
	case of == 0:
		return noCity
	case drawn < of:
		return fmt.Sprintf(drawnForm, People(drawn), People(of))
	case of == 1:
		return oneCity
	}
	return fmt.Sprintf(allForm, People(of))
}

// People is a number with commas between its thousands.
func People(n int) string { return figures.Decimal{Digits: int64(n)}.String() }

// Round is a round number as briefly as it is said.
func Round(n int) string {
	if n >= million {
		return People(n/million) + nameMillion
	}
	return People(n)
}

// Switch is a layer that can be on in the year showing.
type Switch struct {
	Name, Says string
	On         bool
	// Layer is what Desk.Set takes.
	Layer int
}

// AwayRoads is a set of roads that the year showing is not one of (FR-039).
type AwayRoads struct {
	Name, Says, Go string
	Year           domain.Year
}

// LayersPage is what lies on the map and the pages beside it (FR-038).
type LayersPage struct {
	Under            string
	Switches         []Switch
	Away             []AwayRoads
	Voyages, OldMaps string
}

// The Layers page's words. NoSource stands at its foot (FR-057).
const (
	LayersTitle  = "Layers"
	ShownTitle   = "Shown on the map"
	AwayTitle    = "Not for this year"
	PagesTitle   = "Pages of their own"
	NoSource     = "No free source was found for the lines of the Silk Road or of the Sahara, so they are not drawn."
	citiesName   = "Cities"
	layersUnder  = "What lies on the map of %s"
	citiesForm   = "%s cities have a figure of %s or of the %d years before it."
	coversForm   = "Shown for any year from %s."
	knownForm    = "Known for %s."
	goForm       = "Go to %s"
	voyagesForm  = "%d journeys, stop by stop"
	oldMapsForm  = "%d maps, the oldest of %s"
	runForm      = "%d to %d"
	CitiesLayer  = 0
	firstRoadSet = 1
)

// LayersPage is that of the year showing.
func (d *Desk) LayersPage() LayersPage {
	y := d.years[d.own]
	p := LayersPage{
		Under:    fmt.Sprintf(layersUnder, y),
		Switches: []Switch{{Name: citiesName, Says: fmt.Sprintf(citiesForm, People(d.Layers.Telling(y)), y, domain.Old), On: d.cities, Layer: CitiesLayer}},
		Voyages:  fmt.Sprintf(voyagesForm, len(d.Layers.Voyages)),
		OldMaps:  fmt.Sprintf(oldMapsForm, len(d.Layers.OldMaps), d.Layers.OldMaps[0].Opens),
	}
	for i, w := range roadWords {
		if d.Layers.Roads[i].Covers(y) {
			p.Switches = append(p.Switches, Switch{Name: w.Name, Says: fmt.Sprintf(coversForm, d.runOf(i)), On: d.roads[i], Layer: firstRoadSet + i})
			continue
		}
		p.Away = append(p.Away, AwayRoads{Name: w.Name, Says: fmt.Sprintf(knownForm, d.runOf(i)), Go: fmt.Sprintf(goForm, domain.StopLabel(w.Go)), Year: w.Go})
	}
	return p
}

// Set puts a layer on, else takes it off (FR-037, FR-040). A city's card goes
// with the cities.
func (d *Desk) Set(layer int, on bool) {
	if layer == CitiesLayer {
		d.cities = on
		if d.city != noCityChosen {
			d.Close()
		}
	} else {
		d.roads[layer-firstRoadSet] = on
	}
	_ = d.save()
}

// kept are the names of the sets that are on, as the state's file has them.
func (d *Desk) kept() (out []string) {
	for i, on := range d.roads {
		if on {
			out = append(out, roadWords[i].Kept)
		}
	}
	return out
}

// Credits are the lines under the map, in two at most: wide is one with room
// for the longer words (FR-011, FR-068).
func Credits(l Legend, wide bool) []string {
	first := shortCredit
	if wide {
		first = strings.Join([]string{bordersCredit, CoastsCredit}, " ")
	}
	switch {
	case l.Cities && l.Roads != nil:
		roads, _, _ := strings.Cut(l.credit, ", after")
		roads = strings.TrimSuffix(roads, ", simplified.")
		return []string{first + " " + strings.TrimSuffix(roads, ".") + ".", peopleCredit}
	case l.Roads != nil:
		return []string{first, l.credit}
	case l.Cities:
		return []string{first + " " + greyCredit, peopleCredit}
	case wide:
		return []string{first + " " + greyCredit}
	}
	return []string{bordersCredit, CoastsCredit + " " + greyCredit}
}

// The credits every map carries (FR-011, FR-002).
const (
	bordersCredit = "Borders: Cliopatria (Seshat project), CC BY 4.0, simplified."
	CoastsCredit  = "Coasts: Natural Earth, as they are today."
	greyCredit    = "Grey: nothing recorded."
	shortCredit   = "Borders: Cliopatria, CC BY 4.0. Coasts: Natural Earth."
	peopleCredit  = "City figures: Chandler and Modelski (Reba and others, 2016), CC BY 4.0; Buringh, CC0."
)
