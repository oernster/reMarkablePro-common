package marker

import (
	"encoding/binary"
	"testing"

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
const most, lean = 4096, 9000

func TestThePenTellsItsPressureTiltAndEnd(t *testing.T) {
	t.Parallel()
	var m Marker
	m.ready(most, lean)
	var b []byte
	for _, e := range [][]byte{
		event(typeAbs, absPressure, most/4), event(typeAbs, absTiltX, -lean/2), event(typeAbs, absTiltY, 0),
		event(typeKey, keyRubber, 1), event(typeKey, keyRubber+1, 0), event(0, absPressure, 0),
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
	m.ready(0, lean)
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
