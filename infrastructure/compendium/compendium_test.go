package compendium_test

import (
	"encoding/json"
	"errors"
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/domain/almanac"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/told"
	. "remarkablepro-common/infrastructure/compendium"
	"remarkablepro-common/infrastructure/pinned"
	"remarkablepro-common/infrastructure/sources"
	"remarkablepro-common/testkit/leafkit/larder"
	"remarkablepro-common/testkit/sourcekit"
)

const (
	aPage    = "https://example.com/pots"
	aPicture = "https://example.com/pot.jpg"
)

// written is a small almanac as its files, each plant a pair of words of which the second takes the place
// of the first.
func written(t *testing.T, shot string, plant ...string) string {
	t.Helper()
	files := map[string]string{}
	for _, name := range Lists {
		files[name] = "[]"
	}
	put := strings.NewReplacer(append(plant, "SHOT", pinned.Sum([]byte(shot)))...)
	files[ThingsFile] = put.Replace(`[{"ID": "pot", "Name": "Pot", "Sort": "ware", "Photographs": ["pot"], "See": ["page/front"],
"Words": [{"Sentences": ["A pot holds coffee."], "From": {"Name": "Wikipedia: Pot", "Address": "https://en.wikipedia.org/w/index.php?oldid=7", "Licence": "CC BY-SA 4.0", "Revision": 7}}]},
{"ID": "jar", "Name": "Jar", "Sort": "ware", "Words": [{"Sentences": ["It was made of clay."], "From": {"Name": "A page", "Address": "` + aPage + `", "Licence": "CC0"}}]}]`)
	files[PhotographsFile] = put.Replace(`[{"ID": "pot", "Shows": "A pot", "Part": [0, 0, 20, 20], "Picture": {"File": "Pot.jpg", "Maker": "Somebody", "Licence": "Public domain", "Copy": "` + aPicture + `", "Sum": "SHOT"}}]`)
	return sourcekit.Files(t, files)
}

func bench(t *testing.T, plant ...string) (sources.Holding, []sources.Part) {
	t.Helper()
	shot := sourcekit.Photograph(t)
	a, err := Read(os.DirFS(written(t, shot, plant...)), "front")
	if err != nil {
		t.Fatal(err)
	}
	h := sourcekit.Holding(t, sourcekit.Site{Article: sources.Page{Title: "Pot", Plain: "Apotholdscoffee."}, At: map[string]string{aPage: "<p>It was made of clay.</p>", aPicture: shot}})
	return h, Quoted{Of: a, Within: Photographs, Heads: sources.Heads{Photographs: "# Sources\n"}}.Parts(h, sources.Reading{}, func(whole image.Image, _ image.Point) image.Image { return whole })
}

// A good almanac passes each part, makes its photographs alone and writes its credits; a fault in it is
// told by its part and its thing.
func TestAnAlmanacIsHeldToItsSources(t *testing.T) {
	t.Parallel()
	h, parts := bench(t)
	sourcekit.Good{In: Photographs, Key: "pot", Credit: "# Sources"}.Passes(t, h, parts)
	sourcekit.Found(t, func(plant ...string) []sources.Part { _, parts := bench(t, plant...); return parts }, map[string]sourcekit.Fault{
		"a sentence of an article": {Part: "articles", Of: "pot", Plant: []string{"holds coffee", "holds tea"}},
		"a sentence of a page":     {Part: "pages", Of: "jar", Plant: []string{"of clay", "of tin"}},
		"a picture's sum":          {Part: "photographs", Of: "pot", Plant: []string{"SHOT", pinned.Sum([]byte("another"))}},
	})
}

// What is wrong with the files stops the app's build.
func TestFilesThatAreWrong(t *testing.T) {
	t.Parallel()
	for name, spoil := range map[string]func(string) error{
		"a file that is gone": func(in string) error { return os.Remove(filepath.Join(in, FoodsFile)) },
		"a field misspelt": func(in string) error {
			return os.WriteFile(filepath.Join(in, FoodsFile), []byte(`[{"Nme": 1}]`), 0o600)
		},
		"a thing with no name": func(in string) error {
			return os.WriteFile(filepath.Join(in, ThingsFile), []byte(`[{"ID": "a", "Sort": "b"}]`), 0o600)
		},
	} {
		in := written(t, "")
		if err := spoil(in); err != nil {
			t.Fatal(err)
		}
		if _, err := Read(os.DirFS(in), "front"); !errors.Is(err, ErrData) {
			t.Errorf("%s is answered with %v", name, err)
		}
	}
	if _, err := Picture(os.DirFS(t.TempDir()), "none", true); err == nil {
		t.Error("there is a picture of nothing")
	}
}

// Every sentence is held to its source and every source is credited, wherever it stands.
func TestEverySentenceIsToldAndCredited(t *testing.T) {
	t.Parallel()
	h := larder.Held()
	h.Things[0].Facts[0] = told.Fact{Name: "Class", Value: "boiled", From: cited.Source{Name: "Of a fact"}}
	h.Moments[0].Facts = []told.Fact{{Name: "Class", From: cited.Source{Name: "Of a moment's fact"}}}
	q := Quoted{Of: almanac.New(h), Words: []sources.Told{{Of: "elsewhere", Words: cited.Words{Sentences: []string{"It is said."}, From: cited.Source{Name: "Outside"}}}}, Also: []cited.Source{{Name: "Of a figure"}}}
	all, err := json.Marshal(q.Told())
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"It is boiled.", "Nobody knows.", "It happened.", "They cooked.", "Cool the burn.", "Beat it.", "2 cups of sugar", "as thick as it was", "It is said."} {
		if !strings.Contains(string(all), want) {
			t.Errorf("%q is held to nothing", want)
		}
	}
	credits := q.Credits()
	for _, want := range []string{"Of a fact", "Of a moment's fact", "Patent US 1", "An old book", "A health authority", "Outside", "Of a figure", "In a bowl"} {
		if !strings.Contains(credits, want) {
			t.Errorf("%q is not credited", want)
		}
	}
}
