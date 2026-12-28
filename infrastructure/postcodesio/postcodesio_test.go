package postcodesio

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"remarkablepro-common/application/lookup"
)

// sample stands in for a postcode; the answers in testdata were recorded
// from postcodes.io on 2026-12-21 for public places (Westminster, Cardiff).
const sample = "SAMPLE 1"

func recorded(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func server(t *testing.T) *httptest.Server {
	t.Helper()
	westminster, cardiff := recorded(t, "westminster.json"), recorded(t, "cardiff.json")
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/postcodes/"+sample:
			_, _ = w.Write(westminster)
		case r.URL.Path == "/postcodes" && r.URL.Query().Get("lat") == "51.48":
			_, _ = w.Write(cardiff)
		case r.URL.Path == "/postcodes":
			_, _ = w.Write([]byte(`{"status":200,"result":null}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestPostcodeReadsTheCouncilAndRegion(t *testing.T) {
	t.Parallel()
	srv := server(t)
	c, err := New(srv.Client(), srv.URL+"/").Postcode(context.Background(), sample)
	want := lookup.Candidate{Latitude: 51.50101, Longitude: -0.141563, Name: "Westminster", Area: "London", Country: "gb", UKCountry: "England", UKRegion: "London", UKCouncil: "Westminster"}
	if err != nil || c != want {
		t.Errorf("%+v, %v", c, err)
	}
	if _, err := New(srv.Client(), srv.URL+"/").Postcode(context.Background(), "UNKNOWN"); !errors.Is(err, lookup.ErrNotFound) {
		t.Errorf("unknown postcode: %v", err)
	}
}

// TestNearestReadsTheCountryWhereThereIsNoRegion finds Cardiff's nearest
// postcode, whose area is its country; nothing near is not found.
func TestNearestReadsTheCountryWhereThereIsNoRegion(t *testing.T) {
	t.Parallel()
	srv := server(t)
	p := New(srv.Client(), srv.URL+"/")
	c, err := p.Nearest(context.Background(), 51.48, -3.18)
	if err != nil || c.UKCountry != "Wales" || c.Area != "Wales" || c.Name != "Cardiff" {
		t.Errorf("%+v, %v", c, err)
	}
	if _, err := p.Nearest(context.Background(), 48.85, 2.35); !errors.Is(err, lookup.ErrNotFound) {
		t.Errorf("nothing near: %v", err)
	}
}

func TestAServiceFailureIsAnError(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	defer srv.Close()
	p := New(srv.Client(), srv.URL+"/")
	if _, err := p.Postcode(context.Background(), sample); err == nil || errors.Is(err, lookup.ErrNotFound) {
		t.Errorf("postcode: %v", err)
	}
	if _, err := p.Nearest(context.Background(), 1, 1); err == nil {
		t.Error("nearest: no error")
	}
}
