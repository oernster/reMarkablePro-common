package hues

import "testing"

// A wavelength has the hue whose band it is in; the bands cover all the light we see, each
// from where the last one ends.
func TestTheHueOfAWavelength(t *testing.T) {
	t.Parallel()
	for nm, want := range map[float64]Hue{379.9: Ultraviolet, 380: Purple, 449.9: Purple, 450: Blue, 589.3: Yellow, 625: Red, 750: Red, 750.1: Infrared} {
		if got := HueOf(nm); got != want || got.Seen() != (nm >= Shortest && nm <= Longest) {
			t.Errorf("%v nm has hue %d, not %d", nm, got, want)
		}
	}
	last := float64(Shortest)
	for _, b := range Bands() {
		if b.From != last || HueOf(b.From) != b.Hue || b.To <= b.From {
			t.Errorf("the band of %d is from %v to %v after %v", b.Hue, b.From, b.To, last)
		}
		last = b.To
	}
	if last != Longest {
		t.Errorf("the bands end at %v", last)
	}
}
