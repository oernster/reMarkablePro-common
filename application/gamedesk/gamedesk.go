// Package gamedesk is what every board game's app does apart from its board: the pages it goes between, the game
// that is open, the players with their names, the lists, the seats of a new game and the questions. An app's own
// desk holds a Desk and adds what its game needs; what it answers in another way it answers itself.
package gamedesk

import (
	"time"

	"remarkablepro-common/application/gamebook"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/application/sitting"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"
)

// Page is one of an app's pages; its own begin with OwnPage.
type Page int

const (
	Front Page = iota
	New
	Play
	Trying // moves tried apart from the game
	Games
	Replay
	Players
	Player
	Naming
	Looks
	How
	OwnPage
)

// State is what every app remembers between runs beside the games and the players. An app's own state embeds it.
type State struct {
	Page Page
	// Game is the one open, Step how much of it shows while it is played through.
	Game, Step int
	Look       int
	// Turning turns the page to whoever moves.
	Turning bool
	// Player is the one looked at.
	Player int
	// Narrowed are the choices the list is narrowed by.
	Narrowed []int
	// List is the page of the list showing and Told the page of how to play.
	List, Told int
	Tools      *notebook.Tools `json:",omitempty"`
}

// Books are the notebooks of the games, one under each game's number.
type Books interface {
	Read(number int) (ink.Book, error)
	Write(number int, b ink.Book) error
	Remove(number int) error
}

// Deps are what a desk works with. Seed answers another number each time.
type Deps[O any] struct {
	Games gamebook.Store[O]
	Books Books
	Now   func() time.Time
	Seed  func() uint64
	Log   logging.Logger
}

// Level is a strength of the computer with what it does.
type Level struct{ Name, Does string }

// Set is how an app is made up. Noun is what it calls one game that is kept. Pages is how many pages it has,
// Looks how many looks and Lessons how many pages of how to play.
type Set[O any] struct {
	Name, Noun            string
	Pages, Looks, Lessons int
	Rules                 sitting.Rules[O]
	Levels                []Level
	Narrowings            []Narrowing[O]
	// GoingFirst lists unfinished games before the others.
	GoingFirst bool
	// Kin answers whether another game's ratings go with those of one; Pool are the games the list of players
	// shows the ratings of, whose name PoolName is.
	Kin      func(one, other played.Game[O]) bool
	Pool     func(played.Game[O]) bool
	PoolName string
	// Steps is how many steps a game is played through in; nil for one a move.
	Steps func(played.Game[O]) int
	// Row and Someone put right how a game and a player are listed, where the app says it in another way.
	Row     func(*Row[O])
	Someone func(*Someone)
}

// App is what a desk has to know of the app it is part of.
type App[O any] interface {
	// Seats are those of the page of a new game.
	Seats() []played.Seat
	// Remember writes the app's state.
	Remember() error
	// Opened says that the game open is another one, else not as it was before.
	Opened()
	// Side is what a seat is called where its player's name is written by hand.
	Side(seat int) string
	// About is a line on a game.
	About(played.Game[O]) string
}

// Ask is a question on a game's page that waits for its answer; an app's own begin with OwnAsk.
type Ask int

const (
	Nothing Ask = iota
	AskBack
	AskResign
	AskCasual
	AskDelete
	OwnAsk
)

// None is no seat and no column, the way no place at all is said.
const None = -1

// What is said when saving fails.
const (
	NotMade = "That could not be saved, so nothing was changed."
	NotKept = "Your choices could not be saved."
)

// Desk is the shared part of an app as it runs. Only the run loop uses it.
type Desk[O any] struct {
	set  Set[O]
	d    Deps[O]
	app  App[O]
	kit  *notebook.Kit
	S    *State
	Book *gamebook.Book[O]
	Sit  *sitting.Sitting[O] // nil while no game is open
	Ask  Ask
	Says string // once, on the page that shows
	Why  string // why the game stands
	// Failed says that the computer's search ended in a fault; Tries counts those begun anew.
	Failed bool
	Tries  int
	// picks is the seat a player is being chosen for, None while none is.
	picks  int
	naming naming
}

