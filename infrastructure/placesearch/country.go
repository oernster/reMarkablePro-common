package placesearch

import (
	"strings"
	"sync"

	"golang.org/x/text/language"
	"golang.org/x/text/language/display"

	"remarkablepro-common/domain/place"
)

// also are the words people type for a country beside its English name and its two letters.
var also = map[string]string{
	"uk": place.CountryUK, "great britain": place.CountryUK, "britain": place.CountryUK,
	"usa": place.CountryUS, "america": place.CountryUS, "united states of america": place.CountryUS,
	"holland": "nl", "czech republic": "cz", "turkey": "tr",
}

// nations are the parts of the United Kingdom, which the place search takes as areas and a
// postcode's country as the whole.
var nations = map[string]bool{"england": true, "scotland": true, "wales": true, "northern ireland": true}

// named are the countries' two letters by those letters and by their English names, all in lower
// case, made on the first question.
var named = sync.OnceValue(func() map[string]string {
	out := map[string]string{}
	regions := display.English.Regions()
	for a := 'A'; a <= 'Z'; a++ {
		for b := 'A'; b <= 'Z'; b++ {
			r, err := language.ParseRegion(string([]rune{a, b}))
			if err != nil || !r.IsCountry() || r.Canonicalize() != r {
				continue
			}
			// A country that is no more, such as Yugoslavia, has letters and no name.
			if name := strings.ToLower(regions.Name(r)); name != "" {
				code := strings.ToLower(r.String())
				out[code], out[name] = code, code
			}
		}
	}
	return out
})

// codeOf is a country's two letters in lower case from any word for it; empty for none.
func codeOf(word string) string {
	word = strings.ToLower(word)
	if code, ok := also[word]; ok {
		return code
	}
	return named()[word]
}

// nameOf is a country's English name from its two letters; the letters where there is none.
func nameOf(code string) string {
	r, err := language.ParseRegion(code)
	if err != nil {
		return code
	}
	return display.English.Regions().Name(r)
}
