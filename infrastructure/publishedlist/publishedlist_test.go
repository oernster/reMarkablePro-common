package publishedlist

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"

	"remarkablepro-common/application/published"
	"remarkablepro-common/infrastructure/webjson"
)

func TestTheListIsReadOrRefused(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		body string
		want []published.App
		is   error
	}{
		"good":       {`{"format":1,"apps":[{"id":"sample","name":"Sample","version":"1.1.0"}]}`, []published.App{{ID: "sample", Version: "1.1.0"}}, nil},
		"empty":      {`{"format":1,"apps":[]}`, nil, ErrList},
		"other form": {`{"format":2,"apps":[{"id":"sample","version":"1.1.0"}]}`, nil, ErrList},
		"not a list": {"<html>", nil, webjson.ErrMalformed},
	} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(c.body)) }))
		got, err := Read(t.Context(), srv.Client(), srv.URL)
		srv.Close()
		if !errors.Is(err, c.is) || !slices.Equal(got, c.want) {
			t.Errorf("%s: %v %v", name, got, err)
		}
	}
}