// Open is the shared part of an app whose state was read, unread being the error of that. The app calls Settle
// once it holds the desk.
func Open[O any](set Set[O], d Deps[O], app App[O], s *State) *Desk[O] {
	t := &Desk[O]{set: set, d: d, app: app, S: s, picks: None}
	t.kit = notebook.NewKit(s.Tools, func(of notebook.Tools) {
		t.S.Tools = &of
		t.Keep()
	}, d.Log)
	t.Book = gamebook.Open(d.Games, d.Log, "Player 1", "Player 2")
	return t
}

// sound puts right what an app could not have written.
func (t *Desk[O]) sound() {
	within := func(v *int, of int) {
		if *v < 0 || *v >= of {
			*v = 0
		}
	}
	s := t.S
	within((*int)(&s.Page), t.set.Pages)
	within(&s.Look, t.set.Looks)
	within(&s.Told, t.set.Lessons)
	s.List = max(0, s.List)
	if len(s.Narrowed) != len(t.set.Narrowings) {
		s.Narrowed = make([]int, len(t.set.Narrowings))
	}
	for i, n := range t.set.Narrowings {
		if !n.Player {
			within(&s.Narrowed[i], len(n.Choices))
		}
	}
}

// Settle opens again what the page that was showing needs; a page that has lost it gives way to another. unread
// is why what was remembered could not be read.
func (t *Desk[O]) Settle(unread error) {
	t.sound()
	t.reopens()
	if unread != nil {
		t.d.Log.Printf("reading what was remembered: %v", unread)
	}
	if t.Book.Note() != "" || unread != nil {
		t.Says, t.S.Page = gamebook.Unreadable, Front
	}
}

func (t *Desk[O]) reopens() {
	for i, seat := range t.app.Seats() {
		if _, ok := t.Book.Player(seat.Player); !ok {
			t.app.Seats()[i].Player = t.Book.Players()[0].ID
		}
	}
	if _, ok := t.Book.Player(t.S.Player); !ok {
		t.S.Player = t.Book.Players()[0].ID
	}
	switch t.S.Page {
	case Naming:
		t.S.Page = Players
	case Play, Trying, Replay:
		g, ok := t.Book.Game(t.S.Game)
		if !ok {
			t.S.Page = Front
			return
		}
		at, step := t.S.Page, t.S.Step
		if t.Opens(g); at == Replay && g.Over() {
			t.S.Page, t.S.Step = Replay, min(max(0, step), t.steps(g))
		}
	}
}

func (t *Desk[O]) steps(g played.Game[O]) int {
	if t.set.Steps != nil {
		return t.set.Steps(g)
	}
	return len(g.Moves)
}

// Keep remembers the state.
func (t *Desk[O]) Keep() {
	if err := t.app.Remember(); err != nil {
		t.d.Log.Printf("remembering: %v", err)
		if t.Says == "" {
			t.Says = NotKept
		}
	}
}

// Page is the one showing, Note what is said on it once and Name what the app is called.
func (t *Desk[O]) Page() Page   { return t.S.Page }
func (t *Desk[O]) Note() string { return t.Says }
func (t *Desk[O]) Name() string { return t.set.Name }

// Seed is another number from the app's chance.
func (t *Desk[O]) Seed() uint64 { return t.d.Seed() }

// Now is the time by the app's clock.
func (t *Desk[O]) Now() time.Time { return t.d.Now() }

// Opens shows a game: one that goes on to be played, an ended one as it ended.
func (t *Desk[O]) Opens(g played.Game[O]) {
	t.Sit = sitting.Open(t.Book, t.d.Now, t.set.Rules, g)
	t.Why = ""
	if t.Sit.Game().Paused && !g.Paused {
		t.Why = "The clocks stand as they were last saved."
	}
	t.Shows()
}

