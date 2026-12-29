package gamedesk

import (
	"fmt"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"
)

// Act is what a tap asks for; a number that comes with it says which one. An app's own begin with Own.
type Act int

const (
	GoHome Act = iota
	GoOn       // with the last unfinished game
	GoNew
	GoGames
	GoPlayers
	GoLooks
	GoHow
	Turn // to a page of the list; of how to play too

	Pause
	Resume
	Resign
	MakeCasual
	Delete
	Yes
	No
	TryMove
	LeaveTrying
	TryAgain
	Step // of a game played through

	SeatNamed
	SeatAnother
	SeatGuest
	SeatMachine
	SeatNobody
	SeatLevel // as many for each seat as there are levels

	Narrow   // the list, by one of its ways
	OpenGame // of a number
	OpenPlayer
	AddPlayer
	Rename
	TheirGames
	KeepName
	TypeName // by hand, else with keys
	ClearName

	SetLook
	SetTurning

	TakeBack // from here each app answers for itself
	PlayTried
	Rematch
	Start

	Key // these are the run loop's own
	MoveNow
	Notes
	Menu
	Own
)

// Touched begins the answer to a tap: what was said before it is gone.
func (t *Desk[O]) Touched() {
	if t.Sit != nil {
		t.Sit.Touch()
	}
	t.Says = ""
}

// Does answers a tap in the way every app does. One it knows nothing of does nothing.
func (t *Desk[O]) Does(a Act, at int) {
	switch {
	case a <= Turn:
		t.goes(a, at)
	case a <= Step:
		t.plays(a, at)
	case a <= SeatLevel:
		t.seats(a, at)
	case a <= ClearName:
		t.people(a, at)
	case a == SetLook:
		t.S.Look = at
	case a == SetTurning:
		t.S.Turning = at == 1
	}
}

// goes shows another page.
func (t *Desk[O]) goes(a Act, at int) {
	if a == Turn {
		if t.S.Page == How {
			t.S.Told = min(max(0, at), t.set.Lessons-1)
		} else {
			t.S.List = max(0, at)
		}
		return
	}
	t.Leave()
	t.S.List, t.picks = 0, None
	switch a {
	case GoHome:
		t.S.Page = Front
	case GoOn:
		if g := t.Book.Games(going[O]); len(g) > 0 {
			t.Opens(g[0])
		}
	case GoNew:
		t.S.Page = New
	case GoGames:
		t.S.Page = Games
		clear(t.S.Narrowed)
	case GoPlayers:
		t.S.Page = Players
	case GoLooks:
		t.S.Page = Looks
	case GoHow:
		t.S.Page, t.S.Told = How, 0
	}
}

func going[O any](g played.Game[O]) bool { return !g.Over() }

// plays answers a tap on a game's page.
func (t *Desk[O]) plays(a Act, at int) {
	if t.Sit == nil {
		return
	}
	switch a {
	case Pause:
		t.Saves(t.Sit.Pause)
	case Resume:
		t.Why = ""
		t.Saves(t.Sit.Resume)
	case Resign:
		t.Asks(AskResign)
	case MakeCasual:
		t.Asks(AskCasual)
	case Delete:
		t.Asks(AskDelete)
	case Yes:
		t.agreed()
	case No:
		t.Asks(Nothing)
	case TryMove:
		t.S.Page = Trying
	case LeaveTrying:
		t.Shows()
	case TryAgain:
		t.Failed = false
		t.Tries++
	case Step:
		t.S.Step = min(max(0, at), t.steps(t.Sit.Game()))
	}
}

// Asks puts a question, during which the clocks stand.
func (t *Desk[O]) Asks(a Ask) {
	t.Ask = a
	t.Sit.Stands(a != Nothing)
}

// Saves does something to the game and shows it; what cannot be saved changes nothing.
func (t *Desk[O]) Saves(do func() error) bool {
	if err := do(); err != nil {
		t.Says = NotMade
		t.Asks(Nothing)
		return false
	}
	t.Shows()
	return true
}

// agreed does what was asked about.
func (t *Desk[O]) agreed() {
	switch t.Ask {
	case AskResign:
		t.Saves(func() error { return t.Sit.Resign(t.Resigns()) })
	case AskCasual:
		t.Saves(t.Sit.Casual)
	case AskDelete:
		id := t.Sit.Game().ID
		if err := t.Book.Drop(id); err != nil {
			t.Says = NotMade
			t.Asks(Nothing)
			return
		}
		if err := t.d.Books.Remove(id); err != nil {
			t.d.Log.Printf("the notes of game %d: %v", id, err)
		}
		t.Sit, t.Ask, t.S.Page = nil, Nothing, Front
	}
}

// Resigns is the seat that gives a game of two up: whoever is to move, never the computer.
func (t *Desk[O]) Resigns() int {
	if m := Machine(t.Sit.Game()); m != None {
		return 1 - m
	}
	return t.Sit.Turn()
}

// Extras are the acts of a game's own in the corner menu, with their labels.
func (t *Desk[O]) Extras() (acts []Act, labels []string) {
	if t.S.Page != Play || t.Sit == nil || t.Sit.Game().Over() {
		return nil, nil
	}
	if t.Sit.Game().Rated {
		acts, labels = append(acts, MakeCasual), append(labels, "Make this "+t.set.Noun+" casual")
	}
	return append(acts, Delete), append(labels, "Delete this "+t.set.Noun)
}

// Write opens the notes of the game that is showing.
func (t *Desk[O]) Write() *notebook.Notebook {
	g := t.Sit.Game()
	return t.kit.Open(fmt.Sprintf("Game %d, %s", g.ID, t.app.About(g)), notebook.Place{
		Read:  func() (ink.Book, error) { return t.d.Books.Read(g.ID) },
		Write: func(b ink.Book) error { return t.d.Books.Write(g.ID, b) },
	})
}
