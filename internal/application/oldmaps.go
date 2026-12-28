package application

import (
	"fmt"
	"image"
	"math"
	"unicode"

	"inkepoch/internal/domain"
)

// Fact is a line of what is known of an old map.
type Fact struct{ Label, Says string }

// OldMap is the page of one of the old maps (FR-064). Opens is the year its
// button leads to, 0 for none (FR-067); Sharper is the address of a larger copy
// than the one built in, empty for none.
type OldMap struct {
	Key, Title, Under string
	Facts             []Fact
	Told, From        string
	Credit            string
	Place             string
	Opens             domain.Year
	Article           string
	Sharper           string
}

// The words of the old maps.
const (
	OldMapsTitle  = "Old maps"
	OldMapsHint   = "Tap a map to look at it."
	OldMapsCredit = "Pictures: Wikimedia Commons, each with its own credit on its page."
	oldMapsUnder  = "%d maps by their makers, the oldest first"
	mapOfForm     = "Map %d of %d"
	fromForm      = "%s, CC BY-SA 4.0"
	pictureForm   = "Picture: %s, %s, by way of Wikimedia Commons."
	inPublic      = "Public domain"
	inPublicSaid  = "public domain"
	// BoxSays tells of the red box of the closer look.
	BoxSays = "The red box shows the part you see."

	// What is said of the copy that is looked at closer (FR-066).
	SharperComing = "Fetching a sharper copy"
	SharperFailed = "The sharper copy could not be fetched: this is the one built in, enlarged."
	SharperNone   = "There is no sharper copy to fetch: this is the one built in, enlarged."
)

// OldMapsUnder is the line under the title of the list of old maps.
func (d *Desk) OldMapsUnder() string { return fmt.Sprintf(oldMapsUnder, len(d.Layers.OldMaps)) }

// OldMap is the page of the old map i.
func (d *Desk) OldMap(i int) OldMap {
	m := d.Layers.OldMaps[i]
	when := []rune(m.When)
	when[0] = unicode.ToUpper(when[0])
	licence := m.Picture.Licence
	if licence == inPublic {
		licence = inPublicSaid
	}
	out := OldMap{
		Key: m.Key, Title: m.Name, Under: string(when), Told: quoted(m.Words.Sentences[0]), From: fmt.Sprintf(fromForm, inWiki(m.Words.From)),
		Credit: fmt.Sprintf(pictureForm, m.Picture.Maker, licence), Place: fmt.Sprintf(mapOfForm, i+1, len(d.Layers.OldMaps)),
		Opens: m.Opens, Article: m.Article, Sharper: m.Sharper,
	}
	for _, f := range []Fact{{"Maker", m.Maker}, {"Made", m.When}, {"Kept at", m.Holder}, {"Fate", m.Fate}} {
		if f.Says != "" {
			out.Facts = append(out.Facts, f)
		}
	}
	return out
}

// Sharper is what is said of the copy looked at closer: nothing once the larger
// one is had.
func Sharper(m OldMap, had, tried bool) string {
	switch {
	case had:
		return ""
	case m.Sharper == "":
		return SharperNone
	case tried:
		return SharperFailed
	}
	return SharperComing
}

// Look is the part of an old map looked at closer: how many times it has been
// doubled from the whole and the middle of the part, across and down from 0 to
// 1.
type Look struct {
	Level int
	X, Y  float64
}

// Closer is the look first taken: at the middle, as few steps in as fill the
// room.
var Closer = Look{Level: filling, X: middle, Y: middle}

const (
	middle  = 0.5
	filling = math.MinInt
	// Coarsest is how many pixels of the page one of the picture may take: past
	// that nothing more is seen.
	Coarsest = 4
)

// Seen is a look worked out for a picture of a size in a room of another: the
// part of the picture seen, how large it is drawn and which ways lead further.
type Seen struct {
	Look
	Part                         image.Rectangle
	Drawn, own                   image.Point
	In, Out, Left, Right, Up, Dn bool
}

// scale is how large a pixel of a picture is drawn after so many doublings.
func scale(own, room image.Point, level int) float64 {
	return math.Ldexp(min(float64(room.X)/float64(own.X), float64(room.Y)/float64(own.Y)), level)
}

// most is how often the whole picture can be doubled, at least once.
func most(own, room image.Point) (level int) {
	for level = 1; scale(own, room, level+1) <= Coarsest; level++ {
	}
	return level
}

// See is l held to what a picture of size own has in a room.
func (l Look) See(own, room image.Point) Seen {
	top := most(own, room)
	if l.Level == filling {
		fills := max(float64(room.X)/float64(own.X), float64(room.Y)/float64(own.Y))
		for l.Level = 1; l.Level < top && scale(own, room, l.Level) < fills; l.Level++ {
		}
	}
	l.Level = max(0, min(l.Level, top))
	k := scale(own, room, l.Level)
	side := func(own, room int, at float64) (from, to, drawn int, middle float64) {
		wide := min(float64(own), float64(room)/k)
		start := max(0, min(at*float64(own)-wide/2, float64(own)-wide))
		return int(math.Round(start)), int(math.Round(start + wide)), int(math.Round(wide * k)), (start + wide/2) / float64(own)
	}
	s := Seen{In: l.Level < top, Out: l.Level > 0, own: own}
	s.Part.Min.X, s.Part.Max.X, s.Drawn.X, l.X = side(own.X, room.X, l.X)
	s.Part.Min.Y, s.Part.Max.Y, s.Drawn.Y, l.Y = side(own.Y, room.Y, l.Y)
	s.Left, s.Right = s.Part.Min.X > 0, s.Part.Max.X < own.X
	s.Up, s.Dn = s.Part.Min.Y > 0, s.Part.Max.Y < own.Y
	s.Look = l
	return s
}

// Zoomed is the look one step in, else out, about the same middle.
func (s Seen) Zoomed(by int) Look { return Look{Level: s.Level + by, X: s.X, Y: s.Y} }

// Moved is the look by so many parts of what is seen across and down.
func (s Seen) Moved(across, down float64) Look {
	return Look{Level: s.Level, X: s.X + across*float64(s.Part.Dx())/float64(s.own.X), Y: s.Y + down*float64(s.Part.Dy())/float64(s.own.Y)}
}
