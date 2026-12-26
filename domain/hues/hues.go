// Package hues is the colours of the light we see: where each begins among the wavelengths.
package hues

import "slices"

// Hue is the colour of a wavelength, among those the panel shows pure; what lies
// before and after them cannot be seen.
type Hue int

const (
	Ultraviolet Hue = iota
	Purple
	Blue
	Cyan
	Green
	Yellow
	Orange
	Red
	Infrared
	Hues
)

// begins are the wavelengths each hue starts at, as in Wikipedia's
// Template:Spectral colors simple table, revision 1371101177, whose violet is the
// panel's purple.
var begins = []float64{Purple: 380, Blue: 450, Cyan: 485, Green: 500, Yellow: 565, Orange: 590, Red: 625}

// Shortest and Longest are the ends of the light we see in the same table.
const (
	Shortest = 380
	Longest  = 750
)

// HueOf is the colour of a wavelength.
func HueOf(nm float64) Hue {
	if nm > Longest {
		return Infrared
	}
	i, on := slices.BinarySearch(begins, nm)
	if on {
		return Hue(i)
	}
	return Hue(i - 1)
}

// Seen reports whether a hue can be seen.
func (h Hue) Seen() bool { return h > Ultraviolet && h < Infrared }

// Band is a hue from where it begins to where it ends.
type Band struct {
	Hue      Hue
	From, To float64
}

// Bands are the hues seen, from the shortest wavelength.
func Bands() (out []Band) {
	for h := Purple; h < Infrared; h++ {
		b := Band{Hue: h, From: begins[h], To: Longest}
		if h < Red {
			b.To = begins[h+1]
		}
		out = append(out, b)
	}
	return out
}
