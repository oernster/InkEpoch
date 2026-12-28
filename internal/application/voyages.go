package application

import (
	"fmt"
	"math"
	"strings"
	"unicode"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/geography"

	"inkepoch/internal/domain"
)

// VoyageRow is a journey in the list of them (FR-058).
type VoyageRow struct{ Name, Way, When, Stops string }

// Stop is one of a voyage. Short is its date as the list has room for it, else
// that its place is not settled; Place is nil then (FR-061).
type Stop struct {
	Name, When, Short string
	Place             *geography.Place
}

// Journey is a voyage's page with one of its stops chosen (FR-059). World says
// whether the whole world is shown; Box is what is shown else.
type Journey struct {
	Title, Under  string
	Stops         []Stop
	Chosen        int
	Heading, Told string
	Credit        string
	World         bool
	Box           geography.Box
	Opens         domain.Year
	Article, Read string
}

// The words of the voyages.
const (
	VoyagesTitle = "Voyages"
	VoyagesUnder = "Journeys told stop by stop"
	// Joins is said on every voyage (FR-060).
	Joins       = "Each dashed line only joins two stops. It is not the way taken."
	VoyageStops = "Stops and dates: Wikipedia, CC BY-SA 4.0."
	VoyageGuide = "The guide: the Periplus, translated by W. H. Schoff, 1912, public domain."

	stopsForm   = "%d stops"
	unsettled   = "place not settled"
	stopForm    = "%d. %s"
	stopOnForm  = "%d. %s, %s"
	quoteForm   = "“%s”"
	voyageForm  = "Stops and words: %s, CC BY-SA 4.0."
	guideCredit = "Words: the Periplus, translated by W. H. Schoff, public domain. Places: Wikipedia, CC BY-SA 4.0."
	worldForm   = "The world in %s"
	readGuide   = "Read about the guide"
	// ReadLabel names the button to an article.
	ReadLabel = "Read about it"

	monthLetters = 3
	halfRound    = 180 // degrees: a line longer than this goes the other way round
)

// WorldLabel names the button to the atlas's own map of a year, its era told
// where the number alone would not say it is a year.
func WorldLabel(y domain.Year) string {
	const plain = 1000
	if y >= plain {
		return fmt.Sprintf(worldForm, domain.StopLabel(y))
	}
	return fmt.Sprintf(worldForm, y)
}

func quoted(s string) string { return fmt.Sprintf(quoteForm, s) }

// inWiki names an article of Wikipedia as a credit does.
func inWiki(s cited.Source) string {
	return "Wikipedia, " + quoted(strings.TrimPrefix(s.Name, cited.FromWiki))
}

// VoyageRows are the journeys, the oldest first.
func (d *Desk) VoyageRows() (out []VoyageRow) {
	for _, v := range d.Layers.Voyages {
		first, last := v.Stops[0], v.Stops[len(v.Stops)-1]
		row := VoyageRow{Name: v.Name, Way: v.Way, When: v.When, Stops: fmt.Sprintf(stopsForm, len(v.Stops))}
		if !v.Guide {
			row.Way, row.When = fmt.Sprintf(spanForm, first.Name, last.Name), Run(v.From, v.To)
		}
		out = append(out, row)
	}
	return out
}

// Journey is the page of voyage i with its stop chosen shown.
func (d *Desk) Journey(i, chosen int) Journey {
	v := d.Layers.Voyages[i]
	first, last, at := v.Stops[0], v.Stops[len(v.Stops)-1], v.Stops[chosen]
	j := Journey{
		Title: v.Name, Under: v.Under, Chosen: chosen, Heading: fmt.Sprintf(stopOnForm, chosen+1, at.Name, at.When), Told: quoted(at.Sentence),
		Credit: fmt.Sprintf(voyageForm, inWiki(v.Source)), Box: v.Box(), Opens: v.Opens, Article: v.Article, Read: ReadLabel,
	}
	if v.Guide {
		j.Heading, j.Credit, j.Read = fmt.Sprintf(stopForm, chosen+1, at.Name), guideCredit, readGuide
	} else {
		j.Under = fmt.Sprintf(spanForm, first.When, last.When)
	}
	var was *geography.Place
	for _, s := range v.Stops {
		short := shortDate(s.When)
		if s.Place == nil {
			short = unsettled
		}
		j.Stops = append(j.Stops, Stop{Name: s.Name, When: s.When, Short: short, Place: s.Place})
		if s.Place == nil {
			continue
		}
		j.World = j.World || was != nil && math.Abs(s.Place.Lon-was.Lon) > halfRound
		was = s.Place
	}
	return j
}

// shortDate is a date with its month cut to three letters.
func shortDate(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if unicode.IsUpper([]rune(w)[0]) && len(w) > monthLetters {
			words[i] = w[:monthLetters]
		}
	}
	return strings.Join(words, " ")
}

// ShowYear leaves a page for the atlas's own map of a year, with no card.
func (d *Desk) ShowYear(y domain.Year) {
	d.Close()
	d.Go(y)
}
