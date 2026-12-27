package dates

import "slices"

// Span is a part of a line of time that keeps one pace: the years it goes from and to, how many
// of them are a step and its share of the line in hundredths.
type Span struct{ From, To, Step, Share int }

// Pace is a line of time from end to end, each part going on from the one before: more room to a
// year the more is told of it.
type Pace []Span

// allOfIt is a whole line in hundredths.
const allOfIt = 100

// Holding is p with its ends moved on by whole steps until every one of some years is on it.
func (p Pace) Holding(years []int) Pace {
	if len(p) == 0 {
		return nil
	}
	out := slices.Clone(p)
	first, last := &out[0], &out[len(out)-1]
	for _, y := range years {
		for y < first.From {
			first.From -= first.Step
		}
		for y > last.To {
			last.To += last.Step
		}
	}
	return out
}

// At is how far along the line a year stands, from 0 to 1: its end for one past it.
func (p Pace) At(year int) float64 {
	over := 0.0
	for _, s := range p {
		if year <= s.To {
			return (over + float64(s.Share)*float64(year-s.From)/float64(s.To-s.From)) / allOfIt
		}
		over += float64(s.Share)
	}
	return over / allOfIt
}
