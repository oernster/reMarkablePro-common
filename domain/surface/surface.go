// Package surface names the two shapes a screen is drawn in. The shape
// follows the way the tablet is held; nothing chooses or stores it. It
// imports nothing.
package surface

// Layout is the shape a screen is drawn in.
type Layout string

const (
	Landscape Layout = "landscape"
	Portrait  Layout = "portrait"
)
