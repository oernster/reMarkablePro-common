package gameclock

import (
	"slices"
	"testing"
	"time"
)

const s = time.Second

func TestWhatAMoveCosts(t *testing.T) {
	t.Parallel()
	five := 5 * time.Minute
	for name, c := range map[string]struct {
		set               Setting
		left, took, after time.Duration
		out               bool
	}{
		"a total":                {Setting{Kind: Total, Base: five}, five, 8 * s, five - 8*s, false},
		"an increment":           {Setting{Increment, five, 5 * s}, five, 8 * s, five - 3*s, false},
		"a delay not used up":    {Setting{Delay, five, 10 * s}, five, 5 * s, five, false},
		"a delay used up":        {Setting{Delay, five, 10 * s}, five, 15 * s, five - 5*s, false},
		"a limit for each move":  {Setting{Kind: Move, Base: 30 * s}, 30 * s, 29 * s, 30 * s, false},
		"a tenth of a second":    {Setting{Kind: Total, Base: five}, 3 * s, 2900 * time.Millisecond, 100 * time.Millisecond, false},
		"nothing left":           {Setting{Kind: Total, Base: five}, 3 * s, 3 * s, 0, true},
		"an increment too late":  {Setting{Increment, five, 5 * s}, s, 2 * s, 0, true},
		"a delay does not save":  {Setting{Delay, five, 10 * s}, s, 2 * s, 0, true},
		"a move over its limit ": {Setting{Kind: Move, Base: 30 * s}, 30 * s, 31 * s, 0, true},
	} {
		if after, out := c.set.Spent(c.left, c.took); after != c.after || out != c.out {
			t.Errorf("%s: %v, %v, want %v, %v", name, after, out, c.after, c.out)
		}
	}
}

func TestWhatAClockStartsWith(t *testing.T) {
	t.Parallel()
	if got := (Setting{Kind: Total, Base: s}).Start(3); !slices.Equal(got, []time.Duration{s, s, s}) {
		t.Errorf("three seats start with %v", got)
	}
	none := Setting{}
	if none.Start(2) != nil || none.Timed() || none.Adds() {
		t.Error("a game with no clock has one")
	}
	if !(Setting{Kind: Delay}).Adds() || !(Setting{Kind: Increment}).Adds() || (Setting{Kind: Total}).Adds() {
		t.Error("what a move adds counts in the wrong kinds")
	}
}

func TestHowTimesAreShown(t *testing.T) {
	t.Parallel()
	for d, want := range map[time.Duration]string{0: "0:00", 1: "0:01", 59*s + 1: "1:00", 200 * s: "3:20", 90 * time.Minute: "90:00"} {
		if got := Shown(d); got != want {
			t.Errorf("%v shows %s, want %s", d, got, want)
		}
	}
	for d, want := range map[time.Duration]string{5 * s: "5 s", 90 * s: "90 s", 10 * time.Minute: "10 min"} {
		if got := Said(d); got != want {
			t.Errorf("%v is said %s, want %s", d, got, want)
		}
	}
}

func TestStepsOfALadder(t *testing.T) {
	t.Parallel()
	ladder := []time.Duration{s, 5 * s, 10 * s}
	for _, c := range []struct {
		from time.Duration
		up   bool
		want time.Duration
	}{{s, true, 5 * s}, {10 * s, true, 10 * s}, {10 * s, false, 5 * s}, {s, false, s}, {7 * s, false, 5 * s}, {7 * s, true, 10 * s}} {
		if got := Step(ladder, c.from, c.up); got != c.want {
			t.Errorf("from %v, up %v: %v, want %v", c.from, c.up, got, c.want)
		}
	}
}
