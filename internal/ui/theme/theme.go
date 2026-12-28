// Package theme is where the atlas's colours live: the shared module's, with
// the greys of the map. Only pure hues are used beside them, since a muted
// shade reads as grey on the panel (NFR-COLOUR-001).
package theme

import (
	"image/color"

	shared "remarkablepro-common/ui/theme"

	"inkepoch/internal/domain"
)

// The page's ground and its ink, the timeline's marker and the greys: land
// with nothing recorded, the line of a coast and a button that does nothing.
var (
	White  = shared.White
	Black  = shared.Black
	Marker = shared.Red
	Idle   = shared.Idle

	Land  = color.RGBA{0xdd, 0xdd, 0xdd, 0xff}
	Coast = color.RGBA{0x88, 0x88, 0x88, 0xff}
)

// The lines of the roads and of the voyages (FR-053, FR-060) and the marks of
// a chart, by whose figures they are.
var (
	Road       = shared.Red
	LesserRoad = shared.Orange
	Water      = shared.Blue
	Joins      = shared.Red
	Seen       = shared.Red

	Tellers = [domain.Tellers]color.RGBA{domain.Buringh: shared.Cyan, domain.Chandler: shared.Red, domain.Modelski: shared.Yellow}

	// Line is a thin line between rows; Note says what came of something asked
	// for.
	Line = shared.Line
	Note = shared.Note
)

var hues = [domain.Hues]color.RGBA{shared.Red, shared.Orange, shared.Yellow, shared.Green, shared.Cyan, shared.Blue, shared.Purple}

// Hue is the colour of number i that states are filled with (FR-003).
func Hue(i int) color.RGBA { return hues[i] }
