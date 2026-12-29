package leaves

import "remarkablepro-common/domain/hand"

// Slip is a slip of paper with some lines written on it by hand, the first of them in red: what stands for the
// reader's own pages on the front page.
func Slip(lines ...string) Drawing {
	const (
		side, inside, wrote = .08, .13, .15 // shares of the width before the slip, its rules and the words
		top, edge, pen      = 4, 5, 4
		under, ruled, spare = 7, 2, .4
		perStep             = 30 // units of the hand to the height of a line
	)
	return func(r Room) []Mark {
		out := []Mark{Box(r.W*side, top, r.W*(1-side-side), r.H-top-top, Fill{Hue: White}, edge)}
		step := (r.H - top - top) / (float64(len(lines)) + spare)
		for i, words := range lines {
			y, hue := step*float64(i+1), ""
			if i == 0 {
				hue = Red
			}
			out = append(out, Line(r.W*inside, y+under, r.W*(1-inside), y+under, ruled, Grey))
			strokes, wide := hand.Lines(words)
			size := min(step/perStep, r.W*(1-wrote-wrote)/wide)
			for _, s := range strokes {
				at := make([][2]float64, len(s))
				for k, p := range s {
					at[k] = [2]float64{r.W*wrote + p[0]*size, y + p[1]*size}
				}
				out = append(out, Poly{At: at, Edge: pen, Ink: hue})
			}
		}
		return out
	}
}
