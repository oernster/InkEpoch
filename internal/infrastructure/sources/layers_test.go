package sources

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/rings"

	"inkepoch/internal/domain"
)

// The files of figures as their makers write them, a city or two in each.
var figureFiles = map[string]string{
	ChandlerFile: "City,OtherName,Country,BC_430,AD_900,AD_1000,AD_1100,AD_1300\n" +
		"Ashford,Eske,Ashland,\"3,000\",900,20000,2000,21000\n" + "M\xfcnster,,Ashland,,5000,,,\n",
	AncientFile: "City,Country,BC_500\nAshford,Ashland,2500\n",
	ModernFile:  "City,Country,AD_2000\nAshford,Ashland,1.5e6\n",
	BuringhFile: "city\tcountry\tyear\tinhabitantsin000-s\tnatureofestimate\n" +
		"Ashford\tAshland\t1000\t22,5\t\nAshford\tAshland\t1050\t30\tinterpolated\nAshford\tAshland\t1150\t\t\nAshford\tAshland\t1200\t0\t\n",
}

const joined = `[{"Name":"Ashford","Article":"Ashford","Lat":10,"Lon":12,"Also":["Eske"],"Rows":[{"File":"Chandler","City":"Ashford","Line":2},
{"File":"Modelski ancient","City":"Ashford","Line":2},{"File":"Modelski modern","City":"Ashford","Line":2},{"File":"Buringh","City":"Ashford","Country":"Ashland"}]},
{"Name":"Münster","Article":"Münster","Rows":[{"File":"Chandler","City":"Münster","Line":3}]}]`

func figureBench(plant ...string) map[string]rings.File {
	out, swap := map[string]rings.File{}, strings.NewReplacer(plant...)
	for name, body := range figureFiles {
		out[name] = file(name, swap.Replace(body))
	}
	return out
}

// FR-043, NFR-DATA-002: a city has the figures its sources state, each with who
// states it; one below a thousand, a slip of typing and one worked out by its
// maker are left out; none is added.
func TestTheFiguresAreTheSources(t *testing.T) {
	t.Parallel()
	got, left, err := cities([]byte(joined), figureBench())
	if err != nil {
		t.Fatal(err)
	}
	want := []domain.Figure{
		{Year: -500, People: 2500, By: domain.Modelski}, {Year: -430, People: 3000, By: domain.Chandler}, {Year: 1000, People: 22500, By: domain.Buringh},
		{Year: 1000, People: 20000, By: domain.Chandler}, {Year: 1300, People: 21000, By: domain.Chandler}, {Year: 2000, People: 1_500_000, By: domain.Modelski},
	}
	// 2,000 between 20,000 and 21,000 is ten times less than both. The three
	// span 300 years: it stays.
	want = slices.Insert(want, 4, domain.Figure{Year: 1100, People: 2000, By: domain.Chandler})
	if len(got) != 2 || !slices.Equal(got[0].Figures, want) || left != 1 {
		t.Errorf("%d left out; Ashford has %+v", left, got[0].Figures)
	}
	if c := got[0]; c.Place != (geography.Place{Lon: 12, Lat: 10}) || !slices.Equal(c.Also, []string{"Eske"}) || got[1].Name != "Münster" {
		t.Errorf("the cities are %+v", got)
	}
	got, left, err = cities([]byte(joined), figureBench("AD_1300", "AD_1200"))
	if err != nil || left != 2 || slices.ContainsFunc(got[0].Figures, func(f domain.Figure) bool { return f.Year == 1100 }) {
		t.Errorf("a slip of typing is kept: %+v, %v", got[0].Figures, err)
	}
	if kept := sound("Gelibolu", figures{1000: 500_000, 1100: 9000}); len(kept) != 1 || kept[1100] != 9000 {
		t.Errorf("a figure read by hand and refused is kept: %v", kept)
	}
}

