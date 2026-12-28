package surface

import (
	"image"
	"time"
)

// Nib is what the pen itself tells beside where it is: how hard it presses,
// from 0 to 1; how far it leans from upright, 1 being flat; whether the end
// down is the one that rubs out. Touch is which touch of the screen this is, as
// its device counts them; 0 where it is not read.
type Nib struct {
	Pressure, Tilt float64
	Rubber         bool
	Touch          int
}

// Reading is what the pen's device itself says of one moment of a touch, for
// what is measured rather than drawn: When by its own clock; X and Y as parts of
// the panel's shorter side and of its longer one, finer than its dots; Count is
// how hard it presses in the device's own steps, up to MostCount.
type Reading struct {
	When  time.Duration
	X, Y  float64
	Count int
}

// MostCount is the largest the Paper Pro's pen gives (measured).
const MostCount = 4096

// Plain is a nib nothing is known of: pressed half way and held upright.
var Plain = Nib{Pressure: 0.5}

// Phase is what the pen did.
type Phase int

const (
	Down Phase = iota
	Moved
	Up
)

// Pen is one movement of the pen, at a place on the frame.
type Pen struct {
	Phase Phase
	At    image.Point
	Nib   Nib
}
