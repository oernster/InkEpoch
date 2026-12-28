package sources

import (
	"bytes"
	"cmp"
	_ "embed" // which rows are which city
	"encoding/csv"
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/rings"

	"inkepoch/internal/domain"
)

// The files of figures, by the names cities.json gives them.
const (
	BuringhFile  = "Buringh"
	ChandlerFile = "Chandler"
	AncientFile  = "Modelski ancient"
	ModernFile   = "Modelski modern"
)

// tellers say whose figures a file holds.
var tellers = map[string]domain.Teller{BuringhFile: domain.Buringh, ChandlerFile: domain.Chandler, AncientFile: domain.Modelski, ModernFile: domain.Modelski}

// matched says which rows of the files are which city: joined by the article of
// Wikipedia found under one of a row's names within 25 km of its place. A row
// with none is left out, as are two rows of one file for one article.
//
//go:embed cities.json
var matched []byte

// town is a city of matched.
type town struct {
	Name, Article string
	Lat, Lon      float64
	Also          []string
	Rows          []struct {
		File, City, Country string
		Line                int
	}
}

// figures are the people of a place by year.
type figures map[domain.Year]int

// The rules a figure is kept by. One that is jump times more, else less, than both its
// neighbours of one file, the three within span years, is a slip of typing.
const (
	least      = 1000
	jump, span = 5, 250
	thousands  = 1000
)

// refused are figures read by hand: Gelibolu is given Constantinople's own; the
// last of Oldenburg falls and the first of Kilmallock rises past belief.
var refused = map[string][]domain.Year{"Gelibolu": {1000, 1200}, "Oldenburg": {2000}, "Kilmallock": {1850}}

// Cities are the cities of the files of figures, each file by its name. left
// is how many figures the rules leave out.
func Cities(files map[string]rings.File) (out []domain.City, left int, err error) {
	return cities(matched, files)
}

func cities(table []byte, files map[string]rings.File) (out []domain.City, left int, err error) {
	var towns []town
	if err := json.Unmarshal(table, &towns); err != nil {
		return nil, 0, fmt.Errorf("the table of cities: %w", err)
	}
	told := map[string]map[string]figures{}
	for name, read := range map[string]func([]byte) (map[string]figures, error){BuringhFile: estimates, ChandlerFile: counts, AncientFile: counts, ModernFile: counts} {
		f := files[name]
		if err := pinned.Check(f.Name, f.Sum, f.Body); err != nil {
			return nil, 0, err
		}
		if told[name], err = read(f.Body); err != nil {
			return nil, 0, fmt.Errorf("%s: %w", f.Name, err)
		}
	}
	for _, t := range towns {
		c := domain.City{Name: t.Name, Article: t.Article, Place: geography.Place{Lon: t.Lon, Lat: t.Lat}, Also: t.Also}
		for _, r := range t.Rows {
			key := r.City + "|" + r.Country
			if r.Line > 0 {
				key = lineKey(r.Line, r.City)
			}
			has, ok := told[r.File][key]
			if !ok {
				return nil, 0, fmt.Errorf("%s: %s has no row %q", t.Name, r.File, key)
			}
			kept := sound(r.City, has)
			left += len(has) - len(kept)
			for y, people := range kept {
				c.Figures = append(c.Figures, domain.Figure{Year: y, People: people, By: tellers[r.File]})
			}
		}
		slices.SortFunc(c.Figures, func(f, g domain.Figure) int {
			return cmp.Or(cmp.Compare(f.Year, g.Year), cmp.Compare(f.By, g.By))
		})
		out = append(out, c)
	}
	return out, left, nil
}

func lineKey(line int, city string) string { return strconv.Itoa(line) + " " + city }

