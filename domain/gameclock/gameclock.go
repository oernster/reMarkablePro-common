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
	Free           // a total that a move only begins to use once Extra has gone by
	Periods        // a total, then Count periods of Extra; a move takes the whole ones it used up (Japanese)
	Stretches      // a total, then Extra for each Count moves (Canadian)
	Kinds          // the number of them
)

// Setting is a clock as a game is started with it: Base is the time for a move or in all, Extra what a move
// adds or is given back, else how long a period is.
type Setting struct {
	Kind        Kind
	Base, Extra time.Duration
	Count       int `json:",omitempty"`
	// Ahead has an increment there before each move, the first with it.
	Ahead bool `json:",omitempty"`
}

// Timed reports whether there is a clock at all.
func (s Setting) Timed() bool { return s.Kind != None }

// Adds reports whether Extra counts.
func (s Setting) Adds() bool { return s.Timed() && s.Kind != Move && s.Kind != Total }

// Start is the time each of so many seats begins with; nil without a clock.
func (s Setting) Start(seats int) []time.Duration {
	if !s.Timed() {
		return nil
	}
	left := make([]time.Duration, seats)
	for i := range left {
		left[i] = s.Base + s.over()
		if s.Ahead {
			left[i] += s.Extra
		}
	}
	return left
}

// over is the time there is after the total, all of it together.
func (s Setting) over() time.Duration {
	switch s.Kind {
	case Periods:
		return time.Duration(s.Count) * s.Extra
	case Stretches:
		return s.Extra
	}
	return 0
}

// Now is what a seat with left has once it has used so much of its turn.
func (s Setting) Now(left, took time.Duration) time.Duration {
	if s.Kind == Free {
		took = max(0, took-s.Extra)
	}
	return max(0, left-took)
}

// Spent is what a seat with left has after a move that took so long; out reports that its time ran out
// before the move was made. made are the moves of the stretch it is in, which only Stretches counts.
func (s Setting) Spent(left, took time.Duration, made int) (after time.Duration, now int, out bool) {
	after = s.Now(left, took)
	if after == 0 {
		return 0, made, true
	}
	switch s.Kind {
	case Move:
		return s.Base, 0, false
	case Increment:
		return after + s.Extra, 0, false
	case Delay:
		return after + min(took, s.Extra), 0, false
	case Periods:
		if after < s.over() { // the period it is in comes back whole
			after = (after + s.Extra - 1) / s.Extra * s.Extra
		}
	case Stretches:
		if left > s.Extra && after >= s.Extra {
			return after, 0, false
		}
		if made++; made >= s.Count {
			return s.Extra, 0, false
		}
		return after, made, false
	}
	return after, 0, false
}

// Parts is a time as a clock with periods shows it: what is left of the total, else of the period that runs with
// how many there are, that one included.
func (s Setting) Parts(left time.Duration) (shown time.Duration, periods int) {
	over := s.over()
	if left > over || over == 0 {
		return left - over, 0
	}
	n := int((left + s.Extra - 1) / s.Extra)
	return left - time.Duration(max(0, n-1))*s.Extra, n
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
