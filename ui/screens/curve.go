package screens

// Curve is the line from a point through cubic curves, each given by its two
// handles and its end, for a sign.
func Curve(from [2]float64, bends ...[6]float64) [][2]float64 {
	const steps = 12
	out := [][2]float64{from}
	for _, b := range bends {
		p := out[len(out)-1]
		for i := 1; i <= steps; i++ {
			t := float64(i) / steps
			u := 1 - t
			var at [2]float64
			for axis := range at {
				at[axis] = u*u*u*p[axis] + 3*u*u*t*b[axis] + 3*u*t*t*b[axis+2] + t*t*t*b[axis+4]
			}
			out = append(out, at)
		}
	}
	return out
}

// Mirrored is a line turned left to right about its origin.
func Mirrored(l [][2]float64) [][2]float64 {
	out := make([][2]float64, len(l))
	for i, p := range l {
		out[i] = [2]float64{-p[0], p[1]}
	}
	return out
}
