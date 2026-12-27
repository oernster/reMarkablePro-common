// Package countries holds the map of the world's countries built into an app that shows one and
// makes it from its published source. An app that does not import it carries none of it.
package countries

import (
	_ "embed" // for the map
	"errors"
	"fmt"
	"slices"

	"remarkablepro-common/domain/countries"
	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/packing"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/rings"
)

// File is what the map is kept in, in the folder of this package.
const File = "countries.bin"

//go:embed countries.bin
var built []byte

// Source is what it is made from: Natural Earth 5.1.2 at 1:50 million, in the public domain.
var Source = pinned.Source{
	Name: "countries50.geojson", Address: "https://raw.githubusercontent.com/nvkelso/natural-earth-vector/v5.1.2/geojson/ne_50m_admin_0_countries.geojson",
	Sum: "3e458fc036ad0a66411f2c1e6cac49c5d7bfb81cb1123bc513b22511a2b7fdeb",
}

// outlined starts the file and names its format.
const outlined = "Countries outlines 1\n"

const (
	// uncoded is what Natural Earth writes for a land with no two letters.
	uncoded = "-99"
	// left is the one land that is left out: it would take a third of the map.
	left = "Antarctica"
)

// ErrData is a map that cannot be read or made.
var ErrData = errors.New("not a map of the countries")

// Load is the map built in. A failure is a build defect, since it is part of the binary.
func Load() (*countries.Outlines, error) { return Read(built) }

// land is one of them while the map is made: pieces are the numbers of its rings.
type land struct {
	code   string
	names  []string
	pieces []int
}

// Crimea is drawn as part of Ukraine, as the United Nations has it. The source, which goes by who
// holds a place, has it as a piece of Russia, the only one that lies within this box.
const holder, owner = "RU", "UA"

var crimea = geography.Box{
	West: 32 * geography.UnitsPerDegree, South: 44 * geography.UnitsPerDegree,
	East: 37 * geography.UnitsPerDegree, North: 46.6 * geography.UnitsPerDegree,
}

// reunite gives Crimea to Ukraine on a map that has both lands.
func reunite(lands []land, all geography.Rings) error {
	from := slices.IndexFunc(lands, func(l land) bool { return l.code == holder })
	to := slices.IndexFunc(lands, func(l land) bool { return l.code == owner })
	if from < 0 || to < 0 {
		return nil
	}
	var kept, moved []int
	for _, n := range lands[from].pieces {
		if crimea.Holds(all[n].Box) {
			moved = append(moved, n)
		} else {
			kept = append(kept, n)
		}
	}
	if len(moved) == 0 {
		return fmt.Errorf("%w: Crimea is not where it was", ErrData)
	}
	lands[from].pieces, lands[to].pieces = kept, append(lands[to].pieces, moved...)
	return nil
}

// Read reads a file Make made.
func Read(raw []byte) (*countries.Outlines, error) {
	r, err := packing.Open(raw, outlined)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrData, err)
	}
	all := rings.Unpack(r)
	lands := make([]countries.Land, r.Count(r.Left()))
	for i := range lands {
		l := &lands[i]
		l.Code, l.Names = r.Text(), make([]string, r.Count(r.Left()))
		for j := range l.Names {
			l.Names[j] = r.Text()
		}
		l.Land = all.Land(r.List(len(all)))
	}
	if err := r.Done(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrData, err)
	}
	return countries.NewOutlines(all, lands), nil
}

// Make is the file of the map made from Natural Earth's countries, with what is in it
// in words.
func Make(from rings.File) (raw []byte, told string, err error) {
	type said struct {
		Code  string `json:"ISO_A2_EH"`
		Name  string `json:"NAME"`
		Long  string `json:"NAME_LONG"`
		Known string `json:"NAME_EN"`
	}
	all, err := rings.Features[said](from)
	if err != nil {
		return nil, "", err
	}
	var table rings.Table
	var lands []land
	for _, c := range all {
		of := c.Properties
		if of.Name == left {
			continue
		}
		l := land{code: of.Code}
		if l.pieces, err = table.Add(c.Geometry); err != nil {
			return nil, "", fmt.Errorf("%s: %w", of.Name, err)
		}
		if of.Code == uncoded {
			l.code = ""
		}
		for _, name := range []string{of.Name, of.Long, of.Known} {
			if name != "" && !slices.Contains(l.names, name) {
				l.names = append(l.names, name)
			}
		}
		lands = append(lands, l)
	}
	if err := reunite(lands, table.Rings()); err != nil {
		return nil, "", err
	}
	var w packing.Writer
	rings.Pack(&w, table.Rings())
	w.Count(len(lands))
	for _, l := range lands {
		w.Text(l.code)
		w.Count(len(l.names))
		for _, name := range l.names {
			w.Text(name)
		}
		w.List(l.pieces)
	}
	raw, err = w.Packed(outlined)
	return raw, fmt.Sprintf("%d lands of %d rings in %d bytes", len(lands), len(table.Rings()), len(raw)), err
}
