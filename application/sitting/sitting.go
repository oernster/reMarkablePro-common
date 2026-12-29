// Package sitting is a game of two seats being played: its clocks, taking back, giving up and that whatever
// is done is saved before it is shown. The rules of the game are its app's.
package sitting

import (
	"errors"
	"time"

	"remarkablepro-common/application/gamebook"
	"remarkablepro-common/domain/played"
)

// How a running clock is watched.
const (
	// Pace is how often it is shown again, Hurry how often once less than Little is left.
	Pace   = 10 * time.Second
	Hurry  = 5 * time.Second
	Little = time.Minute
	// Alone is how long nobody touches the tablet before the game pauses.
	Alone = 5 * time.Minute
	// slept is longer than between two looks at a clock: the tablet was asleep.
	slept = 3 * Pace
)

// Why a game did not go on.
var (
	ErrOver  = errors.New("the game is over")
	ErrTime  = errors.New("time ran out before the move")
	ErrRated = errors.New("a rated game is played without help")
)

// Sitting is a game that is open. Only the run loop uses it.
type Sitting[O any] struct {
	book *gamebook.Book[O]
	now  func() time.Time
	turn func(played.Game[O]) int
	game played.Game[O]

	// since is when the clock last started, the zero time while it stands; looked is when it was last looked
	// at, touched when the tablet was last touched.
	since, looked, touched time.Time
}

// Start begins a game that has what was chosen for it alone; Open goes on with one. turn says whose move it
// is. A game with a clock that was left is opened paused.
func Start[O any](book *gamebook.Book[O], now func() time.Time, turn func(played.Game[O]) int, g played.Game[O]) (*Sitting[O], error) {
	g.Left = g.Clock.Start(len(g.Seats))
	g, err := book.Save(g)
	if err != nil {
		return nil, err
	}
	of := &Sitting[O]{book: book, now: now, turn: turn, game: g}
	of.run()
	return of, nil
}

func Open[O any](book *gamebook.Book[O], now func() time.Time, turn func(played.Game[O]) int, g played.Game[O]) *Sitting[O] {
	g.Paused = g.Clock.Timed() && !g.Over()
	return &Sitting[O]{book: book, now: now, turn: turn, game: g}
}

// Game is the game as it was last saved.
func (s *Sitting[O]) Game() played.Game[O] { return s.game }

// Turn is the seat whose move it is.
func (s *Sitting[O]) Turn() int { return s.turn(s.game) }

// run starts the clock and stand stops it, what was used so far being counted.
func (s *Sitting[O]) run() {
	if s.game.Clock.Timed() && !s.game.Paused && !s.game.Over() {
		s.since = s.now()
		s.looked, s.touched = s.since, s.since
	}
}

func (s *Sitting[O]) stand() {
	s.game.Spent = s.spent()
	s.since = time.Time{}
}

// spent is what the seat to move has used of this turn.
func (s *Sitting[O]) spent() time.Duration {
	if s.since.IsZero() {
		return s.game.Spent
	}
	return s.game.Spent + s.now().Sub(s.since)
}

// Stands stops the clock for a question to be answered, else lets it go on.
func (s *Sitting[O]) Stands(on bool) {
	if s.stand(); !on {
		s.run()
	}
}

// Running reports whether a clock runs.
func (s *Sitting[O]) Running() bool { return !s.since.IsZero() }

// Left is the time a seat has now.
func (s *Sitting[O]) Left(seat int) time.Duration {
	left := s.game.Left[seat]
	if !s.game.Over() && seat == s.Turn() {
		left = max(0, left-s.spent())
	}
	return left
}

// becomes saves a game in place of the one open and starts its clock; one not saved leaves all as it was.
func (s *Sitting[O]) becomes(g played.Game[O]) error {
	kept, err := s.book.Save(g)
	if err != nil {
		return err
	}
	s.game, s.since = kept, time.Time{}
	s.run()
	return nil
}

// Play makes a move, which ends the game where end is not nil. A move after time ran out ends it otherwise.
func (s *Sitting[O]) Play(text string, end *played.End) error {
	if s.game.Over() {
		return ErrOver
	}
	g, seat := s.game, s.Turn()
	if g.Clock.Timed() {
		left, out := g.Clock.Spent(g.Left[seat], s.spent())
		if out {
			return errors.Join(ErrTime, s.timeUp())
		}
		g.Left = append([]time.Duration(nil), g.Left...)
		g.Left[seat] = left
	}
	g = g.With(text)
	g.End = end
	return s.becomes(g)
}

func (s *Sitting[O]) timeUp() error {
	g, seat := s.game, s.Turn()
	g.Left = append([]time.Duration(nil), g.Left...)
	g.Left[seat], g.Spent = 0, 0
	return s.ends(g, seat, played.TimeUp)
}

// ends saves g as lost by a seat.
func (s *Sitting[O]) ends(g played.Game[O], loser int, why played.Reason) error {
	g.End = &played.End{Winner: 1 - loser, Reason: why}
	return s.becomes(g)
}

// Resign gives the game up for a seat.
func (s *Sitting[O]) Resign(seat int) error { return s.ends(s.game, seat, played.Resigned) }

// Back takes back all but so many moves, with the time there was then.
func (s *Sitting[O]) Back(moves int) error {
	if s.game.Rated {
		return ErrRated
	}
	return s.becomes(s.game.First(moves))
}

// Casual makes the game one that changes no ratings, which cannot be undone.
func (s *Sitting[O]) Casual() error {
	g := s.game
	g.Rated, g.Spent = false, s.spent()
	return s.becomes(g)
}

// Pause stops the game and saves the time used; Resume goes on with it.
func (s *Sitting[O]) Pause() error {
	g := s.game
	g.Paused, g.Spent = true, s.spent()
	return s.becomes(g)
}

func (s *Sitting[O]) Resume() error {
	g := s.game
	g.Paused = false
	return s.becomes(g)
}

// Touch says that someone is there.
func (s *Sitting[O]) Touch() { s.touched = s.now() }

// Next is how long until the clock is looked at again; 0 while none runs.
func (s *Sitting[O]) Next() time.Duration {
	if !s.Running() {
		return 0
	}
	left := s.Left(s.Turn())
	wait := Pace
	if left <= Little {
		wait = Hurry
	}
	return max(time.Millisecond, min(wait, left))
}

// Look looks at the clock: time that ran out ends the game; with nobody there or the tablet asleep since the
// last look it pauses with the time last saved, which alone answers.
func (s *Sitting[O]) Look() (alone bool, err error) {
	if !s.Running() {
		return false, nil
	}
	now := s.now()
	away := now.Sub(s.looked) > slept || now.Sub(s.touched) >= Alone
	s.looked = now
	if away {
		g := s.game
		g.Paused = true
		return true, s.becomes(g)
	}
	if s.Left(s.Turn()) == 0 {
		return false, s.timeUp()
	}
	return false, nil
}
