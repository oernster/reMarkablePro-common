package ink

// FirstLine are the strokes of the first line of some, in the order they were made. A row of a list has room for one
// line: all of a full box drawn that small could be read by nobody.
func FirstLine(of []Stroke) []Stroke {
	var line Box
	for i, s := range of {
		b := around(s)
		if !line.Empty() && startsNext(line, b) {
			return of[:i]
		}
		line = line.With(b)
	}
	return of
}

// startsNext says that a stroke is of the line after one: it stands under it or else the hand went back to the left
// for it and it stands in the lower part. A dot or a bar that is put to a letter afterwards does neither.
func startsNext(line, stroke Box) bool {
	const back, low = .5, .25 // shares of how wide the line is and how high
	middle := (stroke.Y0 + stroke.Y1) / 2
	return stroke.Y0 > line.Y1 || stroke.X1 < line.X1-back*(line.X1-line.X0) && middle > line.Y1-low*(line.Y1-line.Y0)
}

// around is the area of a stroke; a dot has one too.
func around(s Stroke) (out Box) {
	for _, p := range s.Points {
		w := max(p.W, 1) / 2
		out = out.With(Box{X0: p.X - w, Y0: p.Y - w, X1: p.X + w, Y1: p.Y + w})
	}
	return out
}
