package record

import (
	"strconv"
	"strings"

	"remarkablepro-common/domain/ink"
)

// Kind is how a field is entered.
type Kind int

const (
	// Written is by hand in a box or typed there.
	Written Kind = iota
	// Short is typed, Figure a number, Choice one of Names and Day the day of the entry.
	Short
	Figure
	Choice
	Day
)

// dayAs is how a day is written.
const dayAs = "2 January 2006"

// Field is a thing an entry of some sort may say. Unit follows its figure, with a space before it where one
// goes there; Least and Most are its limits.
type Field struct {
	ID, Name    string
	Kind        Kind
	Unit        string
	Least, Most float64
	Names       []string
	// Outcome says that it tells how something came out, so that a batch made again starts without it.
	Outcome bool
}

// Of is what an entry says in the field: words by hand only for one that is Written. Both are empty where it
// was not written down.
func (f Field) Of(e Entry) ink.Words {
	switch f.Kind {
	case Written:
		return e.Words[f.ID]
	case Day:
		return ink.Words{Typed: Said(e)}
	}
	return ink.Words{Typed: f.Said(e.Facts[f.ID])}
}

// Said is the day of an entry in words.
func Said(e Entry) string { return e.Day.Format(dayAs) }

// Said is what was entered with the unit behind it; one of a thing has no s.
func (f Field) Said(entered string) string {
	if entered == "" || f.Kind != Figure {
		return entered
	}
	unit := f.Unit
	if entered == "1" {
		unit = strings.TrimSuffix(unit, "s")
	}
	return entered + unit
}

// Takes is a figure as it is kept, without a point or a nought that says nothing; false for one that is no
// number or past the limits.
func (f Field) Takes(typed string) (string, bool) {
	v, known := Known(typed)
	if !known || v < f.Least || v > f.Most {
		return "", false
	}
	return strconv.FormatFloat(v, 'f', -1, 64), true
}

// Again is an entry of the same with nothing of how it came out: what the fields say that are no Outcome,
// what went in and the marks left behind.
func Again(e Entry, fields []Field) Entry {
	out := Entry{Sort: e.Sort, Day: e.Day, Lines: e.Lines, Refs: e.Refs}
	for _, f := range fields {
		if !f.Outcome {
			out = out.Writing(f.ID, e.Words[f.ID]).With(f.ID, e.Facts[f.ID])
		}
	}
	return out
}

// Differs are the fields in which two entries do not say the same, by what they say: handwriting that is
// not the same strokes differs.
func Differs(a, b Entry, fields []Field) (out []Field) {
	for _, f := range fields {
		if !f.Of(a).Same(f.Of(b)) {
			out = append(out, f)
		}
	}
	return out
}
