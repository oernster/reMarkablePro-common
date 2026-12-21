package canvas

import (
	"image/color"
	"testing"
)

// TestTextHeightHoldsTheInk draws words with tall letters and descenders and
// finds no ink above the ascent TextHeight reports nor below its descent.
func TestTextHeightHoldsTheInk(t *testing.T) {
	f, err := NewFonts()
	if err != nil {
		t.Fatalf("NewFonts: %v", err)
	}
	const size, width, height, baseline, left = 52, 600, 200, 120, 10
	white := color.RGBAModel.Convert(color.White)
	for _, bold := range []bool{false, true} {
		ascent, descent := New(f, 1, 1).TextHeight(size, bold)
		if ascent <= 0 || descent <= 0 {
			t.Fatalf("bold %v: ascent %d, descent %d", bold, ascent, descent)
		}
		for _, word := range []string{"Very high", "Ågjpqy", "Extreme"} {
			c := NewWhite(f, width, height)
			c.Text(word, left, baseline, size, bold, color.Black, Start)
			top, bottom := height, 0
			for y := 0; y < height; y++ {
				for x := 0; x < width; x++ {
					if c.Img.At(x, y) != white {
						top, bottom = min(top, y), max(bottom, y)
					}
				}
			}
			if top < baseline-ascent || bottom >= baseline+descent {
				t.Errorf("%q bold %v: ink rows %d to %d, outside %d to %d", word, bold, top, bottom, baseline-ascent, baseline+descent)
			}
		}
	}
}
