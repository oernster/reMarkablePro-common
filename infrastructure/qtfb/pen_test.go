package qtfb

import (
	"bytes"
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
)

func TestEveryMovementOfThePenIsRead(t *testing.T) {
	t.Parallel()
	for kind, want := range map[uint32]surface.Phase{penPress: surface.Down, penMove: surface.Moved, penRelease: surface.Up} {
		if got, at, ok := decodePen(input(kind, -3, 7)); !ok || got != want || at != image.Pt(-3, 7) {
			t.Errorf("%#x is %v at %v, %v", kind, got, at, ok)
		}
	}
	for _, b := range [][]byte{input(touchPress, 1, 1), input(penPress, 1, 1)[:inputEnd-1], reply(1, 1)} {
		if _, _, ok := decodePen(b); ok {
			t.Errorf("a pen from % x", b)
		}
	}
}

// hand plays touches and lifts, each at its time in milliseconds after the pen
// last moved; it answers the last count.
func hand(moves ...[4]int) int {
	var f fingers
	start := time.Unix(1, 0)
	f.penned(start)
	n := 0
	for _, m := range moves {
		t := touch{contact: contact{id: uint32(m[1])}, down: m[0] == 1, at: image.Pt(m[2], 0)}
		n, _ = f.take(t, start.Add(time.Duration(m[3])*time.Millisecond))
	}
	return n
}

func TestFingersAreCountedAndARestingHandIsNot(t *testing.T) {
	t.Parallel()
	const down, up = 1, 0
	for name, c := range map[string]struct {
		want  int
		moves [][4]int
	}{
		"one":                {1, [][4]int{{down, 1, 0, 1000}, {up, 1, 5, 3000}}},
		"two":                {2, [][4]int{{down, 1, 0, 1000}, {down, 2, 200, 1050}, {up, 1, 0, 1100}, {up, 2, 200, 1150}}},
		"three":              {3, [][4]int{{down, 1, 0, 1000}, {down, 2, 200, 1010}, {down, 3, 400, 1020}, {up, 3, 400, 1100}, {up, 1, 0, 1100}, {up, 2, 200, 1150}}},
		"one of two lifted":  {0, [][4]int{{down, 1, 0, 1000}, {down, 2, 200, 1050}, {up, 1, 0, 1100}}},
		"two held":           {0, [][4]int{{down, 1, 0, 1000}, {down, 2, 200, 1050}, {up, 1, 0, 1100}, {up, 2, 200, 1600}}},
		"a slide":            {0, [][4]int{{down, 1, 0, 1000}, {up, 1, tapReach, 1100}}},
		"beside the pen":     {0, [][4]int{{down, 1, 0, 100}, {up, 1, 0, 1000}}},
		"a lift not touched": {0, [][4]int{{up, 1, 0, 1000}}},
	} {
		if got := hand(c.moves...); got != c.want {
			t.Errorf("%s: %d fingers, want %d", name, got, c.want)
		}
	}
	var f fingers
	now := time.Unix(1, 0)
	f.take(touch{down: true}, now)
	f.penned(now.Add(time.Second))
	if n, _ := f.take(touch{}, now.Add(time.Minute)); n != 0 {
		t.Errorf("a hand the pen moved beside tapped with %d", n)
	}
}

// A hand at rest, a lift never told and a hand the pen was beside each leave a
// later finger free to tap.
func TestNothingBlocksALaterFinger(t *testing.T) {
	t.Parallel()
	const hand, finger = 1, 2
	start := time.Unix(1, 0)
	at := func(ms int) time.Time { return start.Add(time.Duration(ms) * time.Millisecond) }
	on := func(id uint32, down bool) touch { return touch{contact: contact{id: id}, down: down} }
	for name, pen := range map[string]bool{"at rest": false, "beside the pen": true} {
		var f fingers
		f.take(on(hand, true), at(1000))
		if pen {
			f.penned(at(1100))
		}
		f.take(on(finger, true), at(2000))
		if n, _ := f.take(on(finger, false), at(2100)); n != 1 {
			t.Errorf("%s: a finger tapped with %d", name, n)
		}
		if n, _ := f.take(on(hand, false), at(2200)); n != 0 {
			t.Errorf("%s: the hand lifting tapped with %d", name, n)
		}
	}
}

// A part packed is the same as the whole packed, under every turn.
func TestAPartIsPackedAsTheWholeIs(t *testing.T) {
	t.Parallel()
	small := image.Pt(12, 16)
	for _, turn := range allTurns {
		src := frameOf(FrameSize(small, turn))
		part := image.Rect(2, 3, 7, 5)
		for y := part.Min.Y; y < part.Max.Y; y++ {
			for x := part.Min.X; x < part.Max.X; x++ {
				src.SetRGBA(x, y, color.RGBA{uint8(40 * x), uint8(40 * y), 0xff, 0xff})
			}
		}
		whole, some := make([]byte, Bytes(small)), make([]byte, Bytes(small))
		if err := Pack(whole, src, small, turn); err != nil {
			t.Fatal(err)
		}
		on, err := PackPart(some, src, part, small, turn)
		if err != nil || !bytes.Equal(whole, some) {
			t.Errorf("turn %d: the part went to %v, %v", turn, on, err)
		}
		if on.Dx()*on.Dy() != part.Dx()*part.Dy() || !on.In(image.Rectangle{Max: small}) {
			t.Errorf("turn %d: %v of the surface for %v", turn, on, part)
		}
		u := encodeUpdatePart(on)
		if u[0] != msgUpdate || binary.LittleEndian.Uint32(u[offUpdateKind:]) != updatePart ||
			int(binary.LittleEndian.Uint32(u[offPartX:])) != on.Min.X || int(binary.LittleEndian.Uint32(u[offPartY:])) != on.Min.Y ||
			int(binary.LittleEndian.Uint32(u[offPartW:])) != on.Dx() || int(binary.LittleEndian.Uint32(u[offPartH:])) != on.Dy() {
			t.Errorf("the update is % x", u)
		}
	}
	src, buf := frameOf(small), make([]byte, Bytes(small))
	if on, err := PackPart(buf, src, image.Rect(50, 50, 60, 60), small, TurnNone); err != nil || !on.Empty() {
		t.Errorf("a part off the frame went to %v, %v", on, err)
	}
	if _, err := PackPart(buf, src, image.Rect(0, 0, 1, 1), small, turns); !errors.Is(err, ErrTurn) {
		t.Errorf("a turn there is not: %v", err)
	}
	if _, err := PackPart(buf[1:], src, image.Rect(0, 0, 1, 1), small, TurnNone); !errors.Is(err, ErrFrameSize) {
		t.Errorf("a small buffer: %v", err)
	}
}
