// Package placesearch finds a place from one line of typing, for a program with a single box to type
// in; it also makes InkBoard's settings file from the one chosen. It runs on a computer, never the tablet.
package placesearch

import (
	"context"
	"net/http"
	"strings"
	"unicode"

	"remarkablepro-common/application/lookup"
	"remarkablepro-common/domain/place"
	"remarkablepro-common/infrastructure/boardsettings"
	"remarkablepro-common/infrastructure/geocoding"
	"remarkablepro-common/infrastructure/postcodesio"
	"remarkablepro-common/infrastructure/zippopotam"
)

// Services are the lookups on their real addresses. The client sets how long each may take.
func Services(client *http.Client) lookup.Services {
	names := geocoding.New(client, geocoding.ForecastURL, geocoding.SearchURL)
	return lookup.Services{
		UK:    postcodesio.New(client, postcodesio.BaseURL),
		World: zippopotam.New(client, zippopotam.BaseURL),
		Names: names,
		Zones: names,
	}
}

// Match is one place found, with words that tell it from the others.
type Match struct {
	Label string
	Place lookup.Candidate
}

// Search finds what was typed: a town, alone or with its country or state after a comma, else a
// postcode with its country after a comma. A country is its English name or its two letters.
// Nothing found is lookup.ErrNotFound, never an empty list; a postcode that came without a country
// this knows is lookup.ErrNoCountry; an empty line is lookup.ErrQuery.
func Search(ctx context.Context, client *http.Client, typed string) ([]Match, error) {
	asks, err := read(typed)
	if err != nil {
		return nil, err
	}
	svc := Services(client)
	for _, q := range asks {
		found, err := lookup.Candidates(ctx, svc, q)
		if err != nil {
			return nil, err
		}
		if len(found) > 0 {
			return matches(found), nil
		}
	}
	return nil, lookup.ErrNotFound
}

// Settings is a whole new settings file for InkBoard at the match chosen.
func Settings(ctx context.Context, client *http.Client, m Match) ([]byte, error) {
	p, err := lookup.Settle(ctx, Services(client), m.Place, shortened(m.Place.Name), "")
	if err != nil {
		return nil, err
	}
	return boardsettings.New(p)
}

// read is what a line asks, to be tried in turn. Only a postcode holds a digit. The place search
// knows most words after a comma, a state among them, so a name goes to it as typed first: CA is
// California there. What it does not know, such as UK, may be a country this does.
func read(typed string) ([]lookup.Query, error) {
	before, after := strings.TrimSpace(typed), ""
	if i := strings.LastIndex(before, ","); i >= 0 {
		before, after = strings.TrimSpace(before[:i]), strings.TrimSpace(before[i+1:])
	}
	if before == "" {
		return nil, lookup.ErrQuery
	}
	country := codeOf(after)
	if strings.ContainsFunc(before, unicode.IsDigit) {
		if nations[strings.ToLower(after)] {
			country = place.CountryUK
		}
		if country == "" {
			return nil, lookup.ErrNoCountry
		}
		return []lookup.Query{{Postcode: before, Country: country}}, nil
	}
	if after == "" {
		return []lookup.Query{{Name: before}}, nil
	}
	asks := []lookup.Query{{Name: before + ", " + after}}
	if country != "" {
		asks = append(asks, lookup.Query{Name: before, Country: country})
	}
	return asks, nil
}

// matches words each place found by its area and country; two that would read alike say their county
// too, else where they lie.
func matches(found []lookup.Candidate) []Match {
	label := func(c lookup.Candidate, more string) string {
		parts := []string{}
		for _, part := range []string{c.Name, more, c.Area, nameOf(c.Country)} {
			if part != "" && (len(parts) == 0 || parts[len(parts)-1] != part) {
				parts = append(parts, part)
			}
		}
		return strings.Join(parts, ", ")
	}
	out := make([]Match, len(found))
	for i, c := range found {
		out[i] = Match{Label: label(c, ""), Place: c}
	}
	for _, more := range []func(lookup.Candidate) string{
		func(c lookup.Candidate) string { return c.County },
		func(c lookup.Candidate) string { return place.Coordinates(c.Latitude, c.Longitude) },
	} {
		seen := map[string]int{}
		for _, m := range out {
			seen[m.Label]++
		}
		for i, m := range out {
			if seen[m.Label] > 1 {
				out[i].Label = label(m.Place, more(m.Place))
			}
		}
	}
	return out
}

// shortened is a name cut at a word to what the screen can show.
func shortened(name string) string {
	letters := []rune(name)
	if len(letters) <= place.MaxName {
		return name
	}
	cut := string(letters[:place.MaxName])
	if i := strings.LastIndex(cut, " "); i > 0 && letters[place.MaxName] != ' ' {
		cut = cut[:i]
	}
	return strings.TrimRight(cut, " ,")
}
