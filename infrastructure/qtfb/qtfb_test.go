package qtfb

import (
	"encoding/binary"
	"errors"
	"image"
	"image/color"
	"math"
	"testing"

	"remarkablepro-common/domain/surface"
)

// The tablet's two surfaces: the panel's own 2160 by 1620, landscape and
// portrait.
var (
	wide = image.Pt(2160, 1620)
	tall = image.Pt(wide.Y, wide.X)
)

func frameOf(size image.Point) *image.RGBA { return image.NewRGBA(image.Rectangle{Max: size}) }

func pixelAt(buf []byte, size image.Point, x, y int) uint16 {
	return binary.LittleEndian.Uint16(buf[(y*size.X+x)*BytesPerPixel:])
}

var allTurns = []Turn{TurnNone, TurnLeft, TurnRight, TurnHalf}

func TestPackTurnsTheFrameAgainstAppLoadsTurn(t *testing.T) {
	t.Parallel()
	const red, blue = 0xf800, 0x001f
	s := tall // the panel's own shape, the surface the dashboard asks for
	cases := []struct {
		turn Turn
		// Where the frame's top-left (red) and top-right (blue) pixels land
		// on the surface.
		redAt, blueAt image.Point
	}{
		{TurnNone, image.Pt(0, 0), image.Pt(s.X-1, 0)},
		// Measured: AppLoad shows the surface's top at the right under code
		// 2, so the frame's top row runs up the surface's left edge.
		{TurnRight, image.Pt(0, s.Y-1), image.Pt(0, 0)},
		// Code 1 mirrors code 2 (confirmed on the tablet with probe 3).
		{TurnLeft, image.Pt(s.X-1, 0), image.Pt(s.X-1, s.Y-1)},
		// Measured: code 3 shows the surface's top at the bottom.
		{TurnHalf, image.Pt(s.X-1, s.Y-1), image.Pt(0, s.Y-1)},
	}
	for _, c := range cases {
		size := FrameSize(s, c.turn)
		src := frameOf(size)
		src.SetRGBA(0, 0, color.RGBA{0xff, 0, 0, 0xff})
		src.SetRGBA(size.X-1, 0, color.RGBA{0, 0, 0xff, 0xff})
		buf := make([]byte, Bytes(s))
		if err := Pack(buf, src, s, c.turn); err != nil {
			t.Fatalf("turn %d: %v", c.turn, err)
		}
		if got := pixelAt(buf, s, c.redAt.X, c.redAt.Y); got != red {
			t.Errorf("turn %d: pixel at %v is %#04x, want the frame's red corner", c.turn, c.redAt, got)
		}
		if got := pixelAt(buf, s, c.blueAt.X, c.blueAt.Y); got != blue {
			t.Errorf("turn %d: pixel at %v is %#04x, want the frame's blue corner", c.turn, c.blueAt, got)
		}
	}
}

func TestToFrameInvertsPack(t *testing.T) {
	t.Parallel()
	for _, s := range []image.Point{wide, tall} {
		for _, turn := range allTurns {
			size := FrameSize(s, turn)
			src := frameOf(size)
			frame := image.Pt(size.X*9/10, size.Y/7)
			src.SetRGBA(frame.X, frame.Y, color.RGBA{0xff, 0xff, 0xff, 0xff})
			buf := make([]byte, Bytes(s))
			if err := Pack(buf, src, s, turn); err != nil {
				t.Fatalf("%v turn %d: %v", s, turn, err)
			}
			found := 0
			for y := 0; y < s.Y; y++ {
				for x := 0; x < s.X; x++ {
					if pixelAt(buf, s, x, y) != 0 {
						found++
						if got := ToFrame(image.Pt(x, y), s, turn); got != frame {
							t.Errorf("%v turn %d: surface (%d,%d) maps back to %v, want %v", s, turn, x, y, got, frame)
						}
					}
				}
			}
			if found != 1 {
				t.Errorf("%v turn %d: %d lit pixels, want 1", s, turn, found)
			}
		}
	}
}

