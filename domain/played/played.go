// Package played is a game of any kind played at one tablet, as it is kept: who sat where, what was chosen,
// every move in the game's own words and how it ended. What a move means is for the rules of each game.
package played

import (
	"slices"
	"time"

	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"
)

// Player is someone who plays on this tablet. The name is typed or written by hand.
type Player struct {
	ID   int
	Name ink.Words
}

// Sitter is what kind of player has a seat.
type Sitter int

const (
	Named Sitter = iota
	Guest
	Machine
	Sitters // the number of them
)

// Seat is who plays in one: Player where it is Named, Level where it is Machine.
type Seat struct {
	Who    Sitter
	Player int
	Level  int
}

// Reason is why a game ended.
type Reason int

const (
	Ruled    Reason = iota // the rules of the game ended it
	Resigned               // the loser gave up
	TimeUp                 // the loser's time ran out
	Reasons                // the number of them
)

// Nobody is the winner of a draw.
const Nobody = -1

// End is how a game ended: the seat that won it, else Nobody.
type End struct {
	Winner int
	Reason Reason
}

// Move is one move in the game's own words, with the time each seat had after it.
type Move struct {
	Text string
	Left []time.Duration
}

// Start is what is chosen before a game: Set is what the game itself asks.
type Start[O any] struct {
	Set     O
	Seats   []Seat
	Starter int
	Clock   gameclock.Setting
	Rated   bool
	// Match is whether a second game follows with the other seat first.
	Match bool
	// Seed is where chance starts from in this game.
	Seed uint64
}

// Game is one game. Order counts what was saved on this tablet, so that the last one saved has the highest.
type Game[O any] struct {
	Start[O]
	ID, Order int
	// Second is the game this one is the other half of the match with; 0 for none.
	Second int
	// Left is the time each seat has as its turn begins, Spent what the one to move has used of this turn and
	// Paused whether the game stands.
	Left   []time.Duration
	Spent  time.Duration
	Paused bool
	Moves  []Move
	End    *End
}

// Over reports whether the game has ended.
func (g Game[O]) Over() bool { return g.End != nil }

// Texts are its moves.
func (g Game[O]) Texts() []string {
	out := make([]string, len(g.Moves))
	for i, m := range g.Moves {
		out[i] = m.Text
	}
	return out
}

// With is the game after another move.
func (g Game[O]) With(text string) Game[O] {
	g.Moves, g.Spent = append(slices.Clip(g.Moves), Move{text, slices.Clone(g.Left)}), 0
	return g
}

// First is the game with only so many of its moves and the time there was then, still going on.
func (g Game[O]) First(moves int) Game[O] {
	g.Moves, g.End, g.Spent = slices.Clip(g.Moves[:moves]), nil, 0
	g.Left = g.Clock.Start(len(g.Seats))
	if moves > 0 {
		g.Left = slices.Clone(g.Moves[moves-1].Left)
	}
	return g
}

// Has reports whether a player had a seat.
func (g Game[O]) Has(player int) bool {
	return slices.ContainsFunc(g.Seats, func(s Seat) bool { return s.Who == Named && s.Player == player })
}

// People is how many seats someone sits in.
func (g Game[O]) People() (n int) {
	for _, s := range g.Seats {
		if s.Who != Machine {
			n++
		}
	}
	return n
}

// Counts reports whether the game changes ratings: a finished one of two players with a name each.
func (g Game[O]) Counts() bool {
	return g.Rated && g.Over() && len(g.Seats) == 2 && g.Seats[0].Who == Named && g.Seats[1].Who == Named && g.Seats[0].Player != g.Seats[1].Player
}
