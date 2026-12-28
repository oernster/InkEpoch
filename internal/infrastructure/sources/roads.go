package sources

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"math"
	"slices"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/rings"

	"inkepoch/internal/domain"
)

// spans are the years each set of roads is known for, as its makers say.
var spans = [domain.RoadSets]domain.RoadSet{
	domain.Roman:    {From: -312, To: 400},
	domain.Islamic:  {From: 801, To: 1000},
	domain.Northern: {From: 1350, To: 1650},
}

// path is a line of a source with what it says of it.
type path[P any] struct {
	Properties P
	Geometry   struct {
		Type        string
		Coordinates json.RawMessage
	}
}

// lines are the lines of p, each a run of corners in degrees.
func (p path[P]) lines() ([][][]float64, error) {
	if p.Geometry.Type == "MultiLineString" {
		var many [][][]float64
		return many, json.Unmarshal(p.Geometry.Coordinates, &many)
	}
	var one [][]float64
	err := json.Unmarshal(p.Geometry.Coordinates, &one)
	return [][][]float64{one}, err
}

// segment is what Itiner-e says of a line.
type segment struct{ Type string }

var romanWays = map[string]domain.Way{"Main Road": domain.MainRoad, "Secondary Road": domain.SecondaryRoad, "Sea Lane": domain.SeaLane, "River": domain.River}

// edge is what Viabundus says of a line: one of zoom level 1 belongs on any
// map, one of 2 closer in; the rest are its byways.
type edge struct {
	Type      string
	Certainty int
	ZoomLevel int
}

const (
	farthest = 1
	closest  = 2
	unsure   = 3 // the certainty of a course that is a guess
)

// lands and waters are Viabundus's kinds of line.
var (
	lands  = map[string]bool{"land": true, "winter": true}
	waters = map[string]bool{"ferry": true, "river": true, "canal": true, "coast": true}
)

// Roads are the three sets of roads from their sources: each line put on the
// atlas's grid, the corners the grid cannot tell from a straight line left
// out. Nothing is joined, moved or added. left counts what is left out: what
// a source draws as a course on water that it is not sure of, since the key
// has no line for that, with the sea lanes that run beside another.
func Roads(roman, islamic, northern rings.File) (out [domain.RoadSets]domain.RoadSet, left int, err error) {
	for _, f := range []rings.File{roman, islamic, northern} {
		if err := pinned.Check(f.Name, f.Sum, f.Body); err != nil {
			return out, 0, err
		}
	}
	out = spans
	var lanes [][]geography.Point
	err = eachLine(roman, func(d *json.Decoder, take func(path[segment]) error) error {
		for d.More() {
			var p path[segment]
			if err := d.Decode(&p); err != nil {
				return err
			}
			if err := take(p); err != nil {
				return err
			}
		}
		return nil
	}, func(s segment, line []geography.Point) {
		switch w, known := romanWays[s.Type]; {
		case !known:
			left++
		case w == domain.SeaLane:
			lanes = append(lanes, line)
		default:
			out[domain.Roman].Lines = append(out[domain.Roman].Lines, domain.NewLine(w, w == domain.SecondaryRoad, line))
		}
	})
	if err != nil {
		return out, 0, err
	}
	kept, gone := thinned(lanes)
	left += gone
	out[domain.Roman].Lines = append(out[domain.Roman].Lines, kept...)
	if err = eachLine(islamic, collected[struct{}], func(_ struct{}, line []geography.Point) {
		out[domain.Islamic].Lines = append(out[domain.Islamic].Lines, domain.NewLine(domain.Road, false, line))
	}); err != nil {
		return out, 0, err
	}
	err = eachLine(northern, collected[edge], func(e edge, line []geography.Point) {
		if e.ZoomLevel > closest {
			return
		}
		w := domain.Road
		switch {
		case waters[e.Type] && e.Certainty == unsure:
			left++
			return
		case waters[e.Type]:
			w = domain.Water
		case !lands[e.Type]:
			left++
			return
		case e.Certainty == unsure:
			w = domain.UnsureRoad
		}
		out[domain.Northern].Lines = append(out[domain.Northern].Lines, domain.NewLine(w, e.ZoomLevel > farthest, line))
	})
	for i := range out {
		slices.SortStableFunc(out[i].Lines, func(a, b domain.Line) int {
			p, q := a.Corners[0], b.Corners[0]
			return cmp.Or(cmp.Compare(a.Way, b.Way), cmp.Compare(p.X, q.X), cmp.Compare(p.Y, q.Y))
		})
	}
	return out, left, err
}

// collected reads the lines of a collection.
func collected[P any](d *json.Decoder, take func(path[P]) error) error {
	var all struct{ Features []path[P] }
	if err := d.Decode(&all); err != nil {
		return err
	}
	for _, p := range all.Features {
		if err := take(p); err != nil {
			return err
		}
	}
	return nil
}

// eachLine hands on each line of f that is still one on the grid.
func eachLine[P any](f rings.File, read func(*json.Decoder, func(path[P]) error) error, each func(P, []geography.Point)) error {
	err := read(json.NewDecoder(bytes.NewReader(f.Body)), func(p path[P]) error {
		lines, err := p.lines()
		if err != nil {
			return err
		}
		for _, l := range lines {
			if on := onGrid(l); len(on) > 1 {
				each(p.Properties, on)
			}
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("%s: %w", f.Name, err)
	}
	return nil
}

// onGrid is a line in degrees on the grid, each corner once.
func onGrid(line [][]float64) (out []geography.Point) {
	snap := func(v float64) int16 { return int16(math.RoundToEven(v * geography.UnitsPerDegree)) }
	for _, c := range simple(line) {
		p := geography.Point{X: snap(c[0]), Y: snap(c[1])}
		if len(out) == 0 || out[len(out)-1] != p {
			out = append(out, p)
		}
	}
	return out
}

// simple is a line without the corners that lie within a unit of the grid of
// the straight line between those kept (Douglas and Peucker's rule).
func simple(line [][]float64) [][]float64 {
	if len(line) <= 2 {
		return line
	}
	const near = 1.0 / geography.UnitsPerDegree
	a, b := line[0], line[len(line)-1]
	far, at := 0.0, 0
	for i := 1; i < len(line)-1; i++ {
		if d := away(line[i], a, b); d > far {
			far, at = d, i
		}
	}
	if far <= near {
		return [][]float64{a, b}
	}
	return append(slices.Clone(simple(line[:at+1])), simple(line[at:])[1:]...)
}

// away is how far p is from the stretch from a to b.
func away(p, a, b []float64) float64 {
	dx, dy := b[0]-a[0], b[1]-a[1]
	t := 0.0
	if long := dx*dx + dy*dy; long > 0 {
		t = max(0, min(1, ((p[0]-a[0])*dx+(p[1]-a[1])*dy)/long))
	}
	return math.Hypot(p[0]-a[0]-t*dx, p[1]-a[1]-t*dy)
}

// ByWay counts the lines of s by what they are, then those for closer maps
// alone.
func ByWay(s domain.RoadSet) (all, small [domain.Ways]int) {
	for _, l := range s.Lines {
		all[l.Way]++
		if l.Small {
			small[l.Way]++
		}
	}
	return all, small
}
