package played

import (
	"slices"
	"testing"
	"time"

	"remarkablepro-common/domain/gameclock"
)

func pair(a, b Seat) Game[int] {
	return Game[int]{Start: Start[int]{Seats: []Seat{a, b}, Rated: true, Clock: gameclock.Setting{Kind: gameclock.Total, Base: time.Minute}}, Left: []time.Duration{time.Minute, time.Minute}}
}

func TestMovesAreKeptWithTheTimeThen(t *testing.T) {
	t.Parallel()
	g := pair(Seat{Player: 1}, Seat{Player: 2})
	one := g.With("a")
	one.Left[0] = time.Second
	two := one.With("b")
	if !slices.Equal(two.Texts(), []string{"a", "b"}) || len(one.Moves) != 1 || len(g.Moves) != 0 {
		t.Fatalf("moves are %v, then %v", one.Moves, two.Moves)
	}
	two.End = &End{Winner: 1}
	back := two.First(1)
	if back.Over() || !two.Over() || !slices.Equal(back.Texts(), []string{"a"}) || back.Left[0] != time.Minute {
		t.Errorf("one move back: %+v", back)
	}
	if again := back.With("c"); two.Moves[1].Text != "b" || again.Moves[1].Text != "c" {
		t.Error("another move changed the game it was taken from")
	}
	if none := two.First(0); len(none.Moves) != 0 || none.Left[1] != time.Minute {
		t.Errorf("from the start: %+v", none)
	}
}

func TestWhatCountsTowardsRatings(t *testing.T) {
	t.Parallel()
	for name, c := range map[string]struct {
		a, b   Seat
		change func(*Game[int])
		counts bool
	}{
		"two names":        {Seat{Player: 1}, Seat{Player: 2}, func(*Game[int]) {}, true},
		"one name twice":   {Seat{Player: 1}, Seat{Player: 1}, func(*Game[int]) {}, false},
		"a guest":          {Seat{Player: 1}, Seat{Who: Guest}, func(*Game[int]) {}, false},
		"the computer":     {Seat{Who: Machine}, Seat{Player: 2}, func(*Game[int]) {}, false},
		"a casual game":    {Seat{Player: 1}, Seat{Player: 2}, func(g *Game[int]) { g.Rated = false }, false},
		"one that goes on": {Seat{Player: 1}, Seat{Player: 2}, func(g *Game[int]) { g.End = nil }, false},
	} {
		g := pair(c.a, c.b)
		g.End = &End{}
		c.change(&g)
		if g.Counts() != c.counts {
			t.Errorf("%s: counts is %v", name, g.Counts())
		}
	}
}

func TestWhoSits(t *testing.T) {
	t.Parallel()
	g := pair(Seat{Player: 1}, Seat{Who: Machine, Player: 2})
	if !g.Has(1) || g.Has(2) || g.People() != 1 {
		t.Errorf("seats are read as %v, %v, %d", g.Has(1), g.Has(2), g.People())
	}
}
