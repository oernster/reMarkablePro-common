package lookup

import (
	"context"
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/domain/place"
)

// The fakes answer what the services answered on 2026-12-21 for the same
// public sample places.
var (
	westminster = Candidate{Latitude: 51.50101, Longitude: -0.141563, Name: "Westminster", Area: "London", Country: "gb", UKCountry: "England", UKRegion: "London"}
	newYork     = Candidate{Latitude: 40.7484, Longitude: -73.9967, Name: "New York City", Area: "New York"}
	berlin      = Candidate{Latitude: 52.532, Longitude: 13.3922, Name: "Berlin", Area: "Berlin"}
	parisFR     = Candidate{Latitude: 48.85, Longitude: 2.35, Name: "Paris", Area: "Île-de-France Region", Country: "FR"}
	parisUS     = Candidate{Latitude: 33.66, Longitude: -95.56, Name: "Paris", Area: "Texas", Country: "US"}
	edinburgh   = Candidate{Latitude: 55.95, Longitude: -3.19, Name: "City of Edinburgh", Country: "gb", UKCountry: "Scotland", UKCouncil: "City of Edinburgh"}
	unlisted    = Candidate{Latitude: 55.95, Longitude: -3.19, Name: "Example Council", Country: "gb", UKCountry: "Scotland", UKCouncil: "Example Council"}
	errDown     = errors.New("service down")
)

type uk struct {
	postcodes map[string]Candidate
	nearest   Candidate
	err       error
}

func (u uk) Postcode(_ context.Context, pc string) (Candidate, error) {
	if c, ok := u.postcodes[pc]; ok {
		return c, nil
	}
	return Candidate{}, ErrNotFound
}

func (u uk) Nearest(context.Context, float64, float64) (Candidate, error) { return u.nearest, u.err }

type world map[string][]Candidate

func (w world) Postcode(_ context.Context, country, pc string) ([]Candidate, error) {
	if cs, ok := w[country+"/"+pc]; ok {
		return cs, nil
	}
	return nil, ErrNotFound
}

type names map[string][]Candidate

// names answers for a name alone and for one in a country, as "us/Paris".
func (n names) Search(_ context.Context, name, country string) ([]Candidate, error) {
	if country != "" {
		name = country + "/" + name
	}
	return n[name], nil
}

type zones struct{ err error }

// sampleZones are the zones Open-Meteo gave for each sample's latitude.
var sampleZones = map[float64]string{
	51.50101: "Europe/London", 51.5: "Europe/London", 55.95: "Europe/London",
	40.7484: "America/New_York", 52.532: "Europe/Berlin",
	48.85: "Europe/Paris", 33.66: "America/Chicago",
}

func (z zones) Zone(_ context.Context, lat, _ float64) (string, error) {
	return sampleZones[lat], z.err
}

func services() Services {
	return Services{
		UK:    uk{postcodes: map[string]Candidate{"SAMPLE 1": westminster, "SAMPLE 2": edinburgh, "SAMPLE 3": unlisted}, nearest: westminster},
		World: world{"us/10001": {newYork}, "de/10115": {berlin}},
		Names: names{"Paris": {parisFR, parisUS}, "us/Paris": {parisUS}, "Westminster": {{Latitude: 51.5, Longitude: -0.14, Name: "Westminster", Country: "GB"}}},
		Zones: zones{},
	}
}

func find(t *testing.T, svc Services, q Query) (place.Place, []Candidate, error) {
	t.Helper()
	return Find(context.Background(), svc, q)
}

// TestFindGivesTheRequirementsExamples runs InkBoard's
// worked examples.
func TestFindGivesTheRequirementsExamples(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		q    Query
		want place.Place
	}{
		"UK postcode": {Query{Country: "GB", Postcode: "SAMPLE 1"},
			place.Place{Latitude: 51.50101, Longitude: -0.141563, Name: "Westminster", Zone: "Europe/London", Warnings: place.MetOffice, Region: "se"}},
		"US postcode": {Query{Country: "us", Postcode: "10001"},
			place.Place{Latitude: 40.7484, Longitude: -73.9967, Name: "New York City", Zone: "America/New_York", Warnings: place.NWS}},
		"German postcode": {Query{Country: "de", Postcode: "10115"},
			place.Place{Latitude: 52.532, Longitude: 13.3922, Name: "Berlin", Zone: "Europe/Berlin", Warnings: place.None}},
		"coordinates": {Query{Latitude: 48.85, Longitude: 2.35, HasCoordinates: true, Label: "Paris"},
			place.Place{Latitude: 48.85, Longitude: 2.35, Name: "Paris", Zone: "Europe/Paris", Warnings: place.None}},
		"a pick": {Query{Name: "Paris", Pick: 2},
			place.Place{Latitude: 33.66, Longitude: -95.56, Name: "Paris", Zone: "America/Chicago", Warnings: place.NWS}},
		"a name in a country": {Query{Name: "Paris", Country: "US"},
			place.Place{Latitude: 33.66, Longitude: -95.56, Name: "Paris", Zone: "America/Chicago", Warnings: place.NWS}},
		"a UK name, region from the nearest postcode": {Query{Name: "Westminster"},
			place.Place{Latitude: 51.5, Longitude: -0.14, Name: "Westminster", Zone: "Europe/London", Warnings: place.MetOffice, Region: "se"}},
		"a Scottish postcode, its region from its council area": {Query{Country: "gb", Postcode: "SAMPLE 2"},
			place.Place{Latitude: 55.95, Longitude: -3.19, Name: "City of Edinburgh", Zone: "Europe/London", Warnings: place.MetOffice, Region: "dg"}},
		"a region by hand over the council area's": {Query{Country: "gb", Postcode: "SAMPLE 2", Region: "ta", Label: "Edinburgh"},
			place.Place{Latitude: 55.95, Longitude: -3.19, Name: "Edinburgh", Zone: "Europe/London", Warnings: place.MetOffice, Region: "ta"}},
	} {
		got, _, err := find(t, services(), c.q)
		if err != nil || got != c.want {
			t.Errorf("%s: %+v, %v\nwant %+v", name, got, err, c.want)
		}
	}
}

