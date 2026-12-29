package sitting_test

import (
	"errors"
	"io"
	"log"
	"testing"
	"time"

	"remarkablepro-common/application/gamebook"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"
	"remarkablepro-common/testkit"
)

type game = played.Game[int]

var errDisk = errors.New("no room")

// rules have two seats move in turn; a move of "+" leaves the turn where it is.
var rules = sitting.Rules[int]{Turn: func(g game) (at int) {
	for _, m := range g.Moves {
		if m.Text != "+" {
			at = 1 - at
		}
	}
	return at
}}

type table struct {
	*sitting.Sitting[int]
	kept  *testkit.Games[int]
	clock *testkit.Clock
	book  *gamebook.Book[int]
}

func sits(t *testing.T, c gameclock.Setting, rated bool) table {
	t.Helper()
	return under(t, rules, c, rated)
}

func under(t *testing.T, rules sitting.Rules[int], c gameclock.Setting, rated bool) table {
	t.Helper()
	k, now := &testkit.Games[int]{}, testkit.NewClock()
	b := gamebook.Open[int](k, log.New(io.Discard, "", 0), "a", "b")
	s, err := sitting.Start(b, now.Now, rules, game{Start: played.Start[int]{Seats: []played.Seat{{Player: 1}, {Player: 2}}, Clock: c, Rated: rated}})
	if err != nil {
		t.Fatal(err)
	}
	return table{s, k, now, b}
}

func total(d time.Duration) gameclock.Setting {
	return gameclock.Setting{Kind: gameclock.Total, Base: d}
}

