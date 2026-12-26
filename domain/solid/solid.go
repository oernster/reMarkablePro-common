// Package solid is where the atoms of a crystal, a sheet or a molecule are and
// what is drawn of them: the cell that repeats, by the edges, angles and places
// its source gives, the atoms laid out and which of them are joined. What a
// cell weighs and how many neighbours an atom has follow from the same places.
package solid

import "math"

// Point is a place in picometres.
type Point [3]float64

// Apart is how far two places are from each other.
func Apart(p, q Point) float64 {
	return math.Hypot(math.Hypot(p[0]-q[0], p[1]-q[1]), p[2]-q[2])
}

// Atom is one of a cell, at parts of its three edges. Part is how much of its
// place it fills, as its source gives it, where that is not all of it; nothing
// says all.
type Atom struct {
	Element string
	At      [3]float64
	Part    float64 `json:",omitempty"`
}

// Fills is how much of its place an atom fills: 1 for all of it.
func (a Atom) Fills() float64 {
	if a.Part == 0 {
		return 1
	}
	return a.Part
}

// Ball is an atom drawn.
type Ball struct {
	Element string
	At      Point
}

// Model is what is drawn of a structure: its atoms, the edges of the cells and
// which atoms are joined, by their places among the balls. Orders are how many
// times each pair is, of a molecule alone.
type Model struct {
	Balls  []Ball
	Edges  [][2]Point
	Joins  [][2]int
	Orders []int
}

const (
	// tiny is how far a place may be off by rounding, in parts of an edge or in
	// picometres.
	tiny = 1e-6
	// hardly is how much farther than the nearest a neighbour may be.
	hardly = 1.15
)

// joined are the pairs of balls that meet a rule.
func joined(balls []Ball, rule func(a, b Ball) bool) (out [][2]int) {
	for i, a := range balls {
		for j, b := range balls[:i] {
			if rule(a, b) {
				out = append(out, [2]int{j, i})
			}
		}
	}
	return out
}

// neighbours are the pairs hardly farther apart than the nearest two.
func neighbours(balls []Ball) [][2]int {
	nearest := math.Inf(1)
	for i, a := range balls {
		for _, b := range balls[:i] {
			nearest = min(nearest, Apart(a.At, b.At))
		}
	}
	return joined(balls, func(a, b Ball) bool { return Apart(a.At, b.At) <= nearest*hardly })
}