// TestSeveralMatchesAreListedForAPick checks that no pick lists both
// Parises; a pick out of range is refused.
func TestSeveralMatchesAreListedForAPick(t *testing.T) {
	t.Parallel()
	_, listed, err := find(t, services(), Query{Name: "Paris"})
	if !errors.Is(err, ErrSeveral) || len(listed) != 2 || listed[1] != parisUS {
		t.Errorf("%v, %v", listed, err)
	}
	if _, _, err := find(t, services(), Query{Name: "Paris", Pick: 3}); !errors.Is(err, ErrPick) {
		t.Errorf("pick 3 of 2: %v", err)
	}
}

// TestFailuresAreNamed checks each refusal and the query's own mistakes.
func TestFailuresAreNamed(t *testing.T) {
	t.Parallel()
	down := services()
	down.Zones = zones{err: errDown}
	noNearest := services()
	noNearest.UK = uk{err: errDown}
	long := strings.Repeat("x", place.MaxName+1)
	for name, c := range map[string]struct {
		svc  Services
		q    Query
		want error
	}{
		"nothing given":                 {services(), Query{}, ErrQuery},
		"two ways given":                {services(), Query{Name: "Paris", Postcode: "10001", Country: "us"}, ErrQuery},
		"postcode alone":                {services(), Query{Postcode: "10001"}, ErrNoCountry},
		"unknown UK postcode":           {services(), Query{Country: "gb", Postcode: "UNKNOWN"}, ErrNotFound},
		"unknown country":               {services(), Query{Country: "zz", Postcode: "12345"}, ErrNotFound},
		"unknown name":                  {services(), Query{Name: "Nowhere"}, ErrNotFound},
		"coordinates unnamed":           {services(), Query{HasCoordinates: true}, ErrName},
		"name too long":                 {services(), Query{Country: "us", Postcode: "10001", Label: long}, ErrName},
		"zone unreadable":               {down, Query{Country: "us", Postcode: "10001"}, errDown},
		"a council area no table holds": {services(), Query{Country: "gb", Postcode: "SAMPLE 3"}, ErrRegion},
		"region of the wrong form":      {services(), Query{Country: "gb", Postcode: "SAMPLE 1", Region: "SE"}, ErrRegion},
		"nearest postcode down":         {noNearest, Query{Name: "Westminster"}, errDown},
	} {
		if _, _, err := find(t, c.svc, c.q); !errors.Is(err, c.want) {
			t.Errorf("%s: %v, want %v", name, err, c.want)
		}
	}
}

// TestAScottishPlaceListsItsRegions checks the refusal names every Scottish
// region a -region could take, each a valid region code.
func TestAScottishPlaceListsItsRegions(t *testing.T) {
	t.Parallel()
	_, _, err := find(t, services(), Query{Country: "gb", Postcode: "SAMPLE 3"})
	for _, r := range place.ScottishRegions {
		if !place.IsRegionCode(r[0]) || err == nil || !strings.Contains(err.Error(), r[0]+"  "+r[1]) {
			t.Errorf("%v does not offer %v", err, r)
		}
	}
}

func TestDescribeSaysWhereWarningsComeFrom(t *testing.T) {
	t.Parallel()
	uk := place.Place{Latitude: 51.5, Longitude: -0.14, Name: "Westminster", Zone: "Europe/London", Warnings: place.MetOffice, Region: "se"}
	us := place.Place{Latitude: 40.7484, Longitude: -73.9967, Name: "New York City", Zone: "America/New_York", Warnings: place.NWS}
	for p, want := range map[place.Place]string{
		uk: "  Westminster at 51.5000, -0.1400\n  time zone Europe/London\n  warnings metoffice, region se",
		us: "  New York City at 40.7484, -73.9967\n  time zone America/New_York\n  warnings nws",
	} {
		if got := Describe(p); got != want {
			t.Errorf("%q\nwant %q", got, want)
		}
	}
}
