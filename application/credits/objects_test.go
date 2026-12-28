package credits

import (
	"testing"

	"remarkablepro-common/domain/cited"
)

// The page of an object names whoever gives its words, its record and its photograph.
func TestTheCreditOfAnObject(t *testing.T) {
	const at = "https://commons.wikimedia.org/wiki/File:A.jpg"
	from := func(name, licence string) *cited.Words {
		return &cited.Words{From: cited.Source{Name: name, Licence: licence}}
	}
	for want, o := range map[string]Object{
		"Words, record and photograph: A museum, CC0.": {Words: from("A museum", "CC0"), Museum: "A museum", Record: "CC0", Picture: &cited.Picture{Maker: "A museum", Licence: "CC0"}},
		"Record: museum not known, CC0.":               {Record: "CC0"},
		"Words and photograph: Ann, Wikimedia Commons, CC BY 4.0. Record: Wikimedia Commons, CC BY 4.0.": {
			Words: from("Wikimedia Commons: Ann", "CC BY 4.0"), Page: at, Museum: "A museum", Record: "CC BY 4.0", Picture: &cited.Picture{Maker: "Ann", Licence: "CC BY 4.0"},
		},
	} {
		if got := o.Credit(); got != want {
			t.Errorf("it says %q, not %q", got, want)
		}
	}
}
