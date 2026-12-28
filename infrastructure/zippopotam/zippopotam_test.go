package zippopotam

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"remarkablepro-common/application/lookup"
	"remarkablepro-common/infrastructure/webjson"
)

// newYork is the answer measured for us/10001 on 2026-12-21.
const newYork = `{"country":"United States","post code":"10001","places":[{"place name":"New York City","longitude":"-73.9967","latitude":"40.7484","state":"New York","state abbreviation":"NY"}]}`

func server(t *testing.T) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/us/10001":
			_, _ = w.Write([]byte(newYork))
		case "/us/00000":
			_, _ = w.Write([]byte(`{"places":[{"place name":"Nowhere","latitude":"north","longitude":"1"}]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func TestPostcodeReadsEachPlace(t *testing.T) {
	t.Parallel()
	srv := server(t)
	cs, err := New(srv.Client(), srv.URL+"/").Postcode(context.Background(), "us", "10001")
	want := lookup.Candidate{Latitude: 40.7484, Longitude: -73.9967, Name: "New York City", Area: "New York"}
	if err != nil || len(cs) != 1 || cs[0] != want {
		t.Errorf("%+v, %v", cs, err)
	}
}

// TestUnknownAndUnreadableAreToldApart checks the 404 the service gives for
// an unknown country (measured with zz/12345), coordinates that are not
// numbers and a failing service.
func TestUnknownAndUnreadableAreToldApart(t *testing.T) {
	t.Parallel()
	srv := server(t)
	z := New(srv.Client(), srv.URL+"/")
	if _, err := z.Postcode(context.Background(), "zz", "12345"); !errors.Is(err, lookup.ErrNotFound) {
		t.Errorf("unknown: %v", err)
	}
	if _, err := z.Postcode(context.Background(), "us", "00000"); !errors.Is(err, webjson.ErrMalformed) {
		t.Errorf("unreadable: %v", err)
	}
	down := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusBadGateway) }))
	defer down.Close()
	if _, err := New(down.Client(), down.URL+"/").Postcode(context.Background(), "us", "10001"); err == nil || errors.Is(err, lookup.ErrNotFound) {
		t.Errorf("failing: %v", err)
	}
}
