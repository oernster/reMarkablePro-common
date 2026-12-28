package writing

import (
	"image"
	"time"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
)

// Boxed is a page of an app's own with boxes to write in, each known by its place
// among them.
type Boxed interface {
	Boxes() []Box
	// Words are those in a box; Put puts others there.
	Words(i int) ink.Words
	Put(i int, w ink.Words)
	// Jot opens what is written in a box for the pen.
	Jot(i int) *notebook.Notebook
	// Draw draws part of a box again on a frame drawn before, with w in it.
	Draw(frame *image.RGBA, i int, w ink.Words, part image.Rectangle)
}

// Keeper is Boxed whose words are saved as they are written, rather than when the
// reader asks for it. Keep saves them; it answers whether the page now has something
// else to say.
type Keeper interface{ Keep() (says bool) }

// Traced is a Keeper that measures what is written. Reads says that a page of it shows with the
// pen writing, else that it no longer does. Takes asks as the pen is put in a box whether it may
// write there; Wrote says that a stroke in it is over, with the pen as it was put down. What the page
// then says waits until the pen has been away for QuietFor.
type Traced interface {
	Keeper
	Reads(on bool)
	Takes(i int, nib surface.Nib) bool
	Wrote(i int, nib surface.Nib)
}

// Boxes has the boxes of the page showing written in with the pen, beside an app's own run
// loop: that waits on Settling and Saving too, hands over each movement of the pen and says
// when it shows another page. Outside the boxes the pen taps.
type Boxes struct {
	Inking
	// Saving is until what was written is saved; nil while there is nothing to save.
	Saving <-chan time.Time

	screen Screen
	after  func(time.Duration) <-chan time.Time
	log    logging.Logger

	of     Boxed       // nil while no page with boxes shows
	boxes  []Box       // its boxes
	frame  *image.RGBA // what is showing; nil while it is another screen
	quick  bool        // the refresh is the one ink needs
	wields bool        // the pen writes rather than taps

	n        *notebook.Notebook // the box written in while the pen is in it
	at       int
	nib      surface.Nib // as it was put down there
	pressing bool        // the pen is tapping
}

// NewBoxes writes on screen; after waits (time.After in production).
func NewBoxes(screen Screen, after func(time.Duration) <-chan time.Time, log logging.Logger) *Boxes {
	return &Boxes{screen: screen, after: after, log: log}
}

// Turn leaves the page showing for another, nil for one with no boxes: what was being
// written is kept, colours have their own refresh back and the pen writes where there is
// something to write in. Shown says what frame the page then came to.
func (b *Boxes) Turn(to Boxed) {
	b.Lift()
	b.Save()
	b.colours()
	b.wield(to != nil)
	b.Inking, b.pressing = Inking{}, false
	b.reads(false)
	b.of, b.boxes, b.frame = to, nil, nil
	b.reads(true)
	if to != nil {
		b.boxes = to.Boxes()
	}
}

// reads says to a page that measures whether the pen writes on it.
func (b *Boxes) reads(on bool) {
	if of, traced := b.of.(Traced); traced {
		of.Reads(on)
	}
}

func (b *Boxes) Shown(frame *image.RGBA) { b.frame = frame }

// Fault drops what was under way, for a screen that says that the app itself failed.
func (b *Boxes) Fault() {
	b.Inking, b.n, b.frame, b.pressing = Inking{}, nil, nil, false
}

// Aside runs a screen over the page showing, in which the pen taps.
func (b *Boxes) Aside(show func()) {
	b.Lift()
	b.Save()
	wields := b.wields
	b.colours()
	b.wield(false)
	b.reads(false)
	show()
	b.reads(true)
	b.wield(wields)
}

// refresh asks for the refresh ink needs, else for the one colours do.
func (b *Boxes) refresh(quick bool) {
	b.quick = quick
	if err := b.screen.Quick(quick); err != nil {
		b.log.Printf("the refresh mode: %v", err)
	}
}

