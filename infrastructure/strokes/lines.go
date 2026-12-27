package strokes

import (
	"strconv"
	"strings"

	"remarkablepro-common/domain/ink"
)

// Line is a stroke as a drawing on a web page has it: Path is that of an SVG through its
// points, Width how thick its ink is on the whole. Clear is one that what is under it shows
// through.
type Line struct {
	Path  string
	Width string
	Hue   ink.Hue
	Clear bool
}

// Lines are strokes drawn in order.
func Lines(of []ink.Stroke) (out []Line) {
	for _, st := range of {
		var path strings.Builder
		sum := 0.0
		for i, p := range st.Points {
			sum += p.W
			path.WriteString(map[bool]string{true: "M", false: "L"}[i == 0] + short(p.X) + " " + short(p.Y))
		}
		if len(st.Points) == 1 { // a dot is a line that goes nowhere
			path.WriteString("Z")
		}
		out = append(out, Line{Path: path.String(), Width: short(sum / float64(len(st.Points))), Hue: st.Hue, Clear: st.Pen == ink.Shader})
	}
	return out
}

// short is v to one place, as a file keeps it.
func short(v float64) string { return strconv.FormatFloat(v, 'f', 1, 64) }
