package pngfile

import (
	"image"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func TestSave(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "a.png")
	if err := Save(path, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if img, err := png.Decode(f); err != nil || img.Bounds().Size() != image.Pt(3, 2) {
		t.Errorf("read back: %v", err)
	}
	if Save(path, image.NewRGBA(image.Rectangle{})) == nil {
		t.Error("a picture of nothing was written")
	}
	if Save(filepath.Join(path, "b.png"), image.NewRGBA(image.Rect(0, 0, 1, 1))) == nil {
		t.Error("a picture was written where there is no folder")
	}
}

type named string

func (n named) File() (string, image.Image) { return string(n), image.NewRGBA(image.Rect(0, 0, 1, 1)) }

// Each picture is written under its own name; the first that cannot be stops it.
func TestWrite(t *testing.T) {
	t.Parallel()
	in := t.TempDir()
	if err := Write(in, []named{"a.png", "b.png"}); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.png", "b.png"} {
		if _, err := os.Stat(filepath.Join(in, name)); err != nil {
			t.Error(err)
		}
	}
	if Write(filepath.Join(in, "none"), []named{"a.png"}) == nil {
		t.Error("a picture was written where there is no folder")
	}
}
