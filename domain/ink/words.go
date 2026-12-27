package ink

// Words are what is in a box a few words go in: typed or written by hand in the
// units of the box, never both.
type Words struct {
	Typed   string
	Strokes []Stroke
}

// Empty reports whether nothing is there.
func (w Words) Empty() bool { return w.Typed == "" && len(w.Strokes) == 0 }

// Typing is w with words typed in place of anything written. Nothing typed leaves
// what was written.
func (w Words) Typing(words string) Words {
	if words != "" {
		w.Strokes = nil
	}
	w.Typed = words
	return w
}

// Written is w written by hand, in place of anything typed once there is ink.
func (w Words) Written(strokes []Stroke) Words {
	if len(strokes) > 0 {
		w.Typed = ""
	}
	w.Strokes = strokes
	return w
}
