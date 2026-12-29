// Package strokes is handwriting as the files that hold it have it: a stroke's
// points are whole numbers, each but the first told by how far it is from the
// one before.
package strokes

import (
	"encoding/json"
	"errors"
	"math"

	"remarkablepro-common/domain/ink"
)

const (
	// each is how many numbers a point takes: its x, y and width.
	each = 3
)

// ErrDamaged refuses strokes no pen could have drawn.
var ErrDamaged = errors.New("not handwriting")

// Strokes are strokes that a file can hold.
type Strokes []ink.Stroke

// Words are those in a box as a file holds them.
type Words struct {
	Typed   string  `json:",omitempty"`
	Strokes Strokes `json:",omitempty"`
}

type stroke struct {
	Pen    ink.Pen
	Hue    ink.Hue
	Points []int
}

// MarshalJSON writes strokes.
func (s Strokes) MarshalJSON() ([]byte, error) {
	var out []stroke
	for _, st := range s {
		out = append(out, stroke{st.Pen, st.Hue, packed(st.Points)})
	}
	return json.Marshal(out)
}

// UnmarshalJSON reads strokes, refusing any that could not have been written.
func (s *Strokes) UnmarshalJSON(raw []byte) error {
	var in []stroke
	if err := json.Unmarshal(raw, &in); err != nil {
		return err
	}
	*s = nil
	for _, st := range in {
		if !Within(st.Pen, ink.Pens) || !Within(st.Hue, ink.Hues) || len(st.Points) == 0 || len(st.Points)%each != 0 {
			return ErrDamaged
		}
		*s = append(*s, ink.Drawn(st.Pen, st.Hue, unpacked(st.Points)))
	}
	return nil
}

// Within reports whether v, read from a file, is one of that many.
func Within[T ~int](v, of T) bool { return v >= 0 && v < of }

func packed(points []ink.Point) []int {
	out := make([]int, 0, each*len(points))
	var last [each]int
	for _, p := range points {
		for i, v := range [each]float64{p.X, p.Y, p.W} {
			whole := int(math.Round(v * ink.Fine))
			out = append(out, whole-last[i])
			last[i] = whole
		}
	}
	return out
}

func unpacked(numbers []int) []ink.Point {
	out := make([]ink.Point, len(numbers)/each)
	var sum [each]int
	for i := range out {
		for n := range sum {
			sum[n] += numbers[i*each+n]
		}
		out[i] = ink.Point{X: float64(sum[0]) / ink.Fine, Y: float64(sum[1]) / ink.Fine, W: float64(sum[2]) / ink.Fine}
	}
	return out
}
