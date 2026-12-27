package webcopy

import (
	"bytes"
	"errors"
	"image/color"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/testkit"
)

const (
	format = 1
	things = `{{range .}}<section><h2>{{.Called}}</h2>{{template "drawing" .Name}}{{range .Pages}}{{template "drawing" .}}{{end}}</section>{{end}}`
)

type thing struct {
	Called string
	Name   Drawing
	Pages  []Drawing
}

func inks(h ink.Hue) color.RGBA { return color.RGBA{A: 0xff, R: uint8(h)} }

func stroke(y float64) []ink.Stroke {
	return []ink.Stroke{ink.Drawn(ink.Ballpoint, ink.Red, []ink.Point{{X: 10, Y: y, W: 4}, {X: 40, Y: y + 20, W: 4}})}
}

// copied is a copy of one thing with three pages: one written on, one whose ink is hidden and one
// with none.
func copied(t *testing.T) []byte {
	t.Helper()
	path := filepath.Join(t.TempDir(), "copy.html")
	c := To(path, things, format, inks)
	on := func(hidden bool, strokes []ink.Stroke) ink.Page {
		return ink.Page{Layers: []ink.Layer{{Strokes: strokes, Hidden: hidden}}}
	}
	pages := c.Pages("A page", ink.Book{Pages: []ink.Page{on(false, stroke(500)), on(true, stroke(600)), on(false, nil)}})
	of := []thing{{Called: `</script><b>"one" & two`, Name: c.Drawn("Its name", stroke(30)), Pages: pages}}
	if at, err := c.Write(Page{Title: "Mine", Says: "By hand.", Things: of, State: []string{of[0].Called}}); err != nil || at != path {
		t.Fatalf("written to %q, %v", at, err)
	}
	page, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return page
}

// The data within a copy, read back, is what was put in it; one that is damaged or of another
// format says so.
func TestACopyReadBack(t *testing.T) {
	t.Parallel()
	page := copied(t)
	got, err := Read[[]string](page, format)
	if err != nil || !reflect.DeepEqual(got, []string{`</script><b>"one" & two`}) {
		t.Errorf("read back %q, %v", got, err)
	}
	of := []byte(`"Format":1`)
	for name, page := range map[string][]byte{
		"no data": []byte("<p>"), "no end": page[:bytes.Index(page, before)+len(before)+1],
		"of another format": bytes.Replace(page, of, []byte(`"Format":9`), 1), "damaged": bytes.Replace(page, of, []byte(`"Format":`), 1),
	} {
		if _, err := Read[[]string](page, format); !errors.Is(err, ErrDamaged) {
			t.Errorf("%s: %v", name, err)
		}
	}
	if _, err := Read[int](page, format); err == nil {
		t.Error("a list is read as a number")
	}
}

// A copy needs nothing but itself, so that it opens with no network. What was entered is words on
// it and never a part of the page; a page shows where it has ink that is not hidden.
func TestACopyStandsAlone(t *testing.T) {
	t.Parallel()
	page := copied(t)
	seen, words := testkit.StandsAlone(t, page)
	if seen["section"] != 1 || seen["svg"] != 2 || seen["path"] != 2 || seen["b"] != 0 {
		t.Errorf("it has %v", seen)
	}
	for _, say := range []string{"Mine", "By hand.", `</script><b>"one" & two`} {
		if !strings.Contains(words, say) {
			t.Errorf("it does not say %q", say)
		}
	}
	for _, has := range []string{`class="page"`, `stroke="#`} {
		if !bytes.Contains(page, []byte(has)) {
			t.Errorf("it has no %s", has)
		}
	}
}

func TestACopyThatCannotBeWritten(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "full")
	if err := os.WriteFile(file, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := To(filepath.Join(file, "copy.html"), things, format, inks).Write(Page{}); err == nil {
		t.Error("it is written")
	}
	if _, err := To(filepath.Join(t.TempDir(), "copy.html"), things, format, inks).Write(Page{Things: 1}); err == nil {
		t.Error("what the app's page cannot draw is written")
	}
}
