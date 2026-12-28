// Package geocoding asks Open-Meteo (no key; CC BY 4.0) for places by name and for the time zone
// at coordinates.
package geocoding

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"remarkablepro-common/application/lookup"
	"remarkablepro-common/infrastructure/webjson"
)

// Open-Meteo's addresses: its forecast and its place search.
const (
	ForecastURL = "https://api.open-meteo.com/v1/forecast"
	SearchURL   = "https://geocoding-api.open-meteo.com/v1/search"
)

// Service names Open-Meteo in an error.
const Service = "Open-Meteo"

// coordDigits is how many decimals of a coordinate are sent, about ten metres.
const coordDigits = 4

// searchCount is how many matches a place search asks for: enough to list
// the places sharing a common name.
const searchCount = 10

// Places implements the place lookup's Names and Zones.
type Places struct {
	client      *http.Client
	forecastURL string
	searchURL   string
}

// New builds the place search against searchURL, reading time zones from the
// forecast at forecastURL.
func New(client *http.Client, forecastURL, searchURL string) Places {
	return Places{client: client, forecastURL: forecastURL, searchURL: searchURL}
}

type searchBody struct {
	Results []struct {
		Name        string  `json:"name"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
		Admin1      string  `json:"admin1"`
		Admin2      string  `json:"admin2"`
		CountryCode string  `json:"country_code"`
	} `json:"results"`
}

// Search finds places called name, in country unless that is empty; none is
// an empty list.
func (p Places) Search(ctx context.Context, name, country string) ([]lookup.Candidate, error) {
	q := url.Values{}
	q.Set("name", name)
	q.Set("count", strconv.Itoa(searchCount))
	if country != "" {
		q.Set("countryCode", strings.ToUpper(country))
	}
	var b searchBody
	if err := p.get(ctx, p.searchURL, q, &b); err != nil {
		return nil, err
	}
	out := make([]lookup.Candidate, 0, len(b.Results))
	for _, r := range b.Results {
		out = append(out, lookup.Candidate{Latitude: r.Latitude, Longitude: r.Longitude, Name: r.Name, Area: r.Admin1, County: r.Admin2, Country: strings.ToLower(r.CountryCode)})
	}
	return out, nil
}

// Zone reads the time zone at coordinates from the forecast's automatic
// zone; the forecast needs one field to answer, so it asks for the cheapest.
func (p Places) Zone(ctx context.Context, latitude, longitude float64) (string, error) {
	q := At(latitude, longitude)
	q.Set("timezone", "auto")
	q.Set("current", zoneField)
	var b struct {
		Timezone string `json:"timezone"`
	}
	if err := p.get(ctx, p.forecastURL, q, &b); err != nil {
		return "", err
	}
	if b.Timezone == "" {
		return "", fmt.Errorf("%s: no time zone: %w", Service, webjson.ErrMalformed)
	}
	return b.Timezone, nil
}

// zoneField is the one current field a zone lookup asks for.
const zoneField = "temperature_2m"

func (p Places) get(ctx context.Context, base string, q url.Values, into any) error {
	return webjson.Get(ctx, p.client, Service, base+"?"+q.Encode(), nil, into)
}

// At is the query that asks Open-Meteo about coordinates.
func At(latitude, longitude float64) url.Values {
	q := url.Values{}
	q.Set("latitude", strconv.FormatFloat(latitude, 'f', coordDigits, 64))
	q.Set("longitude", strconv.FormatFloat(longitude, 'f', coordDigits, 64))
	return q
}
