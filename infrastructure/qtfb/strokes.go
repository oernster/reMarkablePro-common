package qtfb

import (
	"encoding/binary"
	"image"

	"remarkablepro-common/domain/surface"
)

// contact is one finger, else the pen, from its touch to its lift.
type contact struct {
	pen bool
	id  uint32
}

// maxContacts is more fingers than a hand has; past it the touches still
// waiting for a lift are forgotten, so a lift that never comes costs nothing.
const maxContacts = 10

// touch is one end of a stroke, in surface pixels.
type touch struct {
	contact
	down bool
	at   image.Point
}

// decodeTouch reads a finger's or the pen's touch or lift; any other message
// is neither.
func decodeTouch(b []byte) (touch, bool) {
	if len(b) < inputEnd || b[0] != msgUserInput {
		return touch{}, false
	}
	var t touch
	switch binary.LittleEndian.Uint32(b[offInputType:offInputDevID]) {
	case touchPress:
		t.down = true
	case touchRelease:
	case penPress:
		t.pen, t.down = true, true
	case penRelease:
		t.pen = true
	default:
		return touch{}, false
	}
	t.id = binary.LittleEndian.Uint32(b[offInputDevID:offInputX])
	t.at = image.Pt(int(int32(binary.LittleEndian.Uint32(b[offInputX:]))), int(int32(binary.LittleEndian.Uint32(b[offInputY:]))))
	return t, true
}

// strokes pairs each lift with the touch it began at.
type strokes struct{ down map[contact]image.Point }

// take is the stroke t ends; false when t begins one. A lift whose touch was
// not seen is a stroke that did not move.
func (s *strokes) take(t touch) (surface.Drag, bool) {
	if t.down {
		if s.down == nil || len(s.down) >= maxContacts {
			s.down = map[contact]image.Point{}
		}
		s.down[t.contact] = t.at
		return surface.Drag{}, false
	}
	from, seen := s.down[t.contact]
	if !seen {
		from = t.at
	}
	delete(s.down, t.contact)
	return surface.Drag{From: from, To: t.at}, true
}
