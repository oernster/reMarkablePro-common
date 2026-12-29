// Package deskkit tests what every board game's app shares: a toy game to run it on, the run of an app that a test
// taps through and the check that every page fits.
package deskkit

import (
	"fmt"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/played"
)

// Sticks is what the toy game is played with: each of two takes one, two or three of so many and whoever takes the
// last has won. Taking the last while others count as a draw is said by Draws.
type Sticks struct {
	From  int
	Draws bool
}

// Take is the toy's own act: as many as its number says.
const Take = gamedesk.Own

// Ways a toy game begins, added up in the number of its Start.
const (
	Rated = 1 << iota
	Timed
	Drawn
)

// sticks is how many a game begins with.
const sticks = 7

// ToyState is what the toy remembers.
type ToyState struct {
	gamedesk.State
	Seats []played.Seat
}

// ToyKit is what it stands on.
type ToyKit = sample.Kit[Sticks, ToyState]

// Toy is the toy's desk.
type Toy struct {
	*gamedesk.Desk[Sticks]
	kit *ToyKit
	s   ToyState
}

func turn(g played.Game[Sticks]) int { return (g.Starter + len(g.Moves)) % len(g.Seats) }

// Of are the sticks left in a game.
func Of(g played.Game[Sticks]) int {
	n := g.Set.From
	for _, m := range g.Moves {
		n -= int(m.Text[0] - '0')
	}
	return n
}

// ToySet is how the toy is made up.
func ToySet() gamedesk.Set[Sticks] {
	return gamedesk.Set[Sticks]{
		Name: "Toy", Noun: "match", Pages: int(gamedesk.OwnPage), Looks: 2, Lessons: 3,
		Rules:      sitting.Rules[Sticks]{Turn: turn},
		Levels:     []gamedesk.Level{{Name: "Easy", Does: "takes one"}, {Name: "Hard", Does: "takes three"}},
		Narrowings: []gamedesk.Narrowing[Sticks]{{Under: "by player", Player: true}, gamedesk.ByResult[Sticks](), gamedesk.ByKind[Sticks]()},
		Kin:        func(one, other played.Game[Sticks]) bool { return one.Set.From == other.Set.From },
		Pool:       func(played.Game[Sticks]) bool { return true }, PoolName: "Rating",
	}
}

// NewToy is the toy as a kit left it, made up of set.
func NewToy(k *ToyKit, set gamedesk.Set[Sticks]) *Toy {
	t := &Toy{kit: k}
	s, err := k.State.Read()
	if t.s = s; t.s.Seats == nil {
		t.s.Seats = []played.Seat{{Player: 1}, {Player: 2}}
	}
	t.Desk = gamedesk.Open(set, k.Deps(), t, &t.s.State)
	t.Settle(err)
	k.On = t
	return t
}

// Seats, Remember, Opened, Side and About are what the desk asks of an app.
func (t *Toy) Seats() []played.Seat { return t.s.Seats }
func (t *Toy) Remember() error      { return t.kit.State.Write(t.s) }
func (t *Toy) Opened()              {}
func (t *Toy) Side(seat int) string { return []string{"Left", "Right", "Middle"}[seat] }
func (t *Toy) About(g played.Game[Sticks]) string {
	return gamedesk.Many(Of(g), "stick") + " left"
}

// Do does what a tap asks.
func (t *Toy) Do(a gamedesk.Act, at int) {
	t.Touched()
	switch a {
	case Take:
		if t.Live() {
			t.takes(at)
		}
	case gamedesk.TakeBack:
		t.Asks(gamedesk.AskBack)
	case gamedesk.Start:
		t.starts(at)
	default:
		t.Does(a, at)
	}
	t.Keep()
}

func (t *Toy) takes(n int) {
	g := t.Sit.Game()
	var end *played.End
	if Of(g) <= n {
		n = Of(g)
		if end = (&played.End{Winner: turn(g), Reason: played.Ruled}); g.Set.Draws {
			end.Winner = played.Nobody
		}
	}
	t.Saves(func() error { return t.Sit.Play(fmt.Sprint(n), end) })
}

func (t *Toy) starts(how int) {
	g := played.Game[Sticks]{Start: played.Start[Sticks]{Set: Sticks{From: sticks, Draws: how&Drawn != 0}, Seats: gamedesk.Taken(t.s.Seats), Rated: how&Rated != 0}}
	if how&Timed != 0 {
		g.Clock = gameclock.Setting{Kind: gameclock.Total, Base: time.Hour}
	}
	t.Begins(g)
}

// View is the page of a game.
func (t *Toy) View() gamedesk.Table {
	v := t.Table(func(_ played.Game[Sticks], seat int) string { return t.Side(seat) })
	g := t.Sit.Game()
	switch {
	case t.Page() == gamedesk.Replay:
		v.Said, v.Steps, v.Step = "Played through", len(g.Moves), t.S.Step
	case g.Over():
		v.Said, v.Tools = "It is over.", []gamedesk.Act{gamedesk.GoHome, gamedesk.Notes}
	case g.Paused:
		t.Paused(&v, "The heap")
	case t.Ask != gamedesk.Nothing:
		t.Question(&v)
	case t.Failed:
		v.Fault()
	case t.Thinks():
		v.Tools = []gamedesk.Act{gamedesk.GoHome}
		v.Said, v.Buttons = "The computer is thinking.", []gamedesk.Button{{Label: "Move now", Act: gamedesk.MoveNow}}
	default:
		v.Said, v.Tools = t.Spoken(g, turn(g))+" to take", []gamedesk.Act{gamedesk.GoHome, gamedesk.Pause, gamedesk.Resign, gamedesk.Notes}
	}
	return v
}

// ToyJob is a move the computer has to make in the toy: of which game, after how many moves, for which time.
type ToyJob struct{ Game, Moves, Tries int }

// Job is what the computer has to do now.
func (t *Toy) Job() (ToyJob, bool) {
	if !t.Thinks() {
		return ToyJob{}, false
	}
	g := t.Sit.Game()
	return ToyJob{g.ID, len(g.Moves), t.Tries}, true
}

// Took hears of the computer's move.
func (t *Toy) Took(_ ToyJob, n int, err error) {
	if err != nil {
		t.Faulted(err)
		return
	}
	t.takes(n)
}
