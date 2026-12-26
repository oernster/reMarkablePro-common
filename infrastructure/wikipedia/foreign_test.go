package wikipedia

import (
	"context"
	"fmt"
	"testing"

	"remarkablepro-common/domain/article"
)

func recorded(categories, description string) string {
	return free + fmt.Sprintf(`,"Categories":{"value":"%s"},"ImageDescription":{"value":"%s"}`, categories, description)
}

// A map or a drawing with words in another language is left out; a photograph
// stays whatever its maker wrote, as do a drawing in English, an old map and a
// map with no words. The records are of the forms Commons gives.
func TestADrawingInAnotherLanguageIsLeftOut(t *testing.T) {
	t.Parallel()
	const maps = "Self-published work|Map images that should use vector graphics"
	for name, c := range map[string]struct {
		categories, description string
		kept                    bool
	}{
		"a map in French":                       {maps, "Carte des principaux pays producteurs de saphirs dans le monde", false},
		"a map in Russian":                      {maps, "Карта мира", false},
		"a map tagged French, told in English":  {"French-language maps|Topaz", "Global map of the principal producers of topaz", false},
		"a map in English and in French":        {"French-language maps|English-language maps", "Carte de la ville", true},
		"a map in English of a place with a de": {maps, "Map of Rio de Janeiro", true},
		"a graph in English by a Dutchman":      {"SVG charts", "The volume of corundum by J. van der Berg and M. de Vries", true},
		"a map that says nothing":               {maps, "", true},
		"a map of 1529":                         {"1529 maps|PD-old-100-expired|Spanish-language maps", "", true},
		"a map with no words":                   {"Location maps of Guatemala", "Физическая карта", true},
		"a photograph of a page in Latin":       {"Latin-language manuscripts", "", true},
		"a photograph told in German":           {"Blue sapphires", "Saphir, in der Form eines Tropfens und mit Diamanten", true},
	} {
		w := &wiki{page: fmt.Sprintf(pageForm, "Sample", pageText), files: `{"query":{"pages":[` +
			file("Main one.jpg", thumbs+"m.jpg", 4000, 3000, 1280, 960, free) + "," +
			file("In text.png", thumbs+"a.png", 300, 200, 300, 200, recorded(c.categories, c.description)) + `]}}`}
		a, err := w.source(t, &logLines{}).Article(context.Background(), article.Topic{Title: "Sample"})
		if err != nil || !a.Main.Usable() || (len(a.Parts) == 2) != c.kept {
			t.Errorf("%s: %d parts, kept should be %v (%v)", name, len(a.Parts), c.kept, err)
		}
	}
}

// A French map described in English is known by its name; a photograph of the
// same name stays.
func TestAFrenchMapToldInEnglish(t *testing.T) {
	t.Parallel()
	const told = "Map of nations producing the most quartz"
	for categories, foreign := range map[string]bool{"Quartz|Map images that should use vector graphics": true, "Quartz": false} {
		i := fileInfo{ExtMetadata: metadata{"Categories": {categories}, "ImageDescription": {told}}}
		if i.foreign("Quartz gisements.jpg") != foreign {
			t.Errorf("%q: foreign should be %v", categories, foreign)
		}
	}
}

// A picture an app chose for a topic was looked at by a person: it stays.
func TestAChosenPictureStays(t *testing.T) {
	t.Parallel()
	w := &wiki{page: fmt.Sprintf(pageForm, "Sample", "<p>Words</p>"), files: `{"query":{"pages":[` +
		file("Old map.jpg", thumbs+"m.jpg", 4000, 3000, 1280, 960, recorded("French-language maps", "Carte de la mer")) + `]}}`}
	for picture, kept := range map[string]bool{"Old_map.jpg": true, "": false} {
		w.page = fmt.Sprintf(`{"parse":{"title":"Sample","revid":7,"text":"<p>Words</p>","properties":{"page_image_free":"%s"}}}`, "Old_map.jpg")
		a, err := w.source(t, &logLines{}).Article(context.Background(), article.Topic{Title: "Sample", Picture: picture})
		if err != nil || a.Main.Usable() != kept {
			t.Errorf("chosen %q: %+v, %v", picture, a.Main, err)
		}
	}
}
