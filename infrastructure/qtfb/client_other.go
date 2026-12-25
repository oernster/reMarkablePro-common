//go:build !linux

package qtfb

import (
	"errors"
	"image"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/surface"
)

// ErrUnsupported reports that qtfb exists only on the tablet's Linux.
var ErrUnsupported = errors.New("qtfb needs Linux")

// Screen exists off Linux only so the package builds and vets everywhere.
type Screen struct{}

// Open always fails off Linux.
func Open(int32, image.Point, logging.Logger) (*Screen, error) { return nil, ErrUnsupported }

// Show always fails off Linux.
func (*Screen) Show(*image.RGBA) error { return ErrUnsupported }

// ShowPart always fails off Linux.
func (*Screen) ShowPart(*image.RGBA, image.Rectangle) error { return ErrUnsupported }

// Quick always fails off Linux.
func (*Screen) Quick(bool) error { return ErrUnsupported }

// Refresh always fails off Linux.
func (*Screen) Refresh() error { return ErrUnsupported }

// Write does nothing off Linux.
func (*Screen) Write(bool) {}

// Held does nothing off Linux.
func (*Screen) Held(func() surface.Nib) {}

// Pens never delivers off Linux.
func (*Screen) Pens() <-chan surface.Pen { return nil }

// Hands never delivers off Linux.
func (*Screen) Hands() <-chan int { return nil }

// Layout is landscape off Linux, where nothing is ever shown.
func (*Screen) Layout() surface.Layout { return surface.Landscape }

// Turns never signals off Linux.
func (*Screen) Turns() <-chan struct{} { return nil }

// Taps never delivers off Linux.
func (*Screen) Taps() <-chan image.Point { return nil }

// Drags never delivers off Linux.
func (*Screen) Drags(int) <-chan surface.Drag { return nil }

// Closed never closes off Linux.
func (*Screen) Closed() <-chan struct{} { return nil }

// Close does nothing off Linux.
func (*Screen) Close() {}