func (b *Boxes) colours() {
	if b.quick {
		b.refresh(false)
	}
}

func (b *Boxes) wield(writes bool) {
	if b.wields != writes {
		b.wields = writes
		b.screen.Write(writes)
	}
}

// Pen takes a movement of the pen with all of the same stroke that wait behind it, then
// shows what they changed. It answers whether the pen tapped where it lifted.
func (b *Boxes) Pen(p surface.Pen) (taps bool) {
	if b.of == nil {
		return false // it came as the page was left
	}
	if p.Phase == surface.Down {
		b.Lift()
		b.begin(p)
	}
	if b.n == nil {
		taps = p.Phase == surface.Up && b.pressing
		b.pressing = b.pressing && !taps
		return taps
	}
	box := b.boxes[b.at].Sheet
	for more := true; more; {
		b.Held = b.Held.With(b.Moves(b.n, box.OnPage(p.At, false), p))
		if p.Phase == surface.Up {
			b.wrote()
			break
		}
		select {
		case p = <-b.screen.Pens():
		default:
			more = false
		}
	}
	if b.Now() {
		b.Settle()
	}
	return false
}

// begin opens the box the pen was put down in. Writing takes the place of what was
// typed there; the eraser leaves that be.
func (b *Boxes) begin(p surface.Pen) {
	b.pressing = true
	if b.frame == nil {
		return
	}
	for i, box := range b.boxes {
		if !p.At.In(box.Area) {
			continue
		}
		if of, traced := b.of.(Traced); traced && !of.Takes(i, p.Nib) {
			b.pressing = false
			return
		}
		if b.Settle(); !b.quick {
			b.refresh(true)
		}
		b.pressing, b.at, b.nib = false, i, p.Nib
		if w := b.of.Words(i); !p.Nib.Rubber && w.Typed != "" {
			b.of.Put(i, w.Typing(""))
			b.Held = box.Shown(false)
		}
		b.n = b.of.Jot(i)
	}
}

// Lift ends a stroke as though the pen had been taken up.
func (b *Boxes) Lift() {
	if b.n != nil {
		b.Held = b.Held.With(b.n.Up())
		b.wrote()
		b.Settle()
	}
}

// wrote puts what was written in the box it was written in.
func (b *Boxes) wrote() {
	b.of.Put(b.at, b.of.Words(b.at).Written(b.n.Strokes()))
	b.n = nil
	if of, traced := b.of.(Traced); traced {
		of.Wrote(b.at, b.nib)
		b.Saving = b.after(QuietFor)
		return
	}
	if _, keeps := b.of.(Keeper); keeps && b.Saving == nil {
		b.Saving = b.after(SaveAfter)
	}
}

// Save saves what was written, if there is anything to save and the page does so itself.
// It waits while the pen is drawing. It answers whether the page has something else to say.
func (b *Boxes) Save() (says bool) {
	if b.Saving == nil {
		return false
	}
	if b.n != nil {
		b.Saving = b.after(StillFor)
		return false
	}
	b.Saving = nil
	return b.of.(Keeper).Keep()
}

// Settle shows what the pen changed since it was last shown. After ink is rubbed out, the
// screen is left alone for a while.
func (b *Boxes) Settle() {
	due := b.Due()
	if b.frame == nil || due.Empty() {
		return
	}
	w := b.of.Words(b.at)
	if b.n != nil {
		w = w.Written(b.n.Strokes())
	}
	box := b.boxes[b.at]
	part := box.Pixels(due, false).Inset(-Edge).Intersect(box.Area)
	b.of.Draw(b.frame, b.at, w, part)
	if err := b.screen.ShowPart(b.frame, part); err != nil {
		b.log.Printf("showing a part: %v", err)
	}
	if b.Takes {
		b.Settling = b.after(SettleFor)
	}
}
