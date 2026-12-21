package webjson

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const service = "sample service"

func serve(t *testing.T, h http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	return srv
}

// TestGetDecodesTheAnswerAndSendsTheHeader answers JSON to a request that
// carries the header given.
func TestGetDecodesTheAnswerAndSendsTheHeader(t *testing.T) {
	t.Parallel()
	srv := serve(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != "Sample App" {
			t.Errorf("User-Agent %q", got)
		}
		_, _ = w.Write([]byte(`{"name":"Sample Town"}`))
	})
	var into struct{ Name string }
	if err := Get(context.Background(), srv.Client(), service, srv.URL, http.Header{"User-Agent": {"Sample App"}}, &into); err != nil {
		t.Fatal(err)
	}
	if into.Name != "Sample Town" {
		t.Errorf("decoded %q", into.Name)
	}
}

// TestGetTellsEachFailureApart checks a 404, another status and an answer
// that is not JSON, each naming the service.
func TestGetTellsEachFailureApart(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		status int
		body   string
		is     error
		says   string
	}{
		"missing":   {http.StatusNotFound, "", ErrNotFound, "not found"},
		"refused":   {http.StatusInternalServerError, "", nil, "HTTP 500"},
		"malformed": {http.StatusOK, "<html>", ErrMalformed, "malformed"},
	} {
		srv := serve(t, func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(c.status)
			_, _ = w.Write([]byte(c.body))
		})
		var into struct{}
		err := Get(context.Background(), srv.Client(), service, srv.URL, nil, &into)
		if err == nil || !strings.Contains(err.Error(), service) || !strings.Contains(err.Error(), c.says) {
			t.Errorf("%s: %v", name, err)
		}
		if c.is != nil && !errors.Is(err, c.is) {
			t.Errorf("%s: %v is not %v", name, err, c.is)
		}
	}
}

// TestGetNamesTheServiceWhenItCannotBeReached asks an address nothing
// answers and a malformed one.
func TestGetNamesTheServiceWhenItCannotBeReached(t *testing.T) {
	t.Parallel()
	srv := serve(t, func(http.ResponseWriter, *http.Request) {})
	addr := srv.URL
	srv.Close()
	for _, a := range []string{addr, "::not an address"} {
		var into struct{}
		if err := Get(context.Background(), http.DefaultClient, service, a, nil, &into); err == nil || !strings.Contains(err.Error(), service) {
			t.Errorf("%q: %v", a, err)
		}
	}
}
