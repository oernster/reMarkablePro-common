package writing

import (
	"image"
	"time"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/screens"
)

// Screen is the shared one with a pen that writes on it (qtfb on the tablet).
type Screen interface {
	screens.Screen
	// ShowPart shows again the part of a frame that changed.
	ShowPart(frame *image.RGBA, part image.Rectangle) error
	// Quick asks for the refresh ink needs, else for the one colours do.
	Quick(on bool) error
	// Write has the pen's movements go to Pens, else its taps to Taps; while
	// it is on, taps of two or three fingers go to Hands.
	Write(on bool)
	Pens() <-chan surface.Pen
	Hands() <-chan int
	// Drags are the moves of at least least pixels, from when it is first asked for;
	// until then each is a tap.
	Drags(least int) <-chan surface.Drag
}

// The waits of a pen that writes.
const (
	// StillFor is how long the pen is held to straighten a line.
	StillFor = time.Second / 2
	// SaveAfter is from the first change to its being saved.
	SaveAfter = 3 * time.Second
	// QuietFor is how long the pen is away before a page that measures what is written says so:
	// longer than between two words, since the page is then drawn again.
	QuietFor = 2 * time.Second
	// SettleFor is how long the screen is left to finish what was taken off it:
	// the pen moves 300 times a second and asked for as often, bits of ink stayed
	// (seen on the tablet).
	SettleFor = 120 * time.Millisecond
	// DarkFor is how long ink is left to finish turning black before it is taken
	// off: of a loop, what was drawn up to 150 ms before left a faint line and
	// drawing the page over it again did not clear that (seen on the tablet).
	DarkFor = 250 * time.Millisecond
)

// Edge is how far past an area of ink its pixels may reach.
const Edge = 2

// Inking is what the pen has changed and the screen does not show yet.
type Inking struct {
	// Takes says that the pen takes ink off where it was, rather than drawing.
	Takes bool
	// Held is what changed since the screen was last told.
	Held ink.Box
	// Settling is until the screen is told again.
	Settling <-chan time.Time
}

// Moves gives a notebook a movement of the pen, which is at that place on it.
func (k *Inking) Moves(n *notebook.Notebook, at ink.Point, p surface.Pen) ink.Box {
	_, drew := n.Drawing()
	defer func() {
		_, draws := n.Drawing()
		k.Takes = !drew && !draws && n.Loop() == nil
	}()
	switch p.Phase {
	case surface.Down:
		return n.Down(at, p.Nib)
	case surface.Moved:
		return n.Moved(at, p.Nib)
	}
	return n.Up()
}

// Now reports whether the screen may be told at once.
func (k *Inking) Now() bool { return !k.Takes || k.Settling == nil }

// Due is what the screen has to be told.
func (k *Inking) Due() ink.Box {
	box := k.Held
	k.Held, k.Settling = ink.Box{}, nil
	return box
}
