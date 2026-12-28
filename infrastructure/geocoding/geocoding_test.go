package geocoding

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"remarkablepro-common/application/lookup"
	"remarkablepro-common/testkit"
)

// paris and newYorkZone are the answers measured on 2026-12-21.
const (
	paris       = `{"results":[{"name":"Paris","latitude":48.85,"longitude":2.35,"admin1":"Île-de-France Region","country_code":"FR","timezone":"Europe/Paris"},{"name":"Paris","latitude":33.66,"longitude":-95.56,"admin1":"Texas","admin2":"Lamar","country_code":"US","timezone":"America/Chicago"}]}`
	newYorkZone = `{"latitude":40.75,"longitude":-74.0,"timezone":"America/New_York","timezone_abbreviation":"GMT-5"}`
)

func placesServer(t *testing.T) Places {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		switch {
		case r.URL.Path == "/search" && q.Get("name") == "Paris" && !q.Has("countryCode"):
			_, _ = w.Write([]byte(paris))
		case r.URL.Path == "/search":
			_, _ = w.Write([]byte(`{"generationtime_ms":0.1}`))
		case q.Get("timezone") == "auto" && q.Get("latitude") == "40.7484":
			_, _ = w.Write([]byte(newYorkZone))
		case q.Get("timezone") == "auto":
			_, _ = w.Write([]byte(`{}`))
		default:
			w.WriteHeader(http.StatusBadRequest)
		}
	}))
	t.Cleanup(srv.Close)
	return New(srv.Client(), srv.URL+"/forecast", srv.URL+"/search")
}

func TestSearchListsEveryMatch(t *testing.T) {
	t.Parallel()
	p := placesServer(t)
	cs, err := p.Search(context.Background(), "Paris", "")
	want := lookup.Candidate{Latitude: 33.66, Longitude: -95.56, Name: "Paris", Area: "Texas", County: "Lamar", Country: "us"}
	if err != nil || len(cs) != 2 || cs[1] != want {
		t.Errorf("%+v, %v", cs, err)
	}
	if cs, err := p.Search(context.Background(), "Nowhere", ""); err != nil || len(cs) != 0 {
		t.Errorf("no match: %+v, %v", cs, err)
	}
}

// TestSearchKeepsToACountry checks that the service is asked for one country's
// places only, by its code in capitals.
func TestSearchKeepsToACountry(t *testing.T) {
	t.Parallel()
	srv, asked := testkit.Serve(t, http.StatusOK, paris)
	if _, err := New(srv.Client(), srv.URL, srv.URL).Search(context.Background(), "Paris", "us"); err != nil {
		t.Fatal(err)
	}
	if got := asked.Query().Get("countryCode"); got != "US" {
		t.Errorf("asked for %q", got)
	}
}

func TestZoneReadsTheAutomaticZone(t *testing.T) {
	t.Parallel()
	p := placesServer(t)
	if z, err := p.Zone(context.Background(), 40.7484, -73.9967); err != nil || z != "America/New_York" {
		t.Errorf("%q, %v", z, err)
	}
	if _, err := p.Zone(context.Background(), 1, 1); err == nil {
		t.Error("an answer without a zone was read")
	}
}

func TestPlacesReportAFailingService(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	defer srv.Close()
	p := New(srv.Client(), srv.URL, srv.URL)
	if _, err := p.Search(context.Background(), "Paris", ""); err == nil {
		t.Error("search: no error")
	}
	if _, err := p.Zone(context.Background(), 1, 1); err == nil {
		t.Error("zone: no error")
	}
}
