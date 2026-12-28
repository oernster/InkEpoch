package sources

import (
	"cmp"
	"math"
	"slices"

	"remarkablepro-common/domain/geography"

	"inkepoch/internal/domain"
)

// How the sea lanes are thinned, in units of the grid. The source draws a lane
// from each port to each port in reach, so that many run side by side: a
// stretch beside a longer lane is drawn once. Of what is left, a lane mostly
// near others shows only closer in.
const (
	beside  = 5   // 0.1 of a degree: one line's width on the closest maps
	crowded = 40  // 0.8 of a degree: the least space between lanes on the wide maps
	mostly  = 0.5 // of a lane's length
	crosses = 30  // a lane beside another for less than this only crosses it
	scrap   = 40  // a stretch shorter than this leaves the lane beside it to come back
	pace    = 2   // from one spot looked at along a lane to the next
)

// trodden is the sea that lanes run through, in squares of side reach.
type trodden struct {
	reach float64
	cells map[[2]int][]spot
}

type spot struct{ x, y float64 }

func newTrodden(reach float64) *trodden {
	return &trodden{reach: reach, cells: map[[2]int][]spot{}}
}

func (t *trodden) cell(s spot) [2]int {
	return [2]int{int(math.Floor(s.x / t.reach)), int(math.Floor(s.y / t.reach))}
}

func (t *trodden) add(of []spot) {
	for _, s := range of {
		c := t.cell(s)
		t.cells[c] = append(t.cells[c], s)
	}
}

// near reports whether a lane runs within reach of s.
func (t *trodden) near(s spot) bool {
	c := t.cell(s)
	for dx := -1; dx <= 1; dx++ {
		for dy := -1; dy <= 1; dy++ {
			for _, o := range t.cells[[2]int{c[0] + dx, c[1] + dy}] {
				if math.Hypot(o.x-s.x, o.y-s.y) < t.reach {
					return true
				}
			}
		}
	}
	return false
}

// spots are the corners of a line with a spot at every pace between them.
func spots(line []geography.Point) (out []spot) {
	at := func(p geography.Point) spot { return spot{float64(p.X), float64(p.Y)} }
	for i, p := range line[1:] {
		a, b := at(line[i]), at(p)
		n := max(1, int(math.Hypot(b.x-a.x, b.y-a.y)/pace))
		for k := range n {
			part := float64(k) / float64(n)
			out = append(out, spot{a.x + (b.x-a.x)*part, a.y + (b.y-a.y)*part})
		}
	}
	return append(out, at(line[len(line)-1]))
}

func long(line []geography.Point) (sum float64) {
	for i, p := range line[1:] {
		sum += math.Hypot(float64(p.X)-float64(line[i].X), float64(p.Y)-float64(line[i].Y))
	}
	return sum
}

// thinned are the sea lanes with each that runs beside another drawn once, the
// longest kept; gone is how many are not drawn at all.
func thinned(lanes [][]geography.Point) (out []domain.Line, gone int) {
	lanes = slices.Clone(lanes)
	slices.SortStableFunc(lanes, func(a, b []geography.Point) int { return cmp.Compare(long(b), long(a)) })
	drawn, wide := newTrodden(beside), newTrodden(crowded)
	for _, l := range lanes {
		all := spots(l)
		apart := stretches(all, drawn)
		if len(apart) == 0 {
			gone++
		}
		drawn.add(all)
		for _, s := range apart {
			n := 0
			for _, at := range s {
				if wide.near(at) {
					n++
				}
			}
			small := float64(n) > mostly*float64(len(s))
			if !small {
				wide.add(s)
			}
			out = append(out, domain.NewLine(domain.SeaLane, small, straightened(s)))
		}
	}
	return out, gone
}

// stretches are the parts of a lane that run beside none drawn, each reaching
// the lane it leaves. A lane that is near none but where it crosses it is whole.
func stretches(lane []spot, drawn *trodden) (out [][]spot) {
	type part struct{ from, to int }
	var apart []part
	for i, s := range lane {
		switch n := len(apart); {
		case drawn.near(s):
		case n > 0 && (i-apart[n-1].to)*pace < crosses:
			apart[n-1].to = i + 1
		default:
			apart = append(apart, part{i, i + 1})
		}
	}
	for _, p := range apart {
		whole := p.from*pace < crosses && (len(lane)-p.to)*pace < crosses
		if whole {
			p = part{0, len(lane)}
		}
		if whole || (p.to-p.from)*pace >= scrap {
			out = append(out, lane[max(0, p.from-1):min(len(lane), p.to+1)])
		}
	}
	return out
}

// straightened is a run of spots as a line on the grid.
func straightened(of []spot) []geography.Point {
	line := make([][]float64, len(of))
	for i, s := range of {
		line[i] = []float64{s.x / geography.UnitsPerDegree, s.y / geography.UnitsPerDegree}
	}
	return onGrid(line)
}
