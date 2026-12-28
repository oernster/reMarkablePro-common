// Package sourcekit is what the tests of the commands that hold an app's data to its sources share:
// a stand-in for the sites they ask and the checks that a good list passes and a bad one does not.
// Only test files may import it.
package sourcekit

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/sources"
)

const (
	// Revision is the only one an article is held at.
	Revision = 7
	readable = 0o644
	folders  = 0o755
)

// Site holds one article at Revision with what is at each address.
type Site struct {
	Article sources.Page
	At      map[string]string
}

// Page answers sources.Pages.
func (s Site) Page(_ context.Context, revision int64) (sources.Page, error) {
	if revision != Revision {
		return sources.Page{}, errors.New("no such revision")
	}
	return s.Article, nil
}

// Bytes answers sources.Bytes.
func (s Site) Bytes(_ context.Context, link string) ([]byte, error) {
	if body, ok := s.At[link]; ok {
		return []byte(body), nil
	}
	return nil, errors.New("nothing is at " + link)
}

// Photograph is a small one.
func Photograph(t *testing.T) string {
	t.Helper()
	var shot bytes.Buffer
	if err := jpeg.Encode(&shot, image.NewRGBA(image.Rect(0, 0, 30, 20)), nil); err != nil {
		t.Fatal(err)
	}
	return shot.String()
}

// Files is a folder of files with what each holds.
func Files(t *testing.T, of map[string]string) string {
	t.Helper()
	in := t.TempDir()
	for name, body := range of {
		if err := os.WriteFile(filepath.Join(in, name), []byte(body), readable); err != nil {
			t.Fatal(err)
		}
	}
	return in
}

// Holding is one that asks s and writes to a folder of the test's own.
func Holding(t *testing.T, s Site) sources.Holding {
	t.Helper()
	out := t.TempDir()
	return sources.Holding{Wiki: s, From: s, Folder: out, Credits: filepath.Join(out, "SOURCES.md")}
}

func done(parts []sources.Part, only string) error {
	return sources.Run(context.Background(), parts, only, func(string) {})
}

// Good is a list that passes every part. In the folder In only the photographs of Key are left,
// whatever was there; the credits have the words Credit.
type Good struct{ In, Key, Credit string }

// Passes does every part over h.
func (g Good) Passes(t *testing.T, h sources.Holding, parts []sources.Part) {
	t.Helper()
	stale := filepath.Join(h.Folder, g.In, "gone.jpg")
	if err := errors.Join(os.MkdirAll(filepath.Dir(stale), folders), os.WriteFile(stale, nil, readable)); err != nil {
		t.Fatal(err)
	}
	if err := done(parts, ""); err != nil {
		t.Error(err)
	}
	var names []string
	there, err := os.ReadDir(filepath.Dir(stale))
	for _, one := range there {
		names = append(names, one.Name())
	}
	if err != nil || !slices.Equal(names, []string{g.Key + "-small.jpg", g.Key + ".jpg"}) {
		t.Errorf("the photographs are %v, %v", names, err)
	}
	if text, err := os.ReadFile(h.Credits); err != nil || !strings.Contains(string(text), g.Credit) {
		t.Errorf("the credits are not written: %v", err)
	}
}

// Fault is a list with something its source does not have: the pairs of words planted, the part
// that stops at it and what that names.
type Fault struct {
	Part, Of string
	Plant    []string
}

// Found plants each fault in a list of its own, whose parts bench answers. A part there is not is
// answered with those there are.
func Found(t *testing.T, bench func(plant ...string) []sources.Part, faults map[string]Fault) {
	t.Helper()
	for name, f := range faults {
		if err := done(bench(f.Plant...), f.Part); err == nil || !strings.Contains(err.Error(), f.Of) || !strings.HasPrefix(err.Error(), f.Part) {
			t.Errorf("%s is answered with %v", name, err)
		}
	}
	if err := done(bench(), "none"); err == nil || !strings.Contains(err.Error(), "photographs") {
		t.Errorf("a part that is none is answered with %v", err)
	}
}