// Files that are not the ones named, that cannot be read or that lack a row
// matched stop the making, which names them.
func TestABadFileOfFiguresIsRefused(t *testing.T) {
	t.Parallel()
	changed := figureBench()
	changed[ModernFile] = rings.File{Name: ModernFile, Sum: "0", Body: []byte("x")}
	if _, _, err := cities([]byte(joined), changed); !errors.Is(err, pinned.ErrChanged) || !strings.Contains(err.Error(), ModernFile) {
		t.Errorf("a changed file: %v", err)
	}
	if _, _, err := cities([]byte("{"), figureBench()); err == nil {
		t.Error("a table that is none was read")
	}
	if _, _, err := Cities(figureBench()); err == nil || !strings.Contains(err.Error(), "has no row") {
		t.Errorf("rows that are not there: %v", err)
	}
	for says, plant := range map[string][2]string{
		"Buringh":               {"1000\t22,5", "x\t22,5"},
		"Buringh: line 2":       {"1000\t22,5", "1000\tx"},
		"Chandler: line 2":      {"20000", "x"},
		"Chandler: line 3":      {"AD_900", "AD_x"},
		"Modelski modern: rec":  {"Ashford,Ashland,1.5e6", "Ashford"},
		"Ashford: Buringh has ": {"Ashford\tAshland", "Oxford\tAshland"},
	} {
		if _, _, err := cities([]byte(joined), figureBench(plant[0], plant[1])); err == nil || !strings.Contains(err.Error(), strings.Split(says, ":")[0]) {
			t.Errorf("%q for %q gives %v", plant[1], plant[0], err)
		}
	}
	empty := figureBench()
	empty[AncientFile] = file(AncientFile, "")
	if _, _, err := cities([]byte(joined), empty); err == nil {
		t.Error("an empty file was read")
	}
}

func way(properties, kind, corners string) string {
	return fmt.Sprintf(`{"properties":{%s},"geometry":{"type":%q,"coordinates":%s}}`, properties, kind, corners)
}

const (
	straight = `[[0,0],[1,0.0001],[2,0]]`
	bent     = `[[0,0],[1,1],[2,0]]`
)

func roadBench() (roman, islamic, northern rings.File) {
	lane := func(up float64) string {
		return way(`"Type":"Sea Lane"`, "LineString", fmt.Sprintf(`[[10,%v],[20,%v]]`, up, up))
	}
	return file("roman", strings.Join([]string{way(`"Type":"Main Road"`, "LineString", bent), way(`"Type":"Secondary Road"`, "LineString", straight),
			way(`"Type":"Fancy"`, "LineString", bent), lane(30), lane(30.05), lane(30.5), way(`"Type":"River"`, "LineString", `[[5,5],[5,5.0001]]`)}, "\n")),
		file("islamic", collection(way(``, "MultiLineString", `[`+straight+`,`+bent+`]`))),
		file("northern", collection(way(`"Type":"land","ZoomLevel":1,"Certainty":1`, "LineString", bent), way(`"Type":"land","ZoomLevel":2,"Certainty":3`, "LineString", bent),
			way(`"Type":"land","ZoomLevel":3`, "LineString", bent), way(`"Type":"ferry","ZoomLevel":1,"Certainty":3`, "LineString", bent),
			way(`"Type":"canal","ZoomLevel":1`, "LineString", bent), way(`"Type":"bridge","ZoomLevel":1`, "LineString", bent)))
}

