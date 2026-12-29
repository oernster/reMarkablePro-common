// Package sitting is a game being played: its clocks, taking back, giving up and that whatever is done is saved
// before it is shown. The rules of the game are its app's.
package sitting

import (
	"errors"
	"slices"
	"time"

	"remarkablepro-common/application/gamebook"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"
)

// Watch is how a running clock is watched: Pace is how often it is shown again, Hurry how often once less than
// Little is left.
type Watch struct{ Pace, Hurry, Little time.Duration }

// Usual is how it is watched where a game asks for nothing else.
var Usual = Watch{Pace: 10 * time.Second, Hurry: 5 * time.Second, Little: time.Minute}

const (
	// Alone is how long nobody touches the tablet before the game pauses.
	Alone = 5 * time.Minute
	// slept is how much longer than Pace there is between two looks at a clock where the tablet was asleep.
	slept = 20 * time.Second
)

// Why a game did not go on.
var (
	ErrOver  = errors.New("the game is over")
	ErrTime  = errors.New("time ran out before the move")
	ErrRated = errors.New("a rated game is played without help")
)

// Rules are what a sitting has to know of a game: whose move it is with how its clock is watched. Late is what
// comes of it that a seat's time ran out: the end of the game, else nil for one that stands with no time left until
// Untimed or an end is asked for. Without Late the other of two seats wins.
type Rules[O any] struct {
	Turn func(played.Game[O]) int
	Late func(g played.Game[O], seat int) *played.End
	// Still reports that no clock runs as a game is: what is done then costs no time and adds none. Nil for never.
	Still func(played.Game[O]) bool
	Watch Watch
}

// Sitting is a game that is open. Only the run loop uses it.
type Sitting[O any] struct {
	book  *gamebook.Book[O]
	now   func() time.Time
	rules Rules[O]
	game  played.Game[O]

	// since is when the clock last started, the zero time while it stands; looked is when it was last looked
	// at, touched when the tablet was last touched.
	since, looked, touched time.Time
}

func sit[O any](book *gamebook.Book[O], now func() time.Time, rules Rules[O], g played.Game[O]) *Sitting[O] {
	if rules.Watch == (Watch{}) {
		rules.Watch = Usual
	}
	return &Sitting[O]{book: book, now: now, rules: rules, game: g}
}

// Start begins a game that has what was chosen for it alone; Open goes on with one. A game with a clock that was
// left is opened paused.
func Start[O any](book *gamebook.Book[O], now func() time.Time, rules Rules[O], g played.Game[O]) (*Sitting[O], error) {
	g.Left = g.Clock.Start(len(g.Seats))
	g, err := book.Save(g)
	if err != nil {
		return nil, err
	}
	of := sit(book, now, rules, g)
	of.run()
	return of, nil
}

func Open[O any](book *gamebook.Book[O], now func() time.Time, rules Rules[O], g played.Game[O]) *Sitting[O] {
	g.Paused = g.Clock.Timed() && !g.Over()
	return sit(book, now, rules, g)
}

// Game is the game as it was last saved.
func (s *Sitting[O]) Game() played.Game[O] { return s.game }

// Turn is the seat whose move it is.
func (s *Sitting[O]) Turn() int { return s.rules.Turn(s.game) }

// still reports that the clocks stand by the rules.
func (s *Sitting[O]) still() bool { return s.rules.Still != nil && s.rules.Still(s.game) }

