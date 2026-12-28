// Command packlayers makes the cities and the roads built into the atlas from
// the published sources, which it downloads or reads from a folder holding them
// already. Each must have the SHA-256 written here (REQUIREMENTS.md C-7):
//
//	go run ./cmd/packlayers
//	go run ./cmd/packlayers -from C:\somewhere
//
// It writes the two files in internal/infrastructure/packed/data and says what
// is in them.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/rings"

	"inkepoch/internal/infrastructure/packed"
	"inkepoch/internal/infrastructure/sources"
)

const (
	target = "internal/infrastructure/packed/data"
	// patience is how long the sources, 133 MB, may take.
	patience = 20 * time.Minute

	figshare = "https://ndownloader.figshare.com/files/"
)

// The files of figures: Reba, Reitsma and Seto 2016, version 2, of Chandler's
// and Modelski's tables; Buringh 2021.
var figures = map[string]pinned.Source{
	sources.ChandlerFile: {Name: "chandlerV2.csv", Address: figshare + "5407640", Sum: "5b8df64e46988b216988eef18b46ebc2cba57ecc1adc8a5c2e1e6d5b78068031"},
	sources.AncientFile:  {Name: "modelskiAncientV2.csv", Address: figshare + "5356132", Sum: "71beafaacbdeb8d8fc156951521e9a14e20d6704b0d77be5528511c52fad3e1d"},
	sources.ModernFile:   {Name: "modelskiModernV2.csv", Address: figshare + "5407637", Sum: "927ee6a9122be6aded1a2f71ff5bb6f36312aae6a778574af47f4e8c65265726"},
	sources.BuringhFile: {Name: "buringh.tab", Address: "https://ssh.datastations.nl/api/access/datafile/20415",
		Sum: "d799dbeaafe7e00f897696cf828e55146394ae1bdd7618aee3d37d0364291a31"},
}

// The files of roads: Itiner-e, al-Thurayyā and Viabundus 2.1.
var (
	roman = pinned.Source{Name: "itinere.ndjson", Address: "https://itiner-e.org/route-segments/download",
		Sum: "01da9b3094bc00f57ffcfa9ae1ddecb94c23b3dd9e38119d48c611ae07ad290a"}
	islamic = pinned.Source{Name: "thurayya-routes.json", Address: "https://raw.githubusercontent.com/althurayya/althurayya.github.io/master/master/routes.json",
		Sum: "40dd41ec54cb84b643a4206b8275660ac06752d5114b2c1bcec047845eb462b3"}
	northern = pinned.Source{Name: "viabundus-edges.geojson", Address: "https://zenodo.org/api/records/25012263/files/Viabundus-2.1-edges.geojson/content",
		Sum: "709e3ec600c3b5630c382ba7d70adc0d2a418c3b768c675595be96dac8702656"}
)

func main() {
	from := flag.String("from", "", "the folder holding the sources; they are downloaded when none is named")
	flag.Parse()
	if err := run(*from); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(from string) error {
	ctx, stop := context.WithTimeout(context.Background(), patience)
	defer stop()
	had := func(s pinned.Source) (rings.File, error) {
		if from == "" {
			fmt.Println("downloading", s.Address)
		}
		body, err := s.Read(ctx, from)
		return rings.File{Name: s.Name, Sum: s.Sum, Body: body}, err
	}
	files := map[string]rings.File{}
	for name, s := range figures {
		f, err := had(s)
		if err != nil {
			return err
		}
		files[name] = f
	}
	cities, left, err := sources.Cities(files)
	if err != nil {
		return err
	}
	told := 0
	for _, c := range cities {
		told += len(c.Figures)
	}
	raw, err := packed.EncodeCities(cities)
	if err != nil {
		return err
	}
	fmt.Printf("%d cities with %d figures, %d more left out by the rules, %d bytes\n", len(cities), told, left, len(raw))
	if err := os.WriteFile(filepath.Join(target, packed.CitiesFile), raw, 0o644); err != nil {
		return err
	}

	var ways []rings.File
	for _, s := range []pinned.Source{roman, islamic, northern} {
		f, err := had(s)
		if err != nil {
			return err
		}
		ways = append(ways, f)
	}
	roads, left, err := sources.Roads(ways[0], ways[1], ways[2])
	if err != nil {
		return err
	}
	if raw, err = packed.EncodeRoads(roads); err != nil {
		return err
	}
	for i, s := range roads {
		all, small := sources.ByWay(s)
		fmt.Printf("set %d, %s to %s: %d lines, by way %v, of them small %v\n", i, s.From, s.To, len(s.Lines), all, small)
	}
	fmt.Printf("%d lines left out, %d bytes\n", left, len(raw))
	return os.WriteFile(filepath.Join(target, packed.RoadsFile), raw, 0o644)
}
