package photographs

import (
	"bytes"
	"image"
	"image/jpeg"
	"testing"
	"testing/fstest"
)

// Each of the two is had by its key; one that is not there or is no photograph is a fault.
func TestTheTwoOfAThing(t *testing.T) {
	t.Parallel()
	drawn := func(w, h int) *fstest.MapFile {
		var out bytes.Buffer
		if err := jpeg.Encode(&out, image.NewRGBA(image.Rect(0, 0, w, h)), nil); err != nil {
			t.Fatal(err)
		}
		return &fstest.MapFile{Data: out.Bytes()}
	}
	in := fstest.MapFS{"clock.jpg": drawn(96, 64), "clock-small.jpg": drawn(48, 32), "words.jpg": {Data: []byte("words")}}
	for small, wide := range map[bool]int{false: 96, true: 48} {
		if img, err := Read(in, "clock", small); err != nil || img.Bounds().Dx() != wide {
			t.Errorf("small %v: %v", small, err)
		}
	}
	for _, key := range []string{"words", "none"} {
		if _, err := Read(in, key, false); err == nil {
			t.Errorf("%s is read", key)
		}
	}
}
