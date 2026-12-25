package surface

import "image"

// Nib is what the pen itself tells beside where it is: how hard it presses,
// from 0 to 1; how far it leans from upright, 1 being flat; whether the end
// down is the one that rubs out.
type Nib struct {
	Pressure, Tilt float64
	Rubber         bool
}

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
