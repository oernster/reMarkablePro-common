package surface

import "image"

// Drag is a finger or pen moved across the screen: where it touched and
// where it lifted.
type Drag struct{ From, To image.Point }

// By is how far it moved.
func (d Drag) By() image.Point { return d.To.Sub(d.From) }

// AtLeast reports whether it moved at least n pixels in a straight line.
func (d Drag) AtLeast(n int) bool {
	by := d.By()
	return by.X*by.X+by.Y*by.Y >= n*n
}
