package gameclock

import (
	"slices"
	"testing"
	"time"
)

const s = time.Second

var japanese = Setting{Kind: Periods, Base: 5 * time.Minute, Extra: 30 * s, Count: 5}

func TestAStretchOfMoves(t *testing.T) {
	t.Parallel()
	canadian := Setting{Kind: Stretches, Base: time.Minute, Extra: 300 * s, Count: 10}
	for name, c := range map[string]struct {
		left, took time.Duration
		made       int
		after      time.Duration
		now        int
		out        bool
	}{
		"within the total":      {360 * s, 59 * s, 0, 301 * s, 0, false},
		"out of the total":      {301 * s, 2 * s, 0, 299 * s, 1, false},
		"the ninth of them":     {300 * s, 100 * s, 8, 200 * s, 9, false},
		"the tenth in time":     {300 * s, 299 * s, 9, 300 * s, 0, false},
		"the tenth too late":    {300 * s, 300 * s, 9, 0, 9, true},
		"the first, in no time": {300 * s, 0, 0, 300 * s, 1, false},
	} {
		if after, now, out := canadian.Spent(c.left, c.took, c.made); after != c.after || now != c.now || out != c.out {
			t.Errorf("%s: %v with %d made, %v", name, after, now, out)
		}
	}
	if got := canadian.Start(1)[0]; got != 360*s {
		t.Errorf("it starts with %v", got)
	}
}

func TestThePartsOfATime(t *testing.T) {
	t.Parallel()
	canadian := Setting{Kind: Stretches, Base: time.Minute, Extra: 300 * s, Count: 10}
	for _, c := range []struct {
		set     Setting
		left    time.Duration
		shown   time.Duration
		periods int
	}{
		{Setting{Kind: Total, Base: s}, s, s, 0}, {japanese, 151 * s, s, 0}, {japanese, 150 * s, 30 * s, 5}, {japanese, 121 * s, s, 5},
		{japanese, 120 * s, 30 * s, 4}, {japanese, s, s, 1}, {japanese, 0, 0, 0}, {canadian, 301 * s, s, 0}, {canadian, 299 * s, 299 * s, 1},
	} {
		if shown, periods := c.set.Parts(c.left); shown != c.shown || periods != c.periods {
			t.Errorf("%v of %v shows %v in period %d", c.left, c.set.Kind, shown, periods)
		}
	}
}

func TestWhatAMoveCosts(t *testing.T) {
	t.Parallel()
	five := 5 * time.Minute
	for name, c := range map[string]struct {
		set               Setting
		left, took, after time.Duration
		out               bool
	}{
		"a total":                {Setting{Kind: Total, Base: five}, five, 8 * s, five - 8*s, false},
		"an increment":           {Setting{Kind: Increment, Base: five, Extra: 5 * s}, five, 8 * s, five - 3*s, false},
		"a delay not used up":    {Setting{Kind: Delay, Base: five, Extra: 10 * s}, five, 5 * s, five, false},
		"a delay used up":        {Setting{Kind: Delay, Base: five, Extra: 10 * s}, five, 15 * s, five - 5*s, false},
		"a limit for each move":  {Setting{Kind: Move, Base: 30 * s}, 30 * s, 29 * s, 30 * s, false},
		"a tenth of a second":    {Setting{Kind: Total, Base: five}, 3 * s, 2900 * time.Millisecond, 100 * time.Millisecond, false},
		"nothing left":           {Setting{Kind: Total, Base: five}, 3 * s, 3 * s, 0, true},
		"an increment too late":  {Setting{Kind: Increment, Base: five, Extra: 5 * s}, s, 2 * s, 0, true},
		"a delay does not save":  {Setting{Kind: Delay, Base: five, Extra: 10 * s}, s, 2 * s, 0, true},
		"a move over its limit ": {Setting{Kind: Move, Base: 30 * s}, 30 * s, 31 * s, 0, true},
		"free time not used up":  {Setting{Kind: Free, Base: five, Extra: 3 * s}, five, 2 * s, five, false},
		"free time used up":      {Setting{Kind: Free, Base: five, Extra: 3 * s}, five, 10 * s, five - 7*s, false},
		"free time does save":    {Setting{Kind: Free, Base: five, Extra: 3 * s}, s, 3 * s, s, false},
		"free time too late":     {Setting{Kind: Free, Base: five, Extra: 3 * s}, s, 4 * s, 0, true},
		"within the total":       {japanese, five + 150*s, 8 * s, five + 142*s, false},
		"into the periods":       {japanese, s + 150*s, 2 * s, 150 * s, false},
		"a period kept":          {japanese, 150 * s, 29900 * time.Millisecond, 150 * s, false},
		"a period used up":       {japanese, 150 * s, 30 * s, 120 * s, false},
		"two periods used up":    {japanese, 150 * s, 75 * s, 90 * s, false},
		"every period used up":   {japanese, 150 * s, 150 * s, 0, true},
	} {
		if after, _, out := c.set.Spent(c.left, c.took, 0); after != c.after || out != c.out {
			t.Errorf("%s: %v, %v, want %v, %v", name, after, out, c.after, c.out)
		}
	}
}

func TestWhatAClockStartsWith(t *testing.T) {
	t.Parallel()
	if got := (Setting{Kind: Total, Base: s}).Start(3); !slices.Equal(got, []time.Duration{s, s, s}) {
		t.Errorf("three seats start with %v", got)
	}
	if got := (Setting{Kind: Increment, Base: 300 * s, Extra: 3 * s, Ahead: true}).Start(1)[0]; got != 303*s {
		t.Errorf("with the first increment there it starts with %v", got)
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
