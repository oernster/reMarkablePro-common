// Package dials is what the reader of a laboratory sets: quantities with limits, each counted in whole
// steps of its smallest.
package dials

import (
	"maps"
	"math"
)

// Dial is a quantity the reader sets, in whole steps of its smallest: the least and the most it may be,
// what it is at the first start and how many of the steps make one of its unit. Taps say how far one tap
// goes, finer for the small: each up to which setting, then how far.
type Dial struct {
	Least, First, Most int
	Per                float64
	Taps               [][2]int
}

// To is the nearest setting to v that the dial has: past a limit it is the limit.
func (d Dial) To(v int) int { return min(max(v, d.Least), d.Most) }

// Has says that v is within the limits.
func (d Dial) Has(v int) bool { return d.To(v) == v }

// In is a setting in its unit; Of the setting nearest to so much of the unit, whatever the limits.
func (d Dial) In(v int) float64 { return float64(v) / d.Per }
func (d Dial) Of(v float64) int { return int(math.Round(v * d.Per)) }

// Rack is the dials of a laboratory by their names.
type Rack map[string]Dial

// Set is how the dials of a rack stand, by their names. One that is not in it stands as at the first
// start.
type Set map[string]int

// At is how the dial of a name stands in s; the first where s has none or one past a limit.
func (r Rack) At(s Set, name string) int {
	d := r[name]
	if v, set := s[name]; set && d.Has(v) {
		return v
	}
	return d.First
}

// In is At in the unit of the dial.
func (r Rack) In(s Set, name string) float64 { return r[name].In(r.At(s, name)) }

// With is s with a dial at v, held to its limits; s stays as it was.
func (r Rack) With(s Set, name string, v int) Set {
	next := maps.Clone(s)
	if next == nil {
		next = Set{}
	}
	next[name] = r[name].To(v)
	return next
}

// Without is s with some dials as at the first start; s stays as it was.
func (s Set) Without(names ...string) Set {
	next := maps.Clone(s)
	for _, n := range names {
		delete(next, n)
	}
	return next
}

// Mended is s with nothing in it that the rack has no dial for.
func (r Rack) Mended(s Set) Set {
	next := Set{}
	for name, v := range s {
		if d, has := r[name]; has && d.Has(v) {
			next[name] = v
		}
	}
	return next
}
