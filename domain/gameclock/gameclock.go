// Package gameclock is the clocks of a game played at one tablet: how much time each seat has and what a
// move costs it. It never reads the time itself.
package gameclock

import (
	"fmt"
	"time"
)

// Kind is a way of counting time.
type Kind int

const (
	None      Kind = iota
	Move           // a limit for each move
	Total          // a total for each seat
	Increment      // a total to which each move adds
	Delay          // a total that gives back what a move took, up to a limit (Bronstein)
	Kinds          // the number of them
)

// Setting is a clock as a game is started with it: Base is the time for a move or in all, Extra what a move
// adds or is given back.
type Setting struct {
	Kind        Kind
	Base, Extra time.Duration
}

// Timed reports whether there is a clock at all.
func (s Setting) Timed() bool { return s.Kind != None }

// Adds reports whether Extra counts.
func (s Setting) Adds() bool { return s.Kind == Increment || s.Kind == Delay }

// Start is the time each of so many seats begins with; nil without a clock.
func (s Setting) Start(seats int) []time.Duration {
	if !s.Timed() {
		return nil
	}
	left := make([]time.Duration, seats)
	for i := range left {
		left[i] = s.Base
	}
	return left
}

// Spent is what a seat with left has after a move that took so long; out reports that its time ran out
// before the move was made.
func (s Setting) Spent(left, took time.Duration) (after time.Duration, out bool) {
	after = left - took
	if after <= 0 {
		return 0, true
	}
	switch s.Kind {
	case Move:
		return s.Base, false
	case Increment:
		return after + s.Extra, false
	case Delay:
		return after + min(took, s.Extra), false
	}
	return after, false
}

// Shown is a time as a clock shows it, a part of a second counted as a whole one.
func Shown(left time.Duration) string {
	const minute = 60
	s := int((left + time.Second - 1) / time.Second)
	return fmt.Sprintf("%d:%02d", s/minute, s%minute)
}

// Said is a time in words, such as "10 min" or "5 s".
func Said(d time.Duration) string {
	if d >= time.Minute && d%time.Minute == 0 {
		return fmt.Sprintf("%d min", d/time.Minute)
	}
	return fmt.Sprintf("%d s", d/time.Second)
}

// Step is the next of a ladder of times, up or down from the one at hand; the same one at its end.
func Step(ladder []time.Duration, from time.Duration, up bool) time.Duration {
	next := from
	for _, d := range ladder {
		if up && d > from {
			return d
		}
		if !up && d < from {
			next = d
		}
	}
	return next
}