// run starts the clock and stand stops it, what was used so far being counted.
func (s *Sitting[O]) run() {
	if s.game.Clock.Timed() && !s.game.Paused && !s.game.Over() && !s.still() {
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
		left = s.game.Clock.Now(left, s.spent())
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

// Play makes a move, which ends the game where end is not nil. A move after time ran out ends it otherwise. While
// the same seat stays to move its turn goes on, so it is charged for all of it at the end.
func (s *Sitting[O]) Play(text string, end *played.End) error {
	if s.game.Over() {
		return ErrOver
	}
	seat, spent := s.Turn(), time.Duration(0)
	g := s.game
	if g.Clock.Timed() && !s.still() {
		made := 0
		if g.Made != nil {
			made = g.Made[seat]
		}
		left, made, out := g.Clock.Spent(g.Left[seat], s.spent(), made)
		if out {
			return errors.Join(ErrTime, s.timeUp())
		}
		if spent = s.spent(); end != nil || s.rules.Turn(g.With(text)) != seat {
			g.Left, spent = slices.Clone(g.Left), 0
			if g.Left[seat] = left; g.Clock.Kind == gameclock.Stretches {
				if g.Made = slices.Clone(g.Made); g.Made == nil {
					g.Made = make([]int, len(g.Seats))
				}
				g.Made[seat] = made
			}
		}
	}
	g = g.With(text)
	g.End, g.Spent = end, spent
	return s.becomes(g)
}

func (s *Sitting[O]) timeUp() error {
	g, seat := s.game, s.Turn()
	g.Left = slices.Clone(g.Left)
	g.Left[seat], g.Spent = 0, 0
	if s.rules.Late == nil {
		g.End = &played.End{Winner: 1 - seat, Reason: played.TimeUp}
	} else {
		g.End = s.rules.Late(g, seat)
	}
	g.Paused = g.End == nil
	return s.becomes(g)
}

// Resign gives a game of two up for a seat; Ends ends any game in another way than by a move.
func (s *Sitting[O]) Resign(seat int) error {
	return s.Ends(played.End{Winner: 1 - seat, Reason: played.Resigned})
}

func (s *Sitting[O]) Ends(end played.End) error {
	if s.game.Over() {
		return ErrOver
	}
	g := s.game
	g.End, g.Paused = &end, false
	return s.becomes(g)
}

// Untimed has the game go on without a clock.
func (s *Sitting[O]) Untimed() error {
	g := s.game
	g.Clock, g.Left, g.Made, g.Spent, g.Paused = gameclock.Setting{}, nil, nil, 0, false
	g.Moves = slices.Clone(g.Moves)
	for i := range g.Moves {
		g.Moves[i].Left, g.Moves[i].Made = nil, nil
	}
	return s.becomes(g)
}

// Back takes back all but so many moves, with the time there was then.
func (s *Sitting[O]) Back(moves int) error {
	if s.game.Rated {
		return ErrRated
	}
	return s.becomes(s.game.First(moves))
}

// Returns goes back to as the game was after so many moves by a move of its own, so that all that was done stays
// in it; the clocks are what they were then.
func (s *Sitting[O]) Returns(moves int, text string) error {
	if s.game.Rated {
		return ErrRated
	}
	g, was := s.game, s.game.First(moves)
	g.Left, g.Made, g.End = was.Left, was.Made, nil
	return s.becomes(g.With(text))
}

// Amend puts other words to the last move, an offer beside it for one; the clocks go on as they are.
func (s *Sitting[O]) Amend(text string) error {
	if s.game.Over() || len(s.game.Moves) == 0 {
		return ErrOver
	}
	g := s.game
	g.Moves, g.Spent = slices.Clone(g.Moves), s.spent()
	g.Moves[len(g.Moves)-1].Text = text
	return s.becomes(g)
}

// Settle gives a game whose end was left open the end both agreed on.
func (s *Sitting[O]) Settle(end played.End) error {
	g, err := s.book.Settle(s.game.ID, end)
	if err == nil {
		s.game = g
	}
	return err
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

// Next is how long until the clock is looked at again, never past the moment little is left; 0 while none runs.
func (s *Sitting[O]) Next() time.Duration {
	if !s.Running() {
		return 0
	}
	left, watch := s.Left(s.Turn()), s.rules.Watch
	if left <= watch.Little {
		return max(time.Millisecond, min(watch.Hurry, left))
	}
	return min(watch.Pace, left-watch.Little)
}

// Look looks at the clock: time that ran out ends the game; with nobody there or the tablet asleep since the
// last look it pauses with the time last saved, which alone answers.
func (s *Sitting[O]) Look() (alone bool, err error) {
	if !s.Running() {
		return false, nil
	}
	now := s.now()
	away := now.Sub(s.looked) > s.rules.Watch.Pace+slept || now.Sub(s.touched) >= Alone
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