// sound are the figures of a row that the rules keep.
func sound(city string, of figures) figures {
	out := figures{}
	for y, v := range of {
		if v >= least {
			out[y] = v
		}
	}
	for {
		years := make([]domain.Year, 0, len(out))
		for y := range out {
			years = append(years, y)
		}
		slices.Sort(years)
		var worst domain.Year
		far := 0.0
		for i := 1; i+1 < len(years); i++ {
			a, b, c := years[i-1], years[i], years[i+1]
			if c-a > span {
				continue
			}
			over := float64(out[b]) / float64(max(out[a], out[c]))
			under := float64(min(out[a], out[c])) / float64(out[b])
			if x := max(over, under); x >= jump && x > far {
				worst, far = b, x
			}
		}
		if far == 0 {
			break
		}
		delete(out, worst)
	}
	for _, y := range refused[city] {
		delete(out, y)
	}
	return out
}

// table reads a file of rows under a row of names: each row by those names.
func table(body string, comma rune, each func(line int, row map[string]string) error) error {
	r := csv.NewReader(strings.NewReader(body))
	r.Comma, r.LazyQuotes = comma, true
	rows, err := r.ReadAll()
	if err != nil {
		return err
	}
	if len(rows) == 0 {
		return fmt.Errorf("no rows")
	}
	const first = 2 // the line of the first row under the names
	for i, cells := range rows[1:] {
		row := make(map[string]string, len(cells))
		for j, c := range cells {
			row[rows[0][j]] = c
		}
		if err := each(i+first, row); err != nil {
			return fmt.Errorf("line %d: %w", i+first, err)
		}
	}
	return nil
}

// counts reads a file of Reba and others: a column for each year, a row for
// each city, known by its line and its name.
func counts(body []byte) (map[string]figures, error) {
	out := map[string]figures{}
	return out, table(windows(body), ',', func(line int, row map[string]string) error {
		has := figures{}
		for name, v := range row {
			era, number, dated := strings.Cut(name, "_")
			if v = strings.ReplaceAll(strings.TrimSpace(v), ",", ""); !dated || v == "" || era != "BC" && era != "AD" {
				continue
			}
			y, err := strconv.Atoi(number)
			if err != nil {
				return err
			}
			people, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return err
			}
			if era == "BC" {
				y = -y
			}
			has[domain.Year(y)] = int(people)
		}
		out[lineKey(line, strings.TrimSpace(row["City"]))] = has
		return nil
	})
}

// estimates reads Buringh's file: a row for each city and year, in thousands.
// Those he worked out from others, filled in or stood in for are left out.
func estimates(body []byte) (map[string]figures, error) {
	out := map[string]figures{}
	number := func(s string) (float64, error) { return strconv.ParseFloat(strings.ReplaceAll(s, ",", "."), 64) }
	return out, table(string(body), '\t', func(_ int, row map[string]string) error {
		key := row["city"] + "|" + row["country"]
		if out[key] == nil {
			out[key] = figures{}
		}
		if strings.TrimSpace(row["natureofestimate"]) != "" || row["inhabitantsin000-s"] == "" {
			return nil
		}
		y, err := number(row["year"])
		if err != nil {
			return err
		}
		people, err := number(row["inhabitantsin000-s"])
		if err != nil {
			return err
		}
		if n := int(math.RoundToEven(people * thousands)); n > 0 {
			out[key][domain.Year(y)] = n
		}
		return nil
	})
}

// upper are the letters that Windows gives its bytes from 0x80 to 0x9f; the
// rest of its code page is as Unicode has it.
var upper = []rune("€\ufffd‚ƒ„…†‡ˆ‰Š‹Œ\ufffdŽ\ufffd\ufffd‘’“”•\u2013\u2014˜™š›œ\ufffdžŸ")

// windows is the text of a file in the Windows code page 1252.
func windows(body []byte) string {
	const from, to = 0x80, 0xa0
	var out bytes.Buffer
	for _, b := range body {
		if b >= from && b < to {
			out.WriteRune(upper[b-from])
		} else {
			out.WriteRune(rune(b))
		}
	}
	return out.String()
}
