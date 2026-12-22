// Package choice is a list of things a reader turns on and off, such as a
// newspaper's sources or an encyclopaedia's categories. The choice is kept as
// the names turned off, so a name new to the list starts on. At least one
// stays on.
package choice

import "slices"

// Usable is a saved choice as far as it can be used: a name the list no
// longer holds is dropped; a choice turning off every name is dropped whole,
// all of them then on. ignored is what was dropped.
func Usable(names, saved []string) (off, ignored []string) {
	for _, s := range saved {
		if slices.Contains(names, s) && !slices.Contains(off, s) {
			off = append(off, s)
		} else {
			ignored = append(ignored, s)
		}
	}
	if len(names) > 0 && len(off) == len(names) {
		return nil, saved
	}
	return inOrder(names, off), ignored
}

// Toggle turns name on when it is off, else off. Turning off the last one on
// is refused and off answered unchanged.
func Toggle(names, off []string, name string) (next []string, refused bool) {
	if slices.Contains(off, name) {
		return inOrder(names, slices.DeleteFunc(slices.Clone(off), func(s string) bool { return s == name })), false
	}
	if len(names)-len(off) <= 1 {
		return off, true
	}
	return inOrder(names, append(slices.Clone(off), name)), false
}

// On reports, for each of names, whether it is on.
func On(names, off []string) []bool {
	out := make([]bool, len(names))
	for i, n := range names {
		out[i] = !slices.Contains(off, n)
	}
	return out
}

// inOrder is set in the order of names, so the saved choice reads the way
// the screen lists it.
func inOrder(names, set []string) []string {
	var out []string
	for _, n := range names {
		if slices.Contains(set, n) {
			out = append(out, n)
		}
	}
	return out
}
