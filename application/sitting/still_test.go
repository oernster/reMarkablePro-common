package sitting_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/application/gamebook"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/played"
)

// While the rules say that the clocks stand nobody is charged for what is done and none runs.
func TestAStretchWithoutAClock(t *testing.T) {
	t.Parallel()
	still := rules
	still.Still = func(g game) bool { return len(g.Moves) > 0 && g.Moves[len(g.Moves)-1].Text == "count" }
	s := under(t, still, total(time.Minute), false)
	s.clock.Pass(10 * time.Second)
	good(t, s.Play("count", nil))
	if s.Running() || s.Left(0) != 50*time.Second {
		t.Errorf("it runs, with %v left", s.Left(0))
	}
	s.clock.Pass(time.Hour)
	good(t, s.Play("on", nil))
	if !s.Running() || s.Left(1) != time.Minute {
		t.Errorf("an hour of counting left %v", s.Left(1))
	}
}

// What is gone back from stays in the game, whose clocks are what they were.
func TestGoingBackByAMove(t *testing.T) {
	t.Parallel()
	s := sits(t, total(time.Minute), false)
	for range 3 {
		s.clock.Pass(10 * time.Second)
		good(t, s.Play("a", nil))
	}
	good(t, s.Returns(1, "back"))
	if got := s.Game(); !slices.Equal(got.Texts(), []string{"a", "a", "a", "back"}) || got.Left[0] != 50*time.Second || got.Left[1] != time.Minute {
		t.Errorf("%+v", got)
	}
	if err := sits(t, total(time.Minute), true).Returns(0, "back"); !errors.Is(err, sitting.ErrRated) {
		t.Error(err)
	}
}

// An offer beside the last move changes its words alone: the clock of the other side goes on.
func TestOtherWordsForTheLastMove(t *testing.T) {
	t.Parallel()
	s := sits(t, total(time.Minute), true)
	if err := s.Amend("a="); !errors.Is(err, sitting.ErrOver) {
		t.Error(err)
	}
	good(t, s.Play("a", nil))
	s.clock.Pass(10 * time.Second)
	good(t, s.Amend("a="))
	s.clock.Pass(10 * time.Second)
	if got := s.Game(); !slices.Equal(got.Texts(), []string{"a="}) || s.Left(1) != 40*time.Second || !s.Running() {
		t.Errorf("%v left of %+v", s.Left(1), got)
	}
}

// Only an end that was left open can be settled by the two; it then stands.
func TestAnEndLeftOpenIsSettled(t *testing.T) {
	t.Parallel()
	s := sits(t, total(time.Minute), true)
	draw := played.End{Winner: played.Nobody, Reason: played.Agreed}
	if err := s.Settle(draw); !errors.Is(err, gamebook.ErrFinished) {
		t.Error(err)
	}
	good(t, s.Ends(played.End{Winner: 1, Reason: played.TimeUp, Void: true}))
	good(t, s.Settle(draw))
	if got := s.Game(); *got.End != draw || *s.kept.Kept[0].End != draw {
		t.Errorf("%+v", got.End)
	}
	if err := s.Settle(played.End{Winner: 1}); !errors.Is(err, gamebook.ErrFinished) {
		t.Error(err)
	}
}
