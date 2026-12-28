package packed

import (
	"errors"
	"math"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/packing"

	"inkepoch/internal/domain"
)

// The first lines of the two files, which name their formats.
const (
	citiesMagic = "InkEpoch cities 1\n"
	roadsMagic  = "InkEpoch roads 1\n"
)

// Limits past what the files could hold: a number over one is damage.
const (
	mostPeople = 1 << 30
	perDegree  = 1000 // the places are told to a thousandth of a degree
)

var errShort = errors.New("a line of fewer than two corners")

// EncodeCities is some cities as the file holds them.
func EncodeCities(all []domain.City) ([]byte, error) {
	var w packing.Writer
	place := func(v float64) { w.Signed(int(math.Round(v * perDegree))) }
	w.Count(len(all))
	for _, c := range all {
		w.Text(c.Name)
		w.Text(c.Article)
		place(c.Place.Lon)
		place(c.Place.Lat)
		w.Count(len(c.Also))
		for _, a := range c.Also {
			w.Text(a)
		}
		w.Count(len(c.Figures))
		for _, f := range c.Figures {
			w.Signed(int(f.Year))
			w.Count(f.People)
			w.Count(int(f.By))
		}
	}
	return w.Packed(citiesMagic)
}

// DecodeCities reads a file EncodeCities wrote.
func DecodeCities(file []byte) ([]domain.City, error) {
	r, err := packing.Open(file, citiesMagic)
	if err != nil {
		return nil, err
	}
	place := func() float64 { return float64(r.Signed()) / perDegree }
	out := make([]domain.City, r.Count(r.Left()))
	for i := range out {
		c := domain.City{Name: r.Text(), Article: r.Text(), Place: geography.Place{Lon: place(), Lat: place()}}
		c.Also = make([]string, r.Count(r.Left()))
		for j := range c.Also {
			c.Also[j] = r.Text()
		}
		c.Figures = make([]domain.Figure, r.Count(r.Left()))
		for j := range c.Figures {
			c.Figures[j] = domain.Figure{Year: domain.Year(r.Signed()), People: r.Count(mostPeople), By: domain.Teller(r.Count(int(domain.Tellers) - 1))}
		}
		out[i] = c
	}
	return out, r.Done()
}

// EncodeRoads is the sets of roads as the file holds them.
func EncodeRoads(all [domain.RoadSets]domain.RoadSet) ([]byte, error) {
	var w packing.Writer
	for _, s := range all {
		w.Signed(int(s.From))
		w.Signed(int(s.To))
		w.Count(len(s.Lines))
		var last geography.Point
		for _, l := range s.Lines {
			w.Count(int(l.Way))
			small := 0
			if l.Small {
				small = 1
			}
			w.Count(small)
			w.Count(len(l.Corners))
			for _, p := range l.Corners {
				w.Signed(int(p.X) - int(last.X))
				w.Signed(int(p.Y) - int(last.Y))
				last = p
			}
		}
	}
	return w.Packed(roadsMagic)
}

// DecodeRoads reads a file EncodeRoads wrote.
func DecodeRoads(file []byte) (out [domain.RoadSets]domain.RoadSet, err error) {
	r, err := packing.Open(file, roadsMagic)
	if err != nil {
		return out, err
	}
	const fewest = 2 // corners of a line
	for i := range out {
		s := domain.RoadSet{From: domain.Year(r.Signed()), To: domain.Year(r.Signed())}
		s.Lines = make([]domain.Line, r.Count(r.Left()))
		var x, y int
		for j := range s.Lines {
			way, small := domain.Way(r.Count(int(domain.Ways)-1)), r.Count(1) == 1
			corners := make([]geography.Point, r.Count(r.Left()))
			if len(corners) < fewest {
				r.Fail(errShort)
				return out, r.Done()
			}
			for k := range corners {
				x, y = x+r.Signed(), y+r.Signed()
				corners[k] = geography.Point{X: int16(x), Y: int16(y)}
			}
			s.Lines[j] = domain.NewLine(way, small, corners)
		}
		out[i] = s
	}
	return out, r.Done()
}
