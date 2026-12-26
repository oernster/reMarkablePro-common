package table

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// What was entered comes back as it was, commas, quotes, lines and all.
func TestACopyReadsBack(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "copy.csv")
	want := [][]string{{"date", "note"}, {"2026-12-22", "two, on the \"old\" wall"}, {"", " Kaşar\nand bread "}}
	for range 2 { // a second copy takes the place of the first
		if at, err := File(path).Copy(want); err != nil || at != path {
			t.Fatalf("written to %q: %v", at, err)
		}
	}
	got, err := File(path).Read()
	if err != nil || !slices.EqualFunc(got, want, slices.Equal) {
		t.Errorf("read %q: %v", got, err)
	}
}

func TestACopyThatCannotBeWritten(t *testing.T) {
	t.Parallel()
	inTheWay := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(inTheWay, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := File(filepath.Join(inTheWay, "copy.csv")).Copy(nil); err == nil {
		t.Error("a copy under a file was written")
	}
}

func TestABadCopyIsRefused(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "copy.csv")
	if _, err := File(path).Read(); err == nil {
		t.Error("a file that is not there was read")
	}
	for name, text := range map[string]string{
		"a short row": "date,note\n2026-12-22\n", "a long row": "date,note\n2026-12-22,a,b\n",
		"an open quote": "date,note\n2026-12-22,\"cut sho", "a stray quote": "date,note\n2026-12-22,a \"wall\n",
	} {
		if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
		if rows, err := File(path).Read(); err == nil || rows != nil {
			t.Errorf("%s was read as %q", name, rows)
		}
	}
}
