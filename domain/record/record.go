// Package record is what a reader writes down of their own: a tasting, a batch, a recipe. An Entry is of a
// sort that its app names, with what was written by hand, what was measured or chosen, a rating, the
// ingredients that went in and a log of temperatures. What the fields of each sort are is the app's to
// say. An entry is never changed in place: each change answers another.
package record

import (
	"maps"
	"slices"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
)

// MostRating is the best rating; 0 is none.
const MostRating = 5

// Entry is one thing written down.
type Entry struct {
	No     int
	Sort   string
	Day    dates.Date
	Rating int
	// Words are what was written by hand or typed, Facts what was measured, chosen or typed: both by the ID
	// of the field. What is not there was not written down.
	Words map[string]ink.Words
	Facts map[string]string
	// Marks are the words chosen from a list, in the order they were.
	Marks []string
	Lines []Ingredient
	Log   []Reading
	// Refs are the numbers of other entries, by what they are to this one.
	Refs map[string]int
	// Copied says that it came in from a copy beside one of the same name and day.
	Copied bool
}

// Reading is a temperature in °C so many minutes from the start.
type Reading struct{ Minute, Celsius float64 }

// Number, Numbered and On are what a journal asks of an entry.
func (e Entry) Number() int          { return e.No }
func (e Entry) Numbered(n int) Entry { e.No = n; return e }
func (e Entry) On() dates.Date       { return e.Day }

// put is a map with one more in it; without it where it is empty.
func put[V any](of map[string]V, id string, v V, empty bool) map[string]V {
	out := maps.Clone(of)
	if empty {
		delete(out, id)
		return out
	}
	if out == nil {
		out = map[string]V{}
	}
	out[id] = v
	return out
}

// Writing is e with words in a field, With with a fact and Linked with a reference. Nothing takes it out.
func (e Entry) Writing(id string, w ink.Words) Entry {
	e.Words = put(e.Words, id, w, w.Empty())
	return e
}

func (e Entry) With(id, fact string) Entry {
	e.Facts = put(e.Facts, id, fact, fact == "")
	return e
}

func (e Entry) Linked(id string, no int) Entry {
	e.Refs = put(e.Refs, id, no, no == 0)
	return e
}

// Marked is e with a word chosen, taken back where it was already.
func (e Entry) Marked(word string) Entry {
	if slices.Contains(e.Marks, word) {
		e.Marks = slices.DeleteFunc(slices.Clone(e.Marks), func(w string) bool { return w == word })
		return e
	}
	e.Marks = append(slices.Clip(e.Marks), word)
	return e
}

// Rated is e with a rating, 0 for none.
func (e Entry) Rated(n int) Entry { e.Rating = n; return e }

// Logged is e with a temperature, in place of the one of that minute if there is one; its log stays in the
// order of time.
func (e Entry) Logged(r Reading) Entry {
	e.Log = slices.DeleteFunc(slices.Clone(e.Log), func(o Reading) bool { return o.Minute == r.Minute })
	e.Log = append(e.Log, r)
	slices.SortFunc(e.Log, func(a, b Reading) int {
		if a.Minute < b.Minute {
			return -1
		}
		return 1
	})
	return e
}

// Blank says that nothing was entered beside its day.
func (e Entry) Blank() bool {
	return e.Rating == 0 && len(e.Words)+len(e.Facts)+len(e.Marks)+len(e.Lines)+len(e.Log) == 0
}

// Same says that two entries say the same, whatever their numbers and whichever others they point to.
func (e Entry) Same(o Entry) bool {
	return e.Sort == o.Sort && e.Day == o.Day && e.Rating == o.Rating &&
		maps.EqualFunc(e.Words, o.Words, ink.Words.Same) && maps.Equal(e.Facts, o.Facts) &&
		slices.Equal(e.Marks, o.Marks) && slices.Equal(e.Lines, o.Lines) && slices.Equal(e.Log, o.Log)
}

// Valid says that it could have been entered.
func (e Entry) Valid() bool {
	return e.No > 0 && e.Sort != "" && e.Rating >= 0 && e.Rating <= MostRating && e.Day.Year > 0
}