func TestAQuarterTurnSwapsTheFramesShapeAndLayout(t *testing.T) {
	t.Parallel()
	for _, turn := range allTurns {
		size := FrameSize(tall, turn)
		want := surface.Portrait
		if turn.quarter() {
			want = surface.Landscape
		}
		if got := LayoutOf(size); got != want {
			t.Errorf("turn %d: frame %v is %s, want %s", turn, size, got, want)
		}
	}
}

func TestPackRefusesWrongSizesAndTurns(t *testing.T) {
	t.Parallel()
	if err := Pack(make([]byte, Bytes(tall)), frameOf(tall), tall, TurnRight); !errors.Is(err, ErrFrameSize) {
		t.Errorf("an unturned frame under a quarter turn: %v", err)
	}
	if err := Pack(make([]byte, Bytes(tall)), frameOf(image.Pt(10, 10)), tall, TurnNone); !errors.Is(err, ErrFrameSize) {
		t.Errorf("small frame: %v", err)
	}
	if err := Pack(make([]byte, Bytes(tall)-1), frameOf(tall), tall, TurnNone); !errors.Is(err, ErrFrameSize) {
		t.Errorf("small buffer: %v", err)
	}
	for _, bad := range []Turn{-1, turns} {
		if err := Pack(make([]byte, Bytes(tall)), frameOf(tall), tall, bad); !errors.Is(err, ErrTurn) {
			t.Errorf("turn %d: %v", bad, err)
		}
	}
}

func TestOnlySizesTheInitMessageCanCarryAreValid(t *testing.T) {
	t.Parallel()
	for _, ok := range []image.Point{wide, tall, image.Pt(math.MaxUint16, 1)} {
		if !validSize(ok) {
			t.Errorf("%v refused", ok)
		}
	}
	for _, bad := range []image.Point{{}, image.Pt(-1, 1), image.Pt(1, 0), image.Pt(math.MaxUint16+1, 1), image.Pt(1, math.MaxUint16+1)} {
		if validSize(bad) {
			t.Errorf("%v accepted", bad)
		}
	}
}

func TestMessages(t *testing.T) {
	t.Parallel()
	for _, size := range []image.Point{wide, tall} {
		init := encodeInit(0x01020304, size)
		if len(init) != clientMessage || init[0] != msgCustomInitialize || binary.LittleEndian.Uint32(init[offKey:]) != 0x01020304 || init[offFormat] != formatRGB565 ||
			int(binary.LittleEndian.Uint16(init[offWidth:])) != size.X || int(binary.LittleEndian.Uint16(init[offHeight:])) != size.Y {
			t.Errorf("init % x", init)
		}
	}
	if u := encodeUpdateAll(); u[0] != msgUpdate || binary.LittleEndian.Uint32(u[offUpdateKind:]) != updateAll {
		t.Errorf("update % x", u)
	}
	if m := encodeTerminate(); m[0] != msgTerminate {
		t.Errorf("terminate % x", m)
	}
}

// TestShowAsksForTheContentModeAndAFullRefresh holds the measured fix for
// green turning grey: the content refresh mode, the update, a full refresh.
func TestShowAsksForTheContentModeAndAFullRefresh(t *testing.T) {
	t.Parallel()
	got := showMessages()
	if len(got) != 3 {
		t.Fatalf("%d messages, want 3", len(got))
	}
	for i, m := range got {
		if len(m) != clientMessage {
			t.Errorf("message %d is %d bytes, want %d", i, len(m), clientMessage)
		}
	}
	if got[0][0] != msgSetRefreshMode || binary.LittleEndian.Uint32(got[0][offRefreshMode:]) != refreshContent {
		t.Errorf("first % x, want the content refresh mode", got[0])
	}
	if got[1][0] != msgUpdate || binary.LittleEndian.Uint32(got[1][offUpdateKind:]) != updateAll {
		t.Errorf("second % x, want an update of the whole surface", got[1])
	}
	if got[2][0] != msgRequestFullRefresh {
		t.Errorf("third % x, want a full refresh", got[2])
	}
}

