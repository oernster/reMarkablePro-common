package shelf

import (
	"errors"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/article"
	"remarkablepro-common/testkit"
)

// What is kept in a folder is there when it is opened again, with no request
// made: an article by its title, a picture by its link.
func TestTheShelfKeepsWhatItIsGiven(t *testing.T) {
	t.Parallel()
	const agent = "Sample/1.0"
	var asked atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked.Add(1)
		if got := r.Header.Get("User-Agent"); got != agent {
			t.Errorf("asked as %q", got)
		}
		w.Header().Set("Content-Type", "image/png")
		_ = png.Encode(w, image.NewRGBA(image.Rect(0, 0, 4, 3)))
	}))
	t.Cleanup(srv.Close)
	folder, log := t.TempDir(), &testkit.Log{}
	stock := Open(folder, agent, log)
	link := srv.URL + "/a.png"
	if _, err := stock.Pictures.Picture(t.Context(), link); err != nil {
		t.Fatal(err)
	}
	if err := stock.Library.Save(article.Article{Topic: article.Topic{Title: "Sample"}, Name: "Sample"}); err != nil {
		t.Fatal(err)
	}
	again := Open(folder, agent, log)
	if kept, ok := again.Kept("Sample"); !ok || kept.Name != "Sample" {
		t.Errorf("the article came back as %+v", kept)
	}
	if img, err := again.Pictures.Picture(t.Context(), link); err != nil || img.Bounds().Dx() != 4 {
		t.Errorf("the picture came back as %v, %v", img, err)
	}
	if n := asked.Load(); n != 1 {
		t.Errorf("%d requests for one picture", n)
	}
}

// What an app asks beside its articles goes out under its own name and takes only answers of
// the kind Wikipedia gives, as they do.
func TestAskingIsHeldToTheSameRules(t *testing.T) {
	t.Parallel()
	const agent = "Sample/1.0"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got != agent {
			t.Errorf("asked as %q", got)
		}
		w.Header().Set("Content-Type", "text/html")
	}))
	t.Cleanup(srv.Close)
	_, asking := OpenAsking(t.TempDir(), agent, &testkit.Log{})
	if _, err := asking.Get(srv.URL); !errors.Is(err, reading.ErrRefused) {
		t.Errorf("a page in place of an answer is taken: %v", err)
	}
}
