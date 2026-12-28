package packed

import (
	"errors"
	"image"
	"reflect"
	"testing"
	"testing/fstest"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/packing"

	"inkepoch/internal/domain"
	"inkepoch/testkit"
)

// What is written is read back the same.
func TestTheLayersComeBack(t *testing.T) {
	t.Parallel()
	l := testkit.Layers()
	raw, err := EncodeCities(l.Cities)
	if err != nil {
		t.Fatal(err)
	}
	cities, err := DecodeCities(raw)
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range cities {
		if len(c.Also) == 0 {
			c.Also = nil
		}
		if !reflect.DeepEqual(c, l.Cities[i]) {
			t.Errorf("%+v came back as %+v", l.Cities[i], c)
		}
	}
	if raw, err = EncodeRoads(l.Roads); err != nil {
		t.Fatal(err)
	}
	if roads, err := DecodeRoads(raw); err != nil || !reflect.DeepEqual(roads, l.Roads) {
		t.Errorf("the roads came back as %+v, %v", roads, err)
	}
}

// A file cut short, another's and one that holds what cannot be are refused.
func TestADamagedFileIsRefused(t *testing.T) {
	t.Parallel()
	l := testkit.Layers()
	cities, err := EncodeCities(l.Cities)
	if err != nil {
		t.Fatal(err)
	}
	roads, err := EncodeRoads(l.Roads)
	if err != nil {
		t.Fatal(err)
	}
	short := l.Roads
	short[0].Lines = []domain.Line{{Corners: []geography.Point{{X: 1, Y: 1}}}}
	stub, err := EncodeRoads(short)
	if err != nil {
		t.Fatal(err)
	}
	none, err := EncodeCities([]domain.City{{Name: "Ash", Figures: []domain.Figure{{Year: 1, People: 1, By: domain.Tellers}}}})
	if err != nil {
		t.Fatal(err)
	}
	for name, file := range map[string][]byte{"nothing": nil, "half": cities[:len(cities)/2], "the roads": roads, "no such teller": none} {
		if _, err := DecodeCities(file); !errors.Is(err, packing.ErrFormat) {
			t.Errorf("cities from %s: %v", name, err)
		}
	}
	for name, file := range map[string][]byte{"nothing": nil, "half": roads[:len(roads)/2], "the cities": cities, "a line of one corner": stub} {
		if _, err := DecodeRoads(file); !errors.Is(err, packing.ErrFormat) {
			t.Errorf("roads from %s: %v", name, err)
		}
	}
	if _, err := ReadPages(fstest.MapFS{VoyagesFile: {Data: []byte("[]")}, OldMapsFile: {Data: []byte("{")}}); !errors.Is(err, ErrData) {
		t.Errorf("a broken list: %v", err)
	}
}

// FR-063: every old map built in has both its pictures, the small one no larger
// than the other; there is no picture but theirs.
func TestEveryOldMapHasItsPictures(t *testing.T) {
	t.Parallel()
	l, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	for _, m := range l.OldMaps {
		var sizes [2]image.Point
		for i, small := range []bool{true, false} {
			img, err := Picture(m.Key, small)
			if err != nil {
				t.Errorf("%s: %v", m.Key, err)
				continue
			}
			sizes[i] = img.Bounds().Size()
		}
		if sizes[0].X > sizes[1].X || sizes[0].Y > sizes[1].Y {
			t.Errorf("%s is %v small and %v large", m.Key, sizes[0], sizes[1])
		}
	}
	there, err := data.ReadDir(photographed)
	if err != nil || len(there) != len(l.OldMaps)*2 {
		t.Errorf("%d pictures for %d maps, %v", len(there), len(l.OldMaps), err)
	}
	if _, err := Picture("none", false); err == nil {
		t.Error("a map there is not has a picture")
	}
}
