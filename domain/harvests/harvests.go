// Package harvests is a figure for each year as FAO gives it, with the letter that says how it was come by.
package harvests

import (
	"cmp"
	"slices"
)

// Flag is the letter FAO gives a figure.
type Flag byte

// The letters there are.
const (
	Official  Flag = 'A'
	Estimated Flag = 'E'
	WorkedOut Flag = 'I' // by FAO
	Elsewhere Flag = 'X' // from another body
)

// Said is the flag in words.
func (f Flag) Said() string {
	switch f {
	case Official:
		return "official"
	case Estimated:
		return "estimated"
	case WorkedOut:
		return "worked out by FAO"
	case Elsewhere:
		return "from another body"
	}
	return ""
}

// Figure is one of a year.
type Figure struct {
	Value float64
	Flag  Flag
}

// Series are the figures of one kind by year. A year that is not there is not known. Flags has a
// letter for each.
type Series struct {
	Years  []int
	Values []float64
	Flags  string
}

// In is the figure of a year; false where it is not known.
func (s Series) In(year int) (Figure, bool) {
	i, there := slices.BinarySearch(s.Years, year)
	if !there {
		return Figure{}, false
	}
	return Figure{Value: s.Values[i], Flag: Flag(s.Flags[i])}, true
}

// Holds says that a series is whole: its years in order, a value and a known letter for each.
func (s Series) Holds() bool {
	return len(s.Years) == len(s.Values) && len(s.Years) == len(s.Flags) && slices.IsSortedFunc(s.Years, func(a, b int) int { return cmp.Compare(a, b) }) &&
		!slices.ContainsFunc([]byte(s.Flags), func(f byte) bool { return Flag(f).Said() == "" })
}
