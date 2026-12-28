// Package zippopotam finds postcodes outside the UK at Zippopotam.us (no
// key): each place a postcode covers, with its coordinates and state.
package zippopotam

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"

	"remarkablepro-common/application/lookup"
	"remarkablepro-common/infrastructure/webjson"
)

// BaseURL is the service's address, ending in a slash.
const BaseURL = "https://api.zippopotam.us/"

const service = "Zippopotam.us"

// Zippopotam implements the place lookup's Postcodes.
type Zippopotam struct {
	client *http.Client
	base   string
}

// New builds the lookup against base, which ends in a slash.
func New(client *http.Client, base string) Zippopotam {
	return Zippopotam{client: client, base: base}
}

// The service gives coordinates as strings.
type body struct {
	Places []struct {
		Name      string `json:"place name"`
		State     string `json:"state"`
		Latitude  string `json:"latitude"`
		Longitude string `json:"longitude"`
	} `json:"places"`
}

// Postcode finds the places a country's postcode covers; one the service
// does not know is lookup.ErrNotFound.
func (z Zippopotam) Postcode(ctx context.Context, country, postcode string) ([]lookup.Candidate, error) {
	var b body
	err := webjson.Get(ctx, z.client, service, z.base+url.PathEscape(country)+"/"+url.PathEscape(postcode), nil, &b)
	if errors.Is(err, webjson.ErrNotFound) {
		return nil, fmt.Errorf("%s: %s %q: %w", service, country, postcode, lookup.ErrNotFound)
	}
	if err != nil {
		return nil, err
	}
	out := make([]lookup.Candidate, 0, len(b.Places))
	for _, p := range b.Places {
		lat, errLat := strconv.ParseFloat(p.Latitude, 64)
		lon, errLon := strconv.ParseFloat(p.Longitude, 64)
		if err := errors.Join(errLat, errLon); err != nil {
			return nil, fmt.Errorf("%s: %w: %v", service, webjson.ErrMalformed, err)
		}
		out = append(out, lookup.Candidate{Latitude: lat, Longitude: lon, Name: p.Name, Area: p.State})
	}
	return out, nil
}
