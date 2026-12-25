// Package marker reads the pen's own device beside the tablet's interface,
// which goes on reading it too. AppLoad passes on where the pen is but not how
// hard it presses, how it leans or which end is down (measured on a Paper Pro,
// software 3.29.1.0).
package marker

import (
	"encoding/binary"
	"errors"
	"math"
	"sync"

	"remarkablepro-common/domain/surface"
)

// ErrNone reports that there is no pen device to read.
var ErrNone = errors.New("no pen device found")

// A kernel input event: its time, then a type, a code and a value.
const (
	eventSize = 24
	offType   = 16
	offCode   = 18
	offValue  = 20

	typeKey = 1
	typeAbs = 3

	keyRubber   = 0x141
	absPressure = 0x18
	absTiltX    = 0x1a
	absTiltY    = 0x1b
)

// Marker is the pen as its device last told of it.
type Marker struct {
	mu            sync.Mutex
	known         bool
	most, lean    float64 // the largest pressure and tilt the device gives
	press, tx, ty float64
	rubber        bool
}

// Nib is the pen now; a plain one when its device cannot be read.
func (m *Marker) Nib() surface.Nib {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.known {
		return surface.Plain
	}
	share := func(v, of float64) float64 { return min(max(v/of, 0), 1) }
	return surface.Nib{Pressure: share(m.press, m.most), Tilt: share(math.Hypot(m.tx, m.ty), m.lean), Rubber: m.rubber}
}

// ready says the device can be read, with the largest values it gives.
func (m *Marker) ready(most, lean int32) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.known, m.most, m.lean = most > 0 && lean > 0, float64(most), float64(lean)
}

// lost forgets the device.
func (m *Marker) lost() {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.known = false
}

// take reads whole events; what is left of a part of one is ignored.
func (m *Marker) take(b []byte) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for ; len(b) >= eventSize; b = b[eventSize:] {
		value := int32(binary.LittleEndian.Uint32(b[offValue:]))
		switch kind, code := binary.LittleEndian.Uint16(b[offType:]), binary.LittleEndian.Uint16(b[offCode:]); {
		case kind == typeKey && code == keyRubber:
			m.rubber = value != 0
		case kind != typeAbs:
		case code == absPressure:
			m.press = float64(value)
		case code == absTiltX:
			m.tx = float64(value)
		case code == absTiltY:
			m.ty = float64(value)
		}
	}
}
