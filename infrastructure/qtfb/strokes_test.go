package qtfb

import (
	"encoding/binary"
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
)

func message(kind, id uint32, x, y int32) []byte {
	b := input(kind, x, y)
	binary.LittleEndian.PutUint32(b[offInputDevID:], id)
	return b
}

// Each lift is paired with its own finger's touch, the pen's kept apart from
// a finger of the same number.
func TestALiftIsPairedWithItsTouch(t *testing.T) {
	t.Parallel()
	var s strokes
	take := func(kind, id uint32, x, y int32) (surface.Drag, bool) {
		got, ok := decodeTouch(message(kind, id, x, y))
		if !ok {
			t.Fatalf("message %#x not read", kind)
		}
		return s.take(got)
	}
	for _, m := range [][4]int32{{touchPress, 1, 10, 20}, {touchPress, 2, 30, 40}, {penPress, 1, -5, 60}} {
		if d, ended := take(uint32(m[0]), uint32(m[1]), m[2], m[3]); ended {
			t.Errorf("a touch ended %v", d)
		}
	}
	for _, c := range []struct {
		kind, id uint32
		from     image.Point
	}{{touchRelease, 2, image.Pt(30, 40)}, {penRelease, 1, image.Pt(-5, 60)}, {touchRelease, 1, image.Pt(10, 20)}, {touchRelease, 1, image.Pt(7, 8)}} {
		if d, ended := take(c.kind, c.id, 7, 8); !ended || d != (surface.Drag{From: c.from, To: image.Pt(7, 8)}) {
			t.Errorf("lift %#x of %d gave %v", c.kind, c.id, d)
		}
	}
	for i := range uint32(3 * maxContacts) {
		take(touchPress, i, 0, 0)
	}
	if len(s.down) > maxContacts {
		t.Errorf("%d touches are remembered", len(s.down))
	}
}
