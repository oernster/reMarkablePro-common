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
	"time"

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
	offMicros = 8 // of the time, after its seconds

	typeSync = 0
	typeKey  = 1
	typeAbs  = 3

	syncReport  = 0 // all that was told since the last belongs together
	keyRubber   = 0x141
	keyTouch    = 0x14a
	absX        = 0x00
	absY        = 0x01
	absPressure = 0x18
	absTiltX    = 0x1a
	absTiltY    = 0x1b
)

// mostReadings is how many of one touch are kept, some two minutes of it.
const mostReadings = 1 << 16

// Marker is the pen as its device last told of it.
type Marker struct {
	mu            sync.Mutex
	known         bool
	most, lean    float64 // the largest pressure and tilt the device gives
	press, tx, ty float64
	rubber        bool
	x, y          axis
	touch         int  // the number of the last
	down          bool // it goes on
	follows       bool
	touches       map[int][]surface.Reading // those told of since it is followed
}

// axis is one of the device's: what it gives now and the most it gives.
type axis struct{ at, most int32 }

func (a axis) share() float64 { return float64(a.at) / float64(a.most) }

// Nib is the pen now; a plain one when its device cannot be read.
func (m *Marker) Nib() surface.Nib {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.known {
		return surface.Plain
	}
	share := func(v, of float64) float64 { return min(max(v/of, 0), 1) }
	return surface.Nib{Pressure: share(m.press, m.most), Tilt: share(math.Hypot(m.tx, m.ty), m.lean), Rubber: m.rubber, Touch: m.touch}
}

// Follow has every reading of each touch from now on kept until Traced takes it; without on
// what there is is forgotten and nothing more is kept.
func (m *Marker) Follow(on bool) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.follows, m.touches = on, map[int][]surface.Reading{}
}

// Traced takes the readings of a touch, those of any before it being forgotten with them; none
// for one that was not followed.
func (m *Marker) Traced(touch int) []surface.Reading {
	m.mu.Lock()
	defer m.mu.Unlock()
	of := m.touches[touch]
	for n := range m.touches {
		if n <= touch {
			delete(m.touches, n)
		}
	}
	return of
}

// ready says the device can be read, with the largest pressure and tilt it gives and where it is.
func (m *Marker) ready(most, lean int32, x, y axis) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.known, m.most, m.lean = most > 0 && lean > 0 && x.most > 0 && y.most > 0, float64(most), float64(lean)
	m.x, m.y = x, y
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
		case kind == typeKey && code == keyTouch:
			if m.down = value != 0; m.down {
				m.touch++
			}
		case kind == typeSync && code == syncReport:
			m.read(b)
		case kind != typeAbs:
		case code == absX:
			m.x.at = value
		case code == absY:
			m.y.at = value
		case code == absPressure:
			m.press = float64(value)
		case code == absTiltX:
			m.tx = float64(value)
		case code == absTiltY:
			m.ty = float64(value)
		}
	}
}

// read keeps where the pen is at the time of an event, while it touches and is followed.
func (m *Marker) read(event []byte) {
	if !m.follows || !m.down || !m.known || len(m.touches[m.touch]) >= mostReadings {
		return
	}
	seconds, micros := binary.LittleEndian.Uint64(event), binary.LittleEndian.Uint64(event[offMicros:])
	m.touches[m.touch] = append(m.touches[m.touch], surface.Reading{
		When: time.Duration(seconds)*time.Second + time.Duration(micros)*time.Microsecond,
		X:    m.x.share(), Y: m.y.share(), Count: int(m.press),
	})
}