func good(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestAMoveIsPaidForAndSaved(t *testing.T) {
	t.Parallel()
	s := sits(t, gameclock.Setting{Kind: gameclock.Delay, Base: 5 * time.Minute, Extra: 10 * time.Second}, false)
	s.clock.Pass(12 * time.Second)
	if s.Left(0) != 5*time.Minute-12*time.Second || s.Left(1) != 5*time.Minute {
		t.Errorf("the clocks show %v and %v", s.Left(0), s.Left(1))
	}
	s.Stands(true) // a question is asked for a while
	s.clock.Pass(time.Hour)
	if s.Running() || s.Next() != 0 {
		t.Error("a clock that stands runs")
	}
	s.Stands(false)
	s.clock.Pass(3 * time.Second)
	good(t, s.Play("4", nil))
	if s.Left(0) != 5*time.Minute-5*time.Second || s.Turn() != 1 || len(s.kept.Kept[0].Moves) != 1 || !s.Running() {
		t.Errorf("after 15 seconds there are %v", s.Left(0))
	}
	s.kept.Err = errDisk
	if err := s.Play("5", nil); !errors.Is(err, errDisk) || len(s.Game().Moves) != 1 || !s.Running() {
		t.Errorf("a move that is not saved: %v", err)
	}
	s.kept.Err = nil
	good(t, s.Play("5", &played.End{Winner: 1}))
	if err := s.Play("6", nil); !errors.Is(err, sitting.ErrOver) || s.Running() || s.Left(0) != 5*time.Minute-5*time.Second {
		t.Errorf("after the end: %v", err)
	}
}

func TestTimeRunsOut(t *testing.T) {
	t.Parallel()
	s := sits(t, total(time.Minute), false)
	s.clock.Pass(time.Minute)
	if err := s.Play("4", nil); !errors.Is(err, sitting.ErrTime) {
		t.Errorf("a move at no time left: %v", err)
	}
	g := s.Game()
	if !g.Over() || *g.End != (played.End{Winner: 1, Reason: played.TimeUp}) || len(g.Moves) != 0 || g.Left[0] != 0 {
		t.Errorf("the game is %+v", g)
	}
	s = sits(t, total(20*time.Second), false)
	s.clock.Pass(20 * time.Second)
	if alone, err := s.Look(); alone || err != nil || !s.Game().Over() {
		t.Errorf("looked at: %v, %v, over %v", alone, err, s.Game().Over())
	}
	if alone, err := s.Look(); alone || err != nil {
		t.Errorf("once it is over: %v, %v", alone, err)
	}
}

func TestHowOftenAClockIsLookedAt(t *testing.T) {
	t.Parallel()
	s := sits(t, total(80*time.Second), false)
	for _, c := range []struct{ pass, next time.Duration }{{0, 10 * time.Second}, {12 * time.Second, 8 * time.Second}, {8 * time.Second, 5 * time.Second}, {57 * time.Second, 3 * time.Second}} {
		s.clock.Pass(c.pass)
		if s.Next() != c.next {
			t.Errorf("after %v more it is looked at in %v, want %v", c.pass, s.Next(), c.next)
		}
	}
	if sits(t, gameclock.Setting{}, false).Next() != 0 {
		t.Error("no clock is looked at")
	}
}

func TestNobodyThere(t *testing.T) {
	t.Parallel()
	s := sits(t, total(time.Hour), false)
	for range 29 {
		s.clock.Pass(10 * time.Second)
		if alone, err := s.Look(); alone || err != nil {
			t.Fatalf("too soon: %v, %v", alone, err)
		}
	}
	s.Touch()
	s.clock.Pass(10 * time.Second)
	if alone, _ := s.Look(); alone {
		t.Error("although touched")
	}
	s.clock.Pass(8 * time.Hour) // the tablet slept
	if alone, err := s.Look(); !alone || err != nil || !s.Game().Paused || s.Left(0) != time.Hour || s.Running() {
		t.Errorf("after a sleep: %v, %v, %v left", alone, err, s.Left(0))
	}
	good(t, s.Resume())
	for range 30 {
		s.clock.Pass(10 * time.Second)
		if alone, _ := s.Look(); alone {
			return
		}
	}
	t.Error("five minutes with no touch go by")
}

func TestPausedAndOpenedAgain(t *testing.T) {
	t.Parallel()
	s := sits(t, total(time.Minute), false)
	s.clock.Pass(10 * time.Second)
	good(t, s.Pause())
	s.clock.Pass(time.Hour)
	if s.Left(0) != 50*time.Second || !s.kept.Kept[0].Paused {
		t.Errorf("paused with %v", s.Left(0))
	}
	good(t, s.Resume())
	s.clock.Pass(10 * time.Second)
	again := sitting.Open(s.book, s.clock.Now, rules, s.kept.Kept[0])
	if !again.Game().Paused || again.Left(0) != 50*time.Second || again.Running() {
		t.Errorf("opened again with %v", again.Left(0))
	}
	if sitting.Open(s.book, s.clock.Now, rules, game{}).Game().Paused {
		t.Error("a game with no clock is paused")
	}
}

func TestTakingBackAndGivingUp(t *testing.T) {
	t.Parallel()
	s := sits(t, total(time.Minute), true)
	good(t, s.Play("4", nil))
	good(t, s.Play("5", nil))
	if err := s.Back(0); !errors.Is(err, sitting.ErrRated) {
		t.Errorf("taken back in a rated game: %v", err)
	}
	good(t, s.Casual())
	good(t, s.Back(1))
	if g := s.Game(); len(g.Moves) != 1 || g.Rated || s.Turn() != 1 {
		t.Errorf("taken back to %+v", g)
	}
	good(t, s.Resign(1))
	if g := s.Game(); *g.End != (played.End{Winner: 0, Reason: played.Resigned}) {
		t.Errorf("given up as %+v", *g.End)
	}
}

func TestAGameThatCannotBeKeptDoesNotStart(t *testing.T) {
	t.Parallel()
	k := &testkit.Games[int]{Err: errDisk}
	b := gamebook.Open[int](k, log.New(io.Discard, "", 0), "a", "b")
	if s, err := sitting.Start(b, testkit.NewClock().Now, rules, game{}); s != nil || !errors.Is(err, errDisk) {
		t.Errorf("it starts: %v", err)
	}
}

func TestATurnOfSeveralMoves(t *testing.T) {
	t.Parallel()
	s := sits(t, gameclock.Setting{Kind: gameclock.Free, Base: time.Minute, Extra: 12 * time.Second}, false)
	s.clock.Pass(8 * time.Second)
	good(t, s.Play("+", nil))
	if s.Turn() != 0 || s.Left(0) != time.Minute {
		t.Errorf("in the middle of a turn there are %v", s.Left(0))
	}
	s.clock.Pass(8 * time.Second)
	good(t, s.Play("a", nil))
	if s.Left(0) != 56*time.Second || s.Left(1) != time.Minute {
		t.Errorf("after the turn there are %v and %v", s.Left(0), s.Left(1))
	}
}

func TestAStretchIsCounted(t *testing.T) {
	t.Parallel()
	s := sits(t, gameclock.Setting{Kind: gameclock.Stretches, Extra: time.Minute, Count: 2}, false)
	for range 3 {
		s.clock.Pass(10 * time.Second)
		good(t, s.Play("a", nil))
	}
	if g := s.Game(); g.Left[0] != time.Minute || g.Made[0] != 0 || g.Left[1] != 50*time.Second || g.Made[1] != 1 {
		t.Errorf("left %v with %v made", g.Left, g.Made)
	}
	good(t, s.Back(2))
	if g := s.Game(); g.Made[0] != 1 || g.Left[0] != 50*time.Second {
		t.Errorf("taken back: left %v with %v made", g.Left, g.Made)
	}
}

func TestWhatComesOfTimeRunningOut(t *testing.T) {
	t.Parallel()
	of := rules
	var end *played.End
	of.Late = func(game, int) *played.End { return end }
	s := under(t, of, total(time.Second), false)
	good(t, s.Play("a", nil))
	s.clock.Pass(2 * time.Second)
	good(t, s.looks())
	if g := s.Game(); g.Over() || !g.Paused || s.Left(1) != 0 || s.Running() {
		t.Errorf("it stands as %+v", g)
	}
	good(t, s.Untimed())
	if g := s.Game(); g.Clock.Timed() || g.Left != nil || g.Moves[0].Left != nil || g.Paused {
		t.Errorf("without a clock: %+v", g)
	}
	end = &played.End{Winner: played.Nobody, Reason: played.TimeUp, How: "nobody can win"}
	s = under(t, of, total(time.Second), false)
	s.clock.Pass(2 * time.Second)
	good(t, s.looks())
	if g := s.Game(); !g.Over() || *g.End != *end {
		t.Errorf("it ends as %+v", g.End)
	}
}

// looks looks at the clock where it does not matter whether anyone is there.
func (s table) looks() error {
	_, err := s.Look()
	return err
}

func TestAnEndThatIsAgreed(t *testing.T) {
	t.Parallel()
	s := sits(t, total(time.Minute), false)
	good(t, s.Pause())
	good(t, s.Ends(played.End{Winner: played.Nobody, Reason: played.Agreed}))
	if g := s.Game(); !g.Over() || g.Paused {
		t.Errorf("the game is %+v", g)
	}
	if err := s.Resign(0); !errors.Is(err, sitting.ErrOver) {
		t.Errorf("given up once it is over: %v", err)
	}
}
