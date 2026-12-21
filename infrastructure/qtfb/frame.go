// Package qtfb shows frames through AppLoad's qtfb window: a SOCK_SEQPACKET
// socket for messages and a shared-memory RGB565 surface for pixels. The
// wire format follows AppLoad 0.6.0's src/qtfb/common.h and was proved on a
// Paper Pro (firmware 3.29.1.0).
package qtfb

import (
	"errors"
	"image"
	"math"

	"remarkablepro-common/domain/surface"
)

// The surface keeps one size for as long as the window is open: AppLoad fixes
// it per connection. With supportsRotation in the manifest, AppLoad turns the
// surface by the rotation code it reports while the tablet's interface turns
// with the tablet (measured on the tablet, 2026-12-21: under code 2 the
// surface's top showed at the viewer's right, under code 3 at the bottom). So
// the frame is drawn in the shape the turned surface has on the screen and
// packed turned the other way; the two turns cancel and the picture reads
// upright and fills the screen whichever way the tablet is held.
const BytesPerPixel = 2

// Turn is AppLoad's rotation code: how far AppLoad turns the surface.
type Turn int

const (
	TurnNone Turn = iota
	TurnLeft
	TurnRight
	TurnHalf
	turns // the number of codes; anything at or past it is foreign
)

// valid reports whether t is one of AppLoad's four codes.
func (t Turn) valid() bool { return t >= TurnNone && t < turns }

// quarter reports whether t turns the surface on its side.
func (t Turn) quarter() bool { return t == TurnLeft || t == TurnRight }

// ErrFrameSize reports a surface size the wire cannot carry, a frame that is
// not the shape the turn needs or a buffer too small for the surface.
var ErrFrameSize = errors.New("frame does not match the qtfb surface")

// ErrTurn reports a rotation code outside AppLoad's four.
var ErrTurn = errors.New("qtfb: unknown rotation code")

// Bytes is the shared memory a surface of size needs.
func Bytes(size image.Point) int { return size.X * size.Y * BytesPerPixel }

// FrameSize is the frame a surface of size needs under t: a quarter turn
// swaps its sides.
func FrameSize(surface image.Point, t Turn) image.Point {
	if t.quarter() {
		return image.Pt(surface.Y, surface.X)
	}
	return surface
}

// LayoutOf is the layout a frame of size is drawn in: wider than tall is
// landscape.
func LayoutOf(size image.Point) surface.Layout {
	if size.X > size.Y {
		return surface.Landscape
	}
	return surface.Portrait
}

// validSize reports whether the init message can carry size: each side is
// sent as an unsigned 16-bit number.
func validSize(size image.Point) bool {
	return size.X > 0 && size.Y > 0 && size.X <= math.MaxUint16 && size.Y <= math.MaxUint16
}

// RGB565 bit layout.
const (
	redShift, greenShift = 11, 5
	redDrop, greenDrop   = 3, 2
	blueDrop             = 3
	byteBits             = 8
)

// Pack writes a frame into a surface of size as little-endian RGB565, turned
// against t so AppLoad's own turn shows it upright.
func Pack(dst []byte, src *image.RGBA, surface image.Point, t Turn) error {
	if !t.valid() {
		return ErrTurn
	}
	b := src.Bounds()
	if b.Size() != FrameSize(surface, t) || len(dst) < Bytes(surface) {
		return ErrFrameSize
	}
	i := 0
	for py := 0; py < surface.Y; py++ {
		for px := 0; px < surface.X; px++ {
			p := ToFrame(image.Pt(px, py), surface, t)
			o := src.PixOffset(b.Min.X+p.X, b.Min.Y+p.Y)
			v := uint16(src.Pix[o]>>redDrop)<<redShift | uint16(src.Pix[o+1]>>greenDrop)<<greenShift | uint16(src.Pix[o+2]>>blueDrop)
			dst[i], dst[i+1] = byte(v), byte(v>>byteBits)
			i += BytesPerPixel
		}
	}
	return nil
}

// ToFrame turns a point on a surface of size into the frame point Pack put
// there under t. Pack and the taps both use it, so a tap always lands on what
// was drawn under the finger.
func ToFrame(p, surface image.Point, t Turn) image.Point {
	switch t {
	case TurnRight:
		// AppLoad shows the surface's top at the right, so the frame's top
		// was packed down the surface's left edge.
		return image.Pt(surface.Y-1-p.Y, p.X)
	case TurnLeft:
		return image.Pt(p.Y, surface.X-1-p.X)
	case TurnHalf:
		return image.Pt(surface.X-1-p.X, surface.Y-1-p.Y)
	}
	return p
}
