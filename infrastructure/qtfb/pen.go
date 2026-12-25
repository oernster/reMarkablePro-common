package qtfb

import (
	"encoding/binary"
	"image"
	"time"

	"remarkablepro-common/domain/surface"
)

// penMove is sent between a pen's touch and its lift, 300 to 480 times a
// second (measured on the tablet).
const penMove = 0x22

// decodePen reads a movement of the pen, in surface pixels; any other message
// is none. AppLoad fills in a pressure too but it is always the same one
// (measured), so it is left alone: the pen's own device tells it.
func decodePen(b []byte) (phase surface.Phase, at image.Point, ok bool) {
	if len(b) < inputEnd || b[0] != msgUserInput {
		return 0, at, false
	}
	switch binary.LittleEndian.Uint32(b[offInputType:offInputDevID]) {
	case penPress:
		phase = surface.Down
	case penMove:
		phase = surface.Moved
	case penRelease:
		phase = surface.Up
	default:
		return 0, at, false
	}
	return phase, inputAt(b), true
}

func inputAt(b []byte) image.Point {
	return image.Pt(int(int32(binary.LittleEndian.Uint32(b[offInputX:]))), int(int32(binary.LittleEndian.Uint32(b[offInputY:]))))
}

// What tells fingers tapping from a hand resting beside the pen.
const (
	// tapReach is how far a finger may slide in a tap, in pixels.
	tapReach = 40
	// severalLimit is how long two or three fingers may stay down in one.
	severalLimit = 500 * time.Millisecond
	// penQuiet is how long the pen must have been away before a touch.
	penQuiet = 250 * time.Millisecond
)

// fingers counts the fingers of a tap while the pen is writing.
type fingers struct {
	strokes strokes
	began   time.Time
	most    int
	spoilt  bool
	pen     time.Time // when the pen last moved
}

// penned notes that the pen moved: whatever touches the screen beside it is a
// hand, which is forgotten so that it cannot stand in the way of a later tap.
func (f *fingers) penned(now time.Time) {
	f.pen = now
	f.strokes.down, f.most = nil, 0
}

// take is how many fingers have tapped once the last of them lifts, with where
// it did; 0 while any is down and for a slide, a hold of several or a touch
// beside the pen. What has been down longer than fingers tap together is a hand
// at rest or a finger whose lift was never told: the next touch starts afresh.
func (f *fingers) take(t touch, now time.Time) (tapped int, at image.Point) {
	if t.down {
		if len(f.strokes.down) == 0 || now.Sub(f.began) > severalLimit {
			f.strokes.down = nil
			f.began, f.most, f.spoilt = now, 0, now.Sub(f.pen) < penQuiet
		}
		f.strokes.take(t)
		f.most = max(f.most, len(f.strokes.down))
		return 0, at
	}
	if _, seen := f.strokes.down[t.contact]; !seen {
		return 0, at
	}
	if d, _ := f.strokes.take(t); d.AtLeast(tapReach) {
		f.spoilt = true
	}
	if len(f.strokes.down) > 0 || f.spoilt || f.most == 0 || f.most > 1 && now.Sub(f.began) > severalLimit {
		return 0, at
	}
	return f.most, t.at
}
