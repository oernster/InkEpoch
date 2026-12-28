package application

import (
	"fmt"
	"image"
	"strconv"

	"remarkablepro-common/domain/letters"

	"inkepoch/internal/domain"
)

// What the pages say.
const (
	// NothingRecorded is the card of unrecorded land, the year on its second
	// line.
	NothingRecorded = "Nothing recorded here"
	inYear          = "in %s"
	// NoStates names a bookmark of a map with no state on it.
	NoStates = "no state on it"

	NoteKept    = "This map is kept."
	NoteNotKept = "The bookmarks could not be saved."

	gapName      = "nothing recorded"
	spanForm     = "%s to %s"
	countForm    = "%d on this map"
	largestForm  = "Largest: %s"
	notFoundForm = "No state or city has a word starting with %s."
	cityForm     = "City, %s"
)

// Titles of the screens opened over the map.
const (
	YearTitle      = "Go to a year"
	CompareTitle   = "Compare with which year?"
	FindTitle      = "Find a state or a city"
	BookmarksTitle = "Bookmarks"
	PlaceTitle     = "This place over time"
	KeepLabel      = "Keep this map"
	NoBookmarks    = "No maps are kept yet."
)

// Subtitle is the line under the app's name on the map page and on About.
const Subtitle = "Explore the world through the ages"

// Years is a run of years: "31 BCE to 394 CE"; one year alone is itself.
func Years(s domain.Span) string {
	if s.From == s.To {
		return s.From.String()
	}
	return fmt.Sprintf(spanForm, s.From, s.To)
}

// Count says how many states a map shows (FR-005).
func Count(m Map) string { return fmt.Sprintf(countForm, len(m.Records)) }

// mostLetters is how many letters the search takes: as many as fit its box.
const mostLetters = 22

// Entered is the search's letters once a key has been tapped.
func Entered(typed, types string, deletes bool) string {
	return letters.Entered(typed, types, deletes, mostLetters)
}

// Row is a line of a list: Hue colours its square, none when it is NoHue. A
// City has a dot in its place.
type Row struct {
	Hue         int
	City        bool
	Name, Under string
	// Removable rows carry a cross.
	Removable bool
}

// NoHue is a row without a colour.
const NoHue = -1

// List is a list's page: Action names the button above its rows, none when
// empty; Empty is what it says when it has no rows.
type List struct {
	Title, Action string
	Rows          []Row
	Empty         string
}

// PlaceList is who held the place tapped (FR-020), with the first year of
// each row.
func (d *Desk) PlaceList() (List, []domain.Year) {
	l := List{Title: PlaceTitle}
	var years []domain.Year
	p, ok := d.Place()
	if !ok {
		return l, nil
	}
	for _, s := range d.Atlas.History(p) {
		row := Row{Hue: NoHue, Name: gapName, Under: Years(s)}
		if s.Recorded {
			row.Hue, row.Name = d.Atlas.States[s.State].Hue, d.Atlas.States[s.State].Name
		}
		l.Rows = append(l.Rows, row)
		years = append(years, s.From)
	}
	return l, years
}

// BookmarkList is the maps kept (FR-030).
func (d *Desk) BookmarkList() List {
	l := List{Title: BookmarksTitle, Action: KeepLabel, Empty: NoBookmarks}
	for _, b := range d.marks {
		l.Rows = append(l.Rows, Row{Hue: NoHue, Name: b.Year.String(), Under: fmt.Sprintf(largestForm, b.Name), Removable: true})
	}
	return l
}

// Found is what a row of the search leads to: a state, else a city, by number.
type Found struct {
	City bool
	Of   int
}

// FindList is the states, then the cities, that typed finds with what each
// leads to (FR-027, FR-028, FR-052). A city whose article goes by another name
// than its own is listed by that: more than one is called London.
func (d *Desk) FindList(typed string) (List, []Found) {
	l := List{Title: FindTitle}
	var found []Found
	for _, i := range d.Atlas.Find(typed) {
		l.Rows = append(l.Rows, Row{Hue: d.Atlas.States[i].Hue, Name: d.Atlas.States[i].Name, Under: Years(d.Atlas.StateSpan(i))})
		found = append(found, Found{Of: i})
	}
	for _, i := range d.Layers.Find(typed) {
		c := d.Layers.Cities[i]
		span := domain.Span{From: c.Figures[0].Year, To: c.Figures[len(c.Figures)-1].Year}
		l.Rows = append(l.Rows, Row{Hue: NoHue, City: true, Name: c.Article, Under: fmt.Sprintf(cityForm, Years(span))})
		found = append(found, Found{City: true, Of: i})
	}
	if len(found) == 0 && typed != "" {
		l.Empty = fmt.Sprintf(notFoundForm, typed)
	}
	return l, found
}

// Show shows what a row of the search leads to (FR-029, FR-052). size is that
// of a single map.
func (d *Desk) Show(f Found, size image.Point) {
	if f.City {
		d.ShowCity(f.Of)
		return
	}
	d.ShowState(f.Of, size)
}

// Pad is the number pad for a year: what it asks, the digits typed so far
// and what is wrong with the last year entered.
type Pad struct {
	Title, Digits, Note string
}

// mostDigits is the length of the longest year the atlas holds.
const mostDigits = 4

// Typed is p with a digit more; one past the longest year is not taken.
func (p Pad) Typed(digit string) Pad {
	p.Note = ""
	if len(p.Digits) < mostDigits {
		p.Digits += digit
	}
	return p
}

// Deleted is p without its last digit.
func (p Pad) Deleted() Pad {
	p.Note = ""
	if p.Digits != "" {
		p.Digits = p.Digits[:len(p.Digits)-1]
	}
	return p
}

// PadHint tells what to do on the number pad.
const PadHint = "Tap the year, then BCE or CE."

// NoteHeld says which years there are (FR-035).
func NoteHeld() string {
	return fmt.Sprintf("The atlas runs from %s to %s.", domain.FirstYear, domain.LastYear)
}

// NoteSame says why a year cannot be compared (FR-026).
func NoteSame(y domain.Year) string { return fmt.Sprintf("%s is already showing.", y) }

// Enter does what the pad asks with its digits in era: shows that year, else
// compares it. It is false, with the reason on the pad, when it cannot.
func (d *Desk) Enter(p Pad, era domain.Era) (Pad, bool) {
	number, _ := strconv.Atoi(p.Digits) // no digits is year 0, which is not held
	y, held := domain.Entered(number, era)
	switch {
	case !held:
		p.Digits, p.Note = "", NoteHeld()
		return p, false
	case p.Title != CompareTitle:
		d.Go(y)
	case !d.Compare(y):
		p.Digits, p.Note = "", NoteSame(y)
		return p, false
	}
	return p, true
}
