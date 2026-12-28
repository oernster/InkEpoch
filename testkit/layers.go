package testkit

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/geography"

	"inkepoch/internal/domain"
)

// The cities of Layers by their numbers.
const (
	Ashford = iota
	Birchwood
	Lakeside
	Farwell
)

// The old maps of Layers by their numbers: one with a larger copy to fetch, one
// without and one of which little is known.
const (
	DrawnMap = iota
	WornMap
	LostMap
)

// SharperCopy is where the larger copy of DrawnMap is.
const SharperCopy = "https://example.com/drawn.jpg"

func at(lon, lat float64) *geography.Place { return &geography.Place{Lon: lon, Lat: lat} }

// line is a way through corners in degrees, two numbers each.
func line(w domain.Way, small bool, degrees ...int16) domain.Line {
	var corners []geography.Point
	for i := 0; i < len(degrees); i += 2 {
		corners = append(corners, geography.Point{X: degrees[i] * geography.UnitsPerDegree, Y: degrees[i+1] * geography.UnitsPerDegree})
	}
	return domain.NewLine(w, small, corners)
}

func wiki(title string) cited.Source {
	return cited.Source{Name: cited.FromWiki + title, Address: "https://en.wikipedia.org/w/index.php?oldid=7", Licence: "CC BY-SA 4.0", Revision: 7}
}

// Layers is what lies on the made-up world: four cities, three sets of roads, a
// voyage round the world and a guide to three ports, three old maps.
func Layers() *domain.Layers {
	found := wiki("A port")
	stop := func(name, when, sentence string, place *geography.Place) domain.Stop {
		return domain.Stop{Name: name, When: when, Sentence: sentence, Place: place, Found: found}
	}
	picture := cited.Picture{File: "A map.jpg", Address: "https://example.com/map", Maker: "A mapmaker", Licence: "Public domain", Copy: "https://example.com/map.jpg"}
	return domain.NewLayers(domain.Layers{
		Cities: []domain.City{
			{Name: "Ashford", Article: "Ashford", Place: *at(10, 10), Also: []string{"Eskeford"}, Figures: []domain.Figure{
				{Year: 900, People: 9_000, By: domain.Chandler}, {Year: 1000, People: 125_000, By: domain.Chandler}, {Year: 1000, People: 1_500_000, By: domain.Modelski},
				{Year: 1250, People: 30_000, By: domain.Buringh}, {Year: 1250, People: 30_000, By: domain.Chandler}}},
			{Name: "Birchwood", Article: "Birchwood (city)", Place: *at(45, 5), Figures: []domain.Figure{{Year: 1200, People: 400_000, By: domain.Buringh}}},
			{Name: "Lakeside", Article: "Lakeside", Place: *at(13, 10), Figures: []domain.Figure{{Year: 1270, People: 2_000, By: domain.Buringh}}},
			{Name: "Farwell", Article: "Farwell", Place: *at(0, 35), Figures: []domain.Figure{{Year: -500, People: 20_000, By: domain.Modelski}, {Year: 1100, People: 3_000, By: domain.Buringh}}},
		},
		Roads: [domain.RoadSets]domain.RoadSet{
			domain.Roman: {From: -312, To: 400, Lines: []domain.Line{line(domain.MainRoad, false, 0, 0, 10, 10, 20, 10), line(domain.SecondaryRoad, true, 0, 5, 10, 5),
				line(domain.SeaLane, false, 25, -5, 35, 5), line(domain.River, false, 5, 0, 5, 20)}},
			domain.Islamic: {From: 801, To: 1000, Lines: []domain.Line{line(domain.Road, false, 2, 2, 18, 2)}},
			domain.Northern: {From: 1350, To: 1650, Lines: []domain.Line{line(domain.Road, false, 2, 4, 18, 4), line(domain.Road, true, 2, 6, 18, 6),
				line(domain.UnsureRoad, false, 2, 8, 18, 8), line(domain.Water, false, 2, 12, 18, 12)}},
		},
		Voyages: []domain.Voyage{
			{Name: "A guide to the ports", Guide: true, When: "1st century", Way: "Ports named by a guide", Under: "Ports as a guide names them", Opens: 150,
				Stops:   []domain.Stop{stop("Oak", "", "Oak is the first.", at(0, 0)), stop("Elm", "", "Elm is the next.", nil), stop("Yew", "", "Yew is the last.", at(30, -10))},
				Article: "The guide", Source: cited.Source{Name: "A guide", Address: "https://example.com/guide", Licence: "Public domain"}},
			{Name: "Round the world", From: 1279, To: 1281, Opens: 1279, Article: "Voyage (journey)", Source: wiki("Voyage"),
				Stops: []domain.Stop{stop("Oak", "1 March 1279", "They left Oak on 1 March.", at(0, 0)), stop("Yew", "August 1280", "They reached Yew.", at(150, -10)),
					stop("Fir", "about 1280", "They saw Fir.", at(-120, 10)), stop("Oak", "2 May 1281", "They were home.", at(0, 0))}},
		},
		OldMaps: []domain.OldMap{
			{Key: "drawn", Name: "The drawn map", Maker: "A mapmaker", When: "about 1279", Holder: "A library", Opens: 1279, Article: "Drawn map",
				Words: cited.Words{Sentences: []string{"It was drawn by a mapmaker."}, From: wiki("Drawn map")}, Picture: picture, Sharper: SharperCopy},
			{Key: "worn", Name: "The worn map", When: "1300", Opens: 1300, Article: "Worn map",
				Words: cited.Words{Sentences: []string{"It is worn."}, From: wiki("Worn map")}, Picture: picture},
			{Key: "lost", Name: "The lost map", When: "undated", Fate: "Burnt", Article: "Lost map",
				Words: cited.Words{Sentences: []string{"It was burnt."}, From: wiki("Lost map")}, Picture: picture},
		},
	})
}