// Shows brings the page to the game that is open.
func (t *Desk[O]) Shows() {
	g := t.Sit.Game()
	t.S.Page, t.S.Game, t.S.Step = Play, g.ID, t.steps(g)
	t.Ask, t.Failed = Nothing, false
	t.app.Opened()
}

// Begins starts a game and shows it.
func (t *Desk[O]) Begins(g played.Game[O]) {
	g.Seed = t.d.Seed()
	sit, err := sitting.Start(t.Book, t.d.Now, t.set.Rules, g)
	if err != nil {
		t.Says = NotMade
		return
	}
	t.Leave()
	t.Sit, t.Why = sit, ""
	t.Shows()
}

// Leave lets go of the game that is open; one with a clock running is paused first.
func (t *Desk[O]) Leave() {
	if t.Sit != nil && t.Sit.Game().Clock.Timed() && !t.Sit.Game().Over() && !t.Sit.Game().Paused {
		if err := t.Sit.Pause(); err != nil {
			t.Says = NotKept
		}
	}
	t.Sit = nil
}

// Stands stops the clock while another screen shows over the game, else lets it go on.
func (t *Desk[O]) Stands(on bool) {
	if t.Sit != nil && t.Ask == Nothing {
		t.Sit.Stands(on)
	}
}

// Machine is the first seat the computer has in a game, None where it has none.
func Machine[O any](g played.Game[O]) int {
	for i, s := range g.Seats {
		if s.Who == played.Machine {
			return i
		}
	}
	return None
}

// Clocked is how long until the clock has to be looked at again; 0 while none runs.
func (t *Desk[O]) Clocked() time.Duration {
	if t.Sit == nil {
		return 0
	}
	return t.Sit.Next()
}

// Tick looks at the clock. It answers whether more than the clock's own figure is different now.
func (t *Desk[O]) Tick() (changed bool) {
	alone, err := t.Sit.Look()
	switch {
	case err != nil:
		t.Says = NotMade
	case alone:
		t.Why = "Nobody touched the tablet for a while."
		t.Shows()
		t.Keep()
	case t.Sit.Game().Over() || t.Sit.Game().Paused:
		t.late()
	default:
		return false
	}
	return true
}

// late shows a game whose time ran out, a branch being let go of.
func (t *Desk[O]) late() {
	tried := t.S.Page == Trying
	if t.Shows(); tried {
		t.Says = "The game ended while you tried moves, so none of them was played."
	}
	t.Keep()
}

// Thinks reports whether the computer has a move to find now.
func (t *Desk[O]) Thinks() bool {
	return t.S.Page == Play && t.goesOn() && !t.Failed && t.ToMove().Who == played.Machine
}

// Faulted says that the computer found no move in the game that is open.
func (t *Desk[O]) Faulted(err error) {
	g := t.Sit.Game()
	t.d.Log.Printf("the computer's move %d of game %d: %v", len(g.Moves)+1, g.ID, err)
	t.Failed = true
}

// goesOn reports whether the open game waits for a move.
func (t *Desk[O]) goesOn() bool {
	return t.Sit != nil && t.Ask == Nothing && !t.Sit.Game().Over() && !t.Sit.Game().Paused
}

// ToMove is who has the seat whose move it is.
func (t *Desk[O]) ToMove() played.Seat { return t.Sit.Game().Seats[t.Sit.Turn()] }

// Live reports whether a tap on the board does something in the game itself.
func (t *Desk[O]) Live() bool {
	return t.S.Page == Play && t.goesOn() && t.ToMove().Who != played.Machine
}

// Turned reports whether the page is to be shown the other way up, for the second of two people.
func (t *Desk[O]) Turned() bool {
	return t.S.Turning && t.S.Page == Play && t.Sit != nil && !t.Sit.Game().Over() && !t.Sit.Game().Paused &&
		Machine(t.Sit.Game()) == None && t.Sit.Turn() == 1
}
