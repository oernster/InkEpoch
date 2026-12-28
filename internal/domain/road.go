package domain

import "remarkablepro-common/domain/geography"

// Way is a kind of line that people or goods went by.
type Way int

const (
	MainRoad Way = iota
	SecondaryRoad
	Road
	UnsureRoad
	SeaLane
	River
	Water
	Ways
)

// RoadSets number the sets of roads.
const (
	Roman = iota
	Islamic
	Northern
	RoadSets
)

// Line is a piece of a way as its source draws it, put on the borders' grid.
// A Small one shows only closer in (FR-054).
type Line struct {
	Way     Way
	Small   bool
	Corners []geography.Point
	Box     geography.Box
}

// NewLine is the line through corners.
func NewLine(w Way, small bool, corners []geography.Point) Line {
	return Line{Way: w, Small: small, Corners: corners, Box: geography.NewRing(corners).Box}
}

// CloseIn is the doublings from which the small lines show (FR-054).
const CloseIn = 4

// Shows reports whether l shows on a map of some doublings.
func (l Line) Shows(zoom int) bool { return !l.Small || zoom >= CloseIn }

// RoadSet is a source's roads, known for the years From to To. None has a year
// of its own, so all show in every one of them.
type RoadSet struct {
	From, To Year
	Lines    []Line
}

// Covers reports whether the set is known for y (FR-053).
func (s RoadSet) Covers(y Year) bool { return s.From <= y && y <= s.To }

// Ways are the kinds of line of s on a map of some doublings, in the order of
// the kinds; waits is whether some show only closer in.
func (s RoadSet) Ways(zoom int) (shown []Way, waits bool) {
	var there [Ways]bool
	for _, l := range s.Lines {
		if l.Shows(zoom) {
			there[l.Way] = true
		} else {
			waits = true
		}
	}
	for w, is := range there {
		if is {
			shown = append(shown, Way(w))
		}
	}
	return shown, waits
}
