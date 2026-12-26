package shots

import (
	"image"
	"slices"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
)

// What is written while the pictures are drawn is read back; the state is not kept.
func TestWhatThePicturesAreDrawnOver(t *testing.T) {
	t.Parallel()
	var store Nowhere[int]
	if state, err := store.Read(); err != nil || len(state.Bookmarks) != 0 || store.Write(state) != nil {
		t.Error("nowhere kept something")
	}
	var books Notebooks
	for _, key := range []string{"b", "a", "b"} {
		if err := books.Write(key, ink.Book{Pages: []ink.Page{{}}}); err != nil {
			t.Fatal(err)
		}
	}
	if b, err := books.Read("a"); err != nil || len(b.Pages) != 1 || !slices.Equal(books.Names(), []string{"b", "a"}) {
		t.Errorf("%v holds %d pages", books.Names(), len(b.Pages))
	}
	if err := books.Remove("b"); err != nil || !slices.Equal(books.Names(), []string{"a"}) {
		t.Errorf("with one removed there are %v", books.Names())
	}
	if s := Of("inkgem", "front", surface.Portrait, image.NewRGBA(image.Rect(0, 0, 1, 1))); s.Name != "inkgem-front-portrait.png" {
		t.Errorf("a picture is called %s", s.Name)
	}
}
