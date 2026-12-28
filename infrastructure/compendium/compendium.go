// Package compendium reads the almanac built into an app from its files, holds it to itself and says whose
// all of it is.
package compendium

import (
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"io/fs"
	"strings"

	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/infrastructure/photographs"
)

// The files of an almanac, each a list, then the folder of its photographs.
const (
	ThingsFile      = "things.json"
	MomentsFile     = "moments.json"
	PeopleFile      = "people.json"
	RecipesFile     = "recipes.json"
	PatentsFile     = "patents.json"
	WarningsFile    = "warnings.json"
	FoodsFile       = "foods.json"
	PhotographsFile = "photographs.json"
	Photographs     = "photographs"
)

// Lists are the files of which each holds one list.
var Lists = []string{ThingsFile, MomentsFile, PeopleFile, RecipesFile, PatentsFile, WarningsFile, FoodsFile, PhotographsFile}

// ErrData is data that is not that of an app.
var ErrData = errors.New("not the data of this app")

// Read is the almanac of some files. pages are the pages of the app that a Ref may name.
func Read(in fs.FS, pages ...string) (*almanac.Almanac, error) {
	var h almanac.Held
	for name, into := range map[string]any{
		ThingsFile: &h.Things, MomentsFile: &h.Moments, PeopleFile: &h.People, RecipesFile: &h.Recipes,
		PatentsFile: &h.Patents, WarningsFile: &h.Warnings, FoodsFile: &h.Foods, PhotographsFile: &h.Photographs,
	} {
		if err := File(in, name, into); err != nil {
			return nil, err
		}
	}
	a := almanac.New(h)
	if wrong := a.Faults(pages...); len(wrong) > 0 {
		return nil, fmt.Errorf("%w: %s", ErrData, strings.Join(wrong, "; "))
	}
	return a, nil
}

// File reads one file. It takes no field that is not known: one misspelt would be lost without a word.
func File(in fs.FS, name string, into any) error {
	f, err := in.Open(name)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrData, err)
	}
	defer f.Close()
	from := json.NewDecoder(f)
	from.DisallowUnknownFields()
	if err := from.Decode(into); err != nil {
		return fmt.Errorf("%w: %s: %v", ErrData, name, err)
	}
	return nil
}

// Picture is a photograph by its ID, whole for its page or small for a list.
func Picture(in fs.FS, id string, small bool) (image.Image, error) {
	of, err := fs.Sub(in, Photographs)
	if err != nil {
		return nil, err
	}
	return photographs.Read(of, id, small)
}
