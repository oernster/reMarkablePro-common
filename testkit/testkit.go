// Package testkit holds helpers the apps' tests share. It is imported by
// test files only; the structural guard refuses it anywhere else.
package testkit

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

// Serve starts a server answering every request with status and body, closed
// when the test ends. The returned address holds the last request's URL, so a
// test can check the path and query a client asked for.
func Serve(t *testing.T, status int, body string) (*httptest.Server, *url.URL) {
	t.Helper()
	var asked url.URL
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = *r.URL
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return srv, &asked
}
