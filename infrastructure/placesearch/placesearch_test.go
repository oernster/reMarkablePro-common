package placesearch

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/lookup"
	"remarkablepro-common/domain/place"
	"remarkablepro-common/infrastructure/geocoding"
	"remarkablepro-common/infrastructure/postcodesio"
	"remarkablepro-common/infrastructure/zippopotam"
)

// web answers each address it knows; any other is a 404, which for a
// place's name is an answer with no results.
type web map[string]string

func (w web) RoundTrip(r *http.Request) (*http.Response, error) {
	body, known := w[r.URL.String()]
	status := http.StatusOK
	if !known {
		if body = `{}`; !strings.HasPrefix(r.URL.String(), geocoding.SearchURL) {
			status = http.StatusNotFound
		}
	}
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Request: r}, nil
}

func result(name, area, county, country, at string) string {
	return `{"name":"` + name + `","admin1":"` + area + `","admin2":"` + county + `","country_code":"` + country + `","latitude":` + at + `,"longitude":-3}`
}

func called(q string) string { return geocoding.SearchURL + "?count=10&" + q }

func client() *http.Client {
	return &http.Client{Transport: web{
		called("name=Paris"): `{"results":[` + result("Paris", "Île-de-France Region", "Paris", "FR", "48.85") + `,` + result("Paris", "Texas", "Lamar", "US", "33.66") + `]}`,
		geocoding.SearchURL + "?count=10&countryCode=FR&name=Paris":    `{"results":[` + result("Paris", "Île-de-France Region", "Paris", "FR", "48.85") + `]}`,
		called("name=Paris%2C+Texas"):                                  `{"results":[` + result("Paris", "Texas", "Lamar", "US", "33.66") + `]}`,
		called("name=Atlanta%2C+Georgia"):                              `{"results":[` + result("Atlanta", "Georgia", "Fulton", "US", "33.7") + `]}`,
		called("name=San+Jose%2C+CA"):                                  `{"results":[` + result("San Jose", "California", "Santa Clara", "US", "37.3") + `]}`,
		geocoding.SearchURL + "?count=10&countryCode=CA&name=San+Jose": `{"results":[` + result("San Josef", "British Columbia", "", "CA", "50.7") + `]}`,
		geocoding.SearchURL + "?count=10&countryCode=GB&name=Newport": `{"results":[` + strings.Join([]string{
			result("Newport", "Wales", "Newport", "GB", "51.5"), result("Newport", "England", "Shropshire", "GB", "52.7"),
			result("Newport", "England", "Devon", "GB", "51"), result("Newport", "England", "Devon", "GB", "52"),
		}, ",") + `]}`,
		zippopotam.BaseURL + "de/10115":                          `{"places":[{"place name":"Berlin","state":"Berlin","latitude":"52.532","longitude":"13.3922"}]}`,
		postcodesio.BaseURL + "postcodes/SAMPLE%201":             `{"result":{"latitude":51.5,"longitude":-0.14,"country":"England","region":"London","admin_district":"Westminster"}}`,
		geocoding.ForecastURL + "?" + zone("51.5000", "-0.1400"): `{"timezone":"Europe/London"}`,
	}}
}

func zone(latitude, longitude string) string {
	return "current=temperature_2m&latitude=" + latitude + "&longitude=" + longitude + "&timezone=auto"
}

func labels(ms []Match) (out []string) {
	for _, m := range ms {
		out = append(out, m.Label)
	}
	return out
}

// TestSearchReadsALineOfTyping covers each way a place is typed; places alike in name say their
// county, then where they lie.
func TestSearchReadsALineOfTyping(t *testing.T) {
	t.Parallel()
	berlin := []string{"Berlin, Germany"}
	westminster := []string{"Westminster, London, United Kingdom"}
	texas := "Paris, Texas, United States"
	france := "Paris, Île-de-France Region, France"
	for typed, want := range map[string][]string{
		"Paris":             {france, texas},
		" Paris ,  france ": {france},
		"Paris, FR":         {france},
		"Paris, Texas":      {texas},
		"Paris,":            {france, texas},
		"San Jose, CA":      {"San Jose, California, United States"},
		"Atlanta, Georgia":  {"Atlanta, Georgia, United States"},
		"10115, Germany":    berlin,
		"10115, de":         berlin,
		"SAMPLE 1, UK":      westminster,
		"SAMPLE 1, England": westminster,
		"Newport, UK": {"Newport, Wales, United Kingdom", "Newport, Shropshire, England, United Kingdom",
			"Newport, 51.0000, -3.0000, England, United Kingdom", "Newport, 52.0000, -3.0000, England, United Kingdom"},
	} {
		got, err := Search(context.Background(), client(), typed)
		if err != nil || !slices.Equal(labels(got), want) {
			t.Errorf("%q: %q, %v\nwant %q", typed, labels(got), err, want)
		}
	}
}

func TestSearchSaysWhyThereIsNothing(t *testing.T) {
	t.Parallel()
	for typed, want := range map[string]error{
		"": lookup.ErrQuery, " , France": lookup.ErrQuery, "10115": lookup.ErrNoCountry, "10115, Nowhere": lookup.ErrNoCountry,
		"99999, Germany": lookup.ErrNotFound, "UNKNOWN 1, UK": lookup.ErrNotFound, "Nowhere": lookup.ErrNotFound, "Nowhere, France": lookup.ErrNotFound,
	} {
		if got, err := Search(context.Background(), client(), typed); !errors.Is(err, want) || got != nil {
			t.Errorf("%q: %v, %v; want %v", typed, got, err, want)
		}
	}
}

func TestSettingsAreThoseOfTheMatchChosen(t *testing.T) {
	t.Parallel()
	c := client()
	found, err := Search(context.Background(), c, "SAMPLE 1, UK")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := Settings(context.Background(), c, found[0])
	var got struct{ PlaceName, TimeZone, Warnings, WarningRegion string }
	if err := errors.Join(err, json.Unmarshal(raw, &got)); err != nil {
		t.Fatal(err)
	}
	if got.PlaceName != "Westminster" || got.TimeZone != "Europe/London" || got.Warnings != "metoffice" || got.WarningRegion != "se" {
		t.Errorf("%+v", got)
	}
	found[0].Place.Latitude = 1
	if raw, err := Settings(context.Background(), c, found[0]); err == nil || raw != nil {
		t.Errorf("no time zone: %s, %v", raw, err)
	}
}

func TestALongNameIsCutAtAWord(t *testing.T) {
	t.Parallel()
	word := strings.Repeat("x", place.MaxName)
	for name, want := range map[string]string{
		"Paris": "Paris", word: word, word + "x": word, word + " more": word,
		"A town, " + strings.Repeat("x", place.MaxName): "A town",
	} {
		if got := shortened(name); got != want {
			t.Errorf("%q: %q, want %q", name, got, want)
		}
	}
}

func TestACountryIsKnownByItsNameItsLettersAndWhatPeopleSay(t *testing.T) {
	t.Parallel()
	for word, want := range map[string]string{
		"gb": "gb", "United Kingdom": "gb", "UK": "gb", "USA": "us", "Germany": "de", "japan": "jp", "Texas": "", "": "", "zz": "", "Wales": "",
	} {
		if got := codeOf(word); got != want {
			t.Errorf("%q: %q, want %q", word, got, want)
		}
	}
	if got := nameOf("not one"); got != "not one" {
		t.Errorf("no country: %q", got)
	}
	for word, code := range also {
		if named()[code] != code {
			t.Errorf("%s: %q is no country", word, code)
		}
	}
}
