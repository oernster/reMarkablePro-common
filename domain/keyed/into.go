package keyed

import "slices"

// Into is a few IDs with one more in a place among them: in the stead of the one there, else
// after the last. Where there are most of them already the first gives way. One that is among
// them stays where it is.
func Into(of []string, id string, place, most int) []string {
	of = slices.Clone(of)
	switch {
	case slices.Contains(of, id):
		return of
	case place >= 0 && place < len(of):
		of[place] = id
		return of
	case len(of) >= most:
		of = of[1:]
	}
	return append(of, id)
}