// FR-053 to FR-055, NFR-DATA-002: each line is its source's with the corners a
// straight line has no need of left out; nothing is joined, moved or added. A
// sea lane beside another is drawn once.
func TestTheRoadsAreTheSources(t *testing.T) {
	t.Parallel()
	sets, left, err := Roads(roadBench())
	if err != nil {
		t.Fatal(err)
	}
	if left != 4 { // Fancy, the lane beside another, the unsure ferry and the bridge
		t.Errorf("%d lines are left out", left)
	}
	says := func(set int) (out []string) {
		for _, l := range sets[set].Lines {
			out = append(out, fmt.Sprintf("%d %v %d", l.Way, l.Small, len(l.Corners)))
		}
		return out
	}
	main, second, road, unsure, lane, water := domain.MainRoad, domain.SecondaryRoad, domain.Road, domain.UnsureRoad, domain.SeaLane, domain.Water
	for set, want := range map[int][]string{
		domain.Roman:    {fmt.Sprintf("%d false 3", main), fmt.Sprintf("%d true 2", second), fmt.Sprintf("%d false 2", lane), fmt.Sprintf("%d true 2", lane)},
		domain.Islamic:  {fmt.Sprintf("%d false 2", road), fmt.Sprintf("%d false 3", road)},
		domain.Northern: {fmt.Sprintf("%d false 3", road), fmt.Sprintf("%d true 3", unsure), fmt.Sprintf("%d false 3", water)},
	} {
		if got := says(set); !slices.Equal(got, want) {
			t.Errorf("set %d has %q, want %q", set, got, want)
		}
	}
	if all, small := ByWay(sets[domain.Roman]); all[lane] != 2 || small[lane] != 1 || all[main] != 1 || small[main] != 0 {
		t.Errorf("the Roman lines are counted %v, of them small %v", all, small)
	}
	const u = geography.UnitsPerDegree
	if l := sets[domain.Roman].Lines[0]; !slices.Equal(l.Corners, []geography.Point{{X: 0, Y: 0}, {X: u, Y: u}, {X: 2 * u, Y: 0}}) {
		t.Errorf("the main road runs through %v", l.Corners)
	}
}

// Sources that are not the ones named, else cannot be read, stop the making.
func TestABadFileOfRoadsIsRefused(t *testing.T) {
	t.Parallel()
	a, b, c := roadBench()
	for i, good := range []rings.File{a, b, c} {
		shapeless := way(`"Type":"land"`, "LineString", `"x"`)
		if i > 0 {
			shapeless = collection(shapeless)
		}
		for j, bad := range []rings.File{{Name: good.Name, Sum: good.Sum, Body: []byte("x")}, file(good.Name, "x"), file(good.Name, shapeless)} {
			files := []rings.File{a, b, c}
			files[i] = bad
			if _, _, err := Roads(files[0], files[1], files[2]); err == nil || !strings.Contains(err.Error(), good.Name) || (j == 0) != errors.Is(err, pinned.ErrChanged) {
				t.Errorf("%s, fault %d: %v", good.Name, j, err)
			}
		}
	}
}

// Lanes that only cross are each whole; one that leaves another is drawn from
// where it leaves it.
func TestSeaLanesAreThinned(t *testing.T) {
	t.Parallel()
	const far = 1000
	line := func(at ...int16) (out []geography.Point) {
		for i := 0; i < len(at); i += 2 {
			out = append(out, geography.Point{X: at[i], Y: at[i+1]})
		}
		return out
	}
	kept, gone := thinned([][]geography.Point{line(0, 0, far, 0), line(500, -300, 500, 300)})
	if gone != 0 || len(kept) != 2 || len(kept[1].Corners) != 2 || kept[1].Corners[0].Y != -300 || kept[1].Corners[1].Y != 300 {
		t.Errorf("two that cross: %+v, %d gone", kept, gone)
	}
	kept, gone = thinned([][]geography.Point{line(0, 0, far, 0), line(0, 0, 400, 0, 600, 300)})
	if gone != 0 || len(kept) != 2 {
		t.Fatalf("one that leaves another: %+v, %d gone", kept, gone)
	}
	if from := kept[1].Corners[0]; from.X < 390 || from.X > 412 {
		t.Errorf("it is drawn from %v", from)
	}
	if n := slices.Collect(maps.Keys(newTrodden(1).cells)); len(n) != 0 {
		t.Errorf("a new sea has lanes at %v", n)
	}
}
