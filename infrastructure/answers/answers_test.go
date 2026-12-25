package answers

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// An answer is asked for once; one that failed is asked for again.
func TestAnswersAreKept(t *testing.T) {
	t.Parallel()
	asked, status := 0, http.StatusBadGateway
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		asked++
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(status)
		fmt.Fprint(w, "words\nand more")
	}))
	t.Cleanup(srv.Close)
	client := &http.Client{Transport: Kept{Folder: t.TempDir(), Next: http.DefaultTransport}}
	for i, want := range []int{http.StatusBadGateway, http.StatusOK, http.StatusOK} {
		resp, err := client.Get(srv.URL)
		if err != nil {
			t.Fatal(err)
		}
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != want || string(body) != "words\nand more" || resp.Header.Get("Content-Type") != "text/plain" {
			t.Errorf("answer %d: %d %q", i, resp.StatusCode, body)
		}
		status = http.StatusOK
	}
	if asked != 2 {
		t.Errorf("asked %d times", asked)
	}
}
