package qtfb

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
)

// Message layout: clients send 24 bytes, the server sends 32.
const (
	clientMessage = 24
	serverMessage = 32

	msgUpdate = 1
	// Custom initialize names the surface's width and height, so the app can
	// ask for a landscape surface (AppLoad 0.6.0 CustomInitMessageContents).
	msgCustomInitialize = 2
	msgTerminate        = 3
	msgUserInput        = 4
	// AppLoad 0.6.0 reports the window's rotation on connecting (init) and
	// whenever it changes, for an app whose manifest sets supportsRotation;
	// without it AppLoad sends nothing as the tablet turns (measured).
	msgDeviceStateChanged = 7
	msgDeviceStateInit    = 8
	reasonRotation        = 0
	// In AppLoad's default quick mode the Paper Pro showed pure green as
	// grey while red, yellow and blue came through; in the content mode
	// green showed (seen on the tablet, 2026-12-21).
	msgSetRefreshMode = 5
	refreshContent    = 3
	// The quickest of AppLoad's five, for ink that follows the pen (chosen by
	// eye on the tablet).
	refreshQuick = 0
	// A full refresh clears what the quick mode leaves behind.
	msgFullRefresh = 6

	updateAll    = 0
	updatePart   = 1
	formatRGB565 = 3

	// Input types that begin and end a touch or a pen stroke; those between,
	// sent as it moves, are not used.
	touchPress   = 0x10
	touchRelease = 0x11
	penPress     = 0x20
	penRelease   = 0x21

	// maxSurfaces caps the shared memory the server may ask us to map, in
	// surfaces of the size asked for; anything larger is refused rather than
	// trusted.
	maxSurfaces = 4
)

// Byte offsets inside messages.
const (
	offKey, offFormat           = 4, 8
	offWidth, offHeight         = 10, 12
	offUpdateKind               = 4
	offPartX, offPartY          = 8, 12
	offPartW, offPartH          = 16, 20
	offShmKey, offShmKeyEnd     = 8, 12
	offShmSize, offShmSizeEnd   = 16, 24
	offInputType, offInputDevID = 8, 12
	offInputX, offInputY        = 16, 20
	inputEnd                    = 28
	offStateReason, offStateRot = 8, 12
	stateEnd                    = 16
	offRefreshMode              = 4
)

// ErrReply reports an init reply that cannot be trusted.
var ErrReply = errors.New("qtfb: unusable reply")

// encodeInit asks for an RGB565 surface of size, the frame's own; size must
// be one validSize accepts.
func encodeInit(key int32, size image.Point) []byte {
	m := make([]byte, clientMessage)
	m[0] = msgCustomInitialize
	binary.LittleEndian.PutUint32(m[offKey:], uint32(key))
	m[offFormat] = formatRGB565
	binary.LittleEndian.PutUint16(m[offWidth:], uint16(size.X))
	binary.LittleEndian.PutUint16(m[offHeight:], uint16(size.Y))
	return m
}

func encodeUpdateAll() []byte {
	m := make([]byte, clientMessage)
	m[0] = msgUpdate
	binary.LittleEndian.PutUint32(m[offUpdateKind:], updateAll)
	return m
}

// encodeUpdatePart asks for part of the surface to be shown again.
func encodeUpdatePart(part image.Rectangle) []byte {
	m := make([]byte, clientMessage)
	m[0] = msgUpdate
	binary.LittleEndian.PutUint32(m[offUpdateKind:], updatePart)
	binary.LittleEndian.PutUint32(m[offPartX:], uint32(part.Min.X))
	binary.LittleEndian.PutUint32(m[offPartY:], uint32(part.Min.Y))
	binary.LittleEndian.PutUint32(m[offPartW:], uint32(part.Dx()))
	binary.LittleEndian.PutUint32(m[offPartH:], uint32(part.Dy()))
	return m
}

// encodeMode asks AppLoad for a refresh mode: on opening the content one, in
// which colours the default mode turns grey (pure green) reach the panel.
func encodeMode(quick bool) []byte {
	mode := uint32(refreshContent)
	if quick {
		mode = refreshQuick
	}
	m := make([]byte, clientMessage)
	m[0] = msgSetRefreshMode
	binary.LittleEndian.PutUint32(m[offRefreshMode:], mode)
	return m
}

func encodeTerminate() []byte { return encodeBare(msgTerminate) }

func encodeRefresh() []byte { return encodeBare(msgFullRefresh) }

// encodeBare is a message that is only its kind.
func encodeBare(kind byte) []byte {
	m := make([]byte, clientMessage)
	m[0] = kind
	return m
}

// decodeInitReply reads the shared-memory key and size, refusing a size
// smaller than the surface asked for or larger than maxSurfaces of them.
func decodeInitReply(b []byte, surface image.Point) (shmKey int32, size int, err error) {
	if len(b) < offShmSizeEnd {
		return 0, 0, fmt.Errorf("%w: %d bytes", ErrReply, len(b))
	}
	key := int32(binary.LittleEndian.Uint32(b[offShmKey:offShmKeyEnd]))
	raw := binary.LittleEndian.Uint64(b[offShmSize:offShmSizeEnd])
	want := uint64(Bytes(surface))
	if raw < want || raw > maxSurfaces*want {
		return 0, 0, fmt.Errorf("%w: shared memory of %d bytes", ErrReply, raw)
	}
	return key, int(raw), nil
}

// decodeRotation reports AppLoad's rotation code from a device-state
// message. Any other message is not one; a code outside AppLoad's four is
// refused with ErrTurn rather than trusted.
func decodeRotation(b []byte) (t Turn, ok bool, err error) {
	if len(b) < stateEnd || (b[0] != msgDeviceStateChanged && b[0] != msgDeviceStateInit) {
		return TurnNone, false, nil
	}
	if binary.LittleEndian.Uint32(b[offStateReason:offStateRot]) != reasonRotation {
		return TurnNone, false, nil
	}
	t = Turn(int32(binary.LittleEndian.Uint32(b[offStateRot:stateEnd])))
	if !t.valid() {
		return TurnNone, true, fmt.Errorf("%w: %d", ErrTurn, t)
	}
	return t, true, nil
}