func reply(key int32, size uint64) []byte {
	b := make([]byte, serverMessage)
	binary.LittleEndian.PutUint32(b[offShmKey:], uint32(key))
	binary.LittleEndian.PutUint64(b[offShmSize:], size)
	return b
}

func TestInitReplyIsDistrusted(t *testing.T) {
	t.Parallel()
	// The size the probe measured on the tablet.
	key, size, err := decodeInitReply(reply(7, 6998400), wide)
	if err != nil || key != 7 || size != 6998400 {
		t.Errorf("good reply: %d %d %v", key, size, err)
	}
	if _, size, err := decodeInitReply(reply(7, 6998400), tall); err != nil || size != 6998400 {
		t.Errorf("a portrait surface needs the same memory: %d %v", size, err)
	}
	want := uint64(Bytes(wide))
	for _, bad := range [][]byte{reply(7, want-1), reply(7, maxSurfaces*want+1), make([]byte, offShmSizeEnd-1)} {
		if _, _, err := decodeInitReply(bad, wide); !errors.Is(err, ErrReply) {
			t.Errorf("accepted % x", bad)
		}
	}
}

func input(kind uint32, x, y int32) []byte {
	b := make([]byte, serverMessage)
	b[0] = msgUserInput
	binary.LittleEndian.PutUint32(b[offInputType:], kind)
	binary.LittleEndian.PutUint32(b[offInputX:], uint32(x))
	binary.LittleEndian.PutUint32(b[offInputY:], uint32(y))
	return b
}

func TestDecodeTap(t *testing.T) {
	t.Parallel()
	for _, kind := range []uint32{touchRelease, penRelease} {
		if x, y, ok := decodeTap(input(kind, 100, 91)); !ok || x != 100 || y != 91 {
			t.Errorf("kind %#x: %d %d %v", kind, x, y, ok)
		}
	}
	notTaps := [][]byte{input(0x10, 1, 1), input(touchRelease, 1, 1)[:inputEnd-1], reply(1, uint64(Bytes(wide)))}
	for _, b := range notTaps {
		if _, _, ok := decodeTap(b); ok {
			t.Errorf("tap from % x", b)
		}
	}
}

func state(kind byte, reason, code uint32) []byte {
	b := make([]byte, serverMessage)
	b[0] = kind
	binary.LittleEndian.PutUint32(b[offStateReason:], reason)
	binary.LittleEndian.PutUint32(b[offStateRot:], code)
	return b
}

func TestDecodeRotation(t *testing.T) {
	t.Parallel()
	for _, kind := range []byte{msgDeviceStateInit, msgDeviceStateChanged} {
		if turn, ok, err := decodeRotation(state(kind, reasonRotation, 2)); !ok || err != nil || turn != TurnRight {
			t.Errorf("type %d: %d %v %v", kind, turn, ok, err)
		}
	}
	notRotations := [][]byte{
		state(msgDeviceStateChanged, reasonRotation+1, 2),
		state(msgDeviceStateChanged, reasonRotation, 2)[:stateEnd-1],
		input(touchRelease, 1, 1),
	}
	for _, b := range notRotations {
		if _, ok, _ := decodeRotation(b); ok {
			t.Errorf("rotation from % x", b)
		}
	}
	// A code outside AppLoad's four is a rotation message but is refused.
	if _, ok, err := decodeRotation(state(msgDeviceStateChanged, reasonRotation, uint32(turns))); !ok || !errors.Is(err, ErrTurn) {
		t.Errorf("foreign code: %v %v", ok, err)
	}
}
