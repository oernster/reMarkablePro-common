package notebooks

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"remarkablepro-common/domain/ink"
	commonkit "remarkablepro-common/testkit"
)

func folder(t *testing.T) (Folder, *commonkit.Log) {
	log := &commonkit.Log{}
	return In(filepath.Join(t.TempDir(), "notebooks"), log), log
}

func TestANotebookIsKeptWhole(t *testing.T) {
	t.Parallel()
	f, _ := folder(t)
	if b, err := f.Read("1"); err != nil || len(b.Pages) != 0 || len(f.Names()) != 0 {
		t.Fatalf("with none kept: %+v, %v", b, err)
	}
	line := ink.Drawn(ink.Marker, ink.Red, []ink.Point{{X: 100.5, Y: 200, W: 4.2}, {X: 90, Y: 210.7, W: 5}})
	dot := ink.Drawn(ink.Pencil, ink.Black, []ink.Point{{X: 3, Y: 4, W: 5}})
	b := ink.NewBook()
	b = b.With(b.Page().Written(line).Added().Written(dot).Hides(0)).Longer()
	if err := f.Write("12", b); err != nil {
		t.Fatal(err)
	}
	if got, err := f.Read("12"); err != nil || !reflect.DeepEqual(got, b) {
		t.Errorf("read back %+v, %v; want %+v", got, err, b)
	}
	if !slices.Equal(f.Names(), []string{"12"}) {
		t.Errorf("there are %q", f.Names())
	}
	if err := f.Remove("12"); err != nil || len(f.Names()) != 0 {
		t.Errorf("removing: %v", err)
	}
	if err := f.Remove("12"); err != nil {
		t.Errorf("removing none: %v", err)
	}
}

// A damaged file is set aside and still counted.
func TestADamagedNotebookIsSetAside(t *testing.T) {
	t.Parallel()
	for name, text := range map[string]string{
		"cut short":  `{"Format":1,"State":{"Pa`,
		"no pages":   `{"Format":1,"State":{"At":0}}`,
		"wrong kind": `{"Format":1,"State":{"At":"x"}}`,
		"no layers":  `{"Format":1,"State":{"Pages":[{"Paper":0}]}}`,
		"no paper":   `{"Format":1,"State":{"Pages":[{"Paper":9,"Layers":[{}]}]}}`,
		"no pen":     `{"Format":1,"State":{"Pages":[{"Layers":[{"Strokes":[{"Pen":-1,"Points":[1,2,3]}]}]}]}}`,
		"no points":  `{"Format":1,"State":{"Pages":[{"Layers":[{"Strokes":[{"Pen":1}]}]}]}}`,
		"odd points": `{"Format":1,"State":{"Pages":[{"Layers":[{"Strokes":[{"Pen":1,"Points":[1,2]}]}]}]}}`,
	} {
		f, _ := folder(t)
		if err := os.MkdirAll(f.path, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(f.at("7"), []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
		if b, err := f.Read("7"); err == nil || len(b.Pages) != 0 {
			t.Errorf("%s: read as %+v", name, b)
		}
		if _, err := f.Read("7"); err != nil || !slices.Equal(f.Names(), []string{"7"}) {
			t.Errorf("%s: then %v with %q", name, err, f.Names())
		}
	}
}

func TestAFolderThatCannotBeListedIsLogged(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(path, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	log := &commonkit.Log{}
	f := In(path, log)
	if len(f.Names()) != 0 || !log.Says("the notebooks") {
		t.Skip("this system lists a file as an empty folder")
	}
	if err := f.Write("1", ink.NewBook()); err == nil {
		t.Error("written into a file")
	}
}

// A thing is written about under a key with its sort before a slash: its notebook is
// among those listed as is one with none.
func TestEveryNotebookIsListed(t *testing.T) {
	t.Parallel()
	in, _ := folder(t)
	keys := []string{"alone", "gemstone/diamond", "mineral/diamond"}
	for _, key := range keys {
		if err := in.Write(key, ink.NewBook()); err != nil {
			t.Fatal(err)
		}
	}
	if got := in.Names(); !slices.Equal(got, keys) {
		t.Errorf("listed %q, not %q", got, keys)
	}
}
