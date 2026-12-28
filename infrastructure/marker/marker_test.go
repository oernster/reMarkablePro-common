package marker

import (
	"encoding/binary"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
)

func event(kind, code uint16, value int32) []byte {
	b := make([]byte, eventSize)
	binary.LittleEndian.PutUint16(b[offType:], kind)
	binary.LittleEndian.PutUint16(b[offCode:], code)
	binary.LittleEndian.PutUint32(b[offValue:], uint32(value))
	return b
}

// The largest values the Paper Pro's pen gives (measured).
const (
	most, lean = surface.MostCount, 9000
	wide, tall = 11180, 15340
)

func TestThePenTellsItsPressureTiltAndEnd(t *testing.T) {
	t.Parallel()
	var m Marker
	m.ready(most, lean, axis{0, wide}, axis{0, tall})
	var b []byte
	for _, e := range [][]byte{
		event(typeAbs, absPressure, most/4), event(typeAbs, absTiltX, -lean/2), event(typeAbs, absTiltY, 0),
		event(typeKey, keyRubber, 1), event(typeKey, keyRubber+1, 0), event(typeSync, syncReport+3, 0),
	} {
		b = append(b, e...)
	}
	m.take(append(b, 1, 2, 3))
	if got := m.Nib(); got != (surface.Nib{Pressure: 0.25, Tilt: 0.5, Rubber: true}) {
		t.Errorf("the pen is %+v", got)
	}
	m.take(event(typeAbs, absPressure, 2*most))
	m.take(event(typeKey, keyRubber, 0))
	if got := m.Nib(); got.Pressure != 1 || got.Rubber {
		t.Errorf("pressed past its most the pen is %+v", got)
	}
	m.lost()
	if got := m.Nib(); got != surface.Plain {
		t.Errorf("a lost pen is %+v", got)
	}
}

// A device that gives no range is not believed.
func TestAPenWithNoRangeIsPlain(t *testing.T) {
	t.Parallel()
	var m Marker
	m.ready(0, lean, axis{0, wide}, axis{0, tall})
	if got := m.Nib(); got != surface.Plain {
		t.Errorf("the pen is %+v", got)
	}
}

func TestNoDeviceIsAPlainPen(t *testing.T) {
	t.Parallel()
	log := &testkit.Log{}
	if got := Open(log).Nib(); got != surface.Plain {
		t.Errorf("the pen is %+v", got)
	}
	if !log.Says("the pen's device") {
		t.Error("the log does not say there is none")
	}
}

// at is a report of the pen at a time after the tablet's start: where it is and how hard it presses.
func at(when time.Duration, x, y, count int32) (b []byte) {
	for _, e := range [][]byte{event(typeAbs, absX, x), event(typeAbs, absY, y), event(typeAbs, absPressure, count), event(typeSync, syncReport, 0)} {
		binary.LittleEndian.PutUint64(e, uint64(when/time.Second))
		binary.LittleEndian.PutUint64(e[offMicros:], uint64(when%time.Second/time.Microsecond))
		b = append(b, e...)
	}
	return b
}

// Each touch that is followed has its own readings, by the device's clock; those taken are
// forgotten with any before them; hovering and what comes with nobody following are not kept.
func TestTheReadingsOfATouch(t *testing.T) {
	t.Parallel()
	var m Marker
	m.ready(most, lean, axis{0, wide}, axis{0, tall})
	touch := func(from time.Duration) int {
		m.take(at(from, 0, 0, 0))
		m.take(event(typeKey, keyTouch, 1))
		m.take(at(from+2*time.Millisecond, wide/2, tall/4, 1024))
		m.take(at(from+4*time.Millisecond, wide, tall/2, 2048))
		m.take(event(typeKey, keyTouch, 0))
		m.take(at(from+6*time.Millisecond, wide, tall, 0))
		return m.Nib().Touch
	}
	if got := m.Traced(touch(0)); got != nil {
		t.Errorf("with nobody following there is %v", got)
	}
	m.Follow(true)
	first, second := touch(time.Second), touch(2*time.Second)
	want := []surface.Reading{{When: 2002 * time.Millisecond, X: 0.5, Y: 0.25, Count: 1024}, {When: 2004 * time.Millisecond, X: 1, Y: 0.5, Count: 2048}}
	if got := m.Traced(second); second != first+1 || !slices.Equal(got, want) {
		t.Errorf("touch %d after %d reads %v", second, first, got)
	}
	if got := m.Traced(first); got != nil {
		t.Errorf("one before those taken reads %v", got)
	}
	third := touch(3 * time.Second)
	m.Follow(false)
	if got := m.Traced(third); got != nil {
		t.Errorf("once no longer followed it reads %v", got)
	}
}

// What one touch keeps has an end, however long the pen rests.
func TestALongTouchIsCut(t *testing.T) {
	t.Parallel()
	var m Marker
	m.ready(most, lean, axis{0, wide}, axis{0, tall})
	m.Follow(true)
	m.take(event(typeKey, keyTouch, 1))
	for range mostReadings + 1 {
		m.take(at(0, 1, 1, 1))
	}
	if n := len(m.Traced(1)); n != mostReadings {
		t.Errorf("it keeps %d", n)
	}
}
