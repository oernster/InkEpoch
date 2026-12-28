package domain

import (
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/geography"
)

// Stop is a place a voyage came to, with the sentence that says so. When is
// its date as the source gives it, empty for none. Place is nil where it is
// not settled (FR-061); Found is what gives it.
type Stop struct {
	Name, When, Sentence string
	Place                *geography.Place
	Found                cited.Source
}

// Voyage is a journey told stop by stop (FR-058). A Guide is no one journey
// but a book that names its stops in order; since none has a date, When, Way
// and Under say what the dates and the ends of a journey would. Article titles
// the page about it; Opens is the year of the atlas's map that it leads to
// (FR-062). Source is what its stops and their sentences are from.
type Voyage struct {
	Name             string
	Guide            bool
	When, Way, Under string
	From, To, Opens  Year
	Stops            []Stop
	Article          string
	Source           cited.Source
}

// Box is the box round the stops that have a place.
func (v Voyage) Box() geography.Box {
	var box geography.Box
	first := true
	for _, s := range v.Stops {
		if s.Place == nil {
			continue
		}
		x, y := s.Place.Units()
		at := geography.Box{West: x, East: x, South: y, North: y}
		if first {
			box, first = at, false
		}
		box = box.Join(at)
	}
	return box
}

// OldMap is a map by its own maker (FR-063). Opens is the year of the atlas's
// own map to compare it with, 0 where it has no date; Maker and Holder are
// empty where they are not known; Fate is what became of one that is lost.
// Words are the sentence shown of its article. Sharper is the address of a
// larger copy than the one built in, empty where none can be had.
type OldMap struct {
	Key, Name, Maker, When, Holder, Fate string
	Opens                                Year
	Article                              string
	Words                                cited.Words
	Picture                              cited.Picture
	Sharper                              string
}
