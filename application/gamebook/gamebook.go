// Package gamebook is the players of a board game with the games they played on one tablet. Results, figures
// and ratings are worked out from the games kept, never stored beside them, so that they cannot disagree.
package gamebook

import (
	"cmp"
	"errors"
	"slices"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"
	"remarkablepro-common/domain/rating"
)

// Store keeps players and games. Players and Games answer what could be read even where they answer an error
// too, which tells of what could not and was set aside.
type Store[O any] interface {
	Players() ([]played.Player, error)
	KeepPlayers([]played.Player) error
	Games() ([]played.Game[O], error)
	Keep(played.Game[O]) error
	Drop(id int) error
}

// Unreadable is said where something kept could not be read.
const Unreadable = "Some of what was kept could not be read. It is set aside, not lost."

// ErrFinished refuses to change or drop a game that has ended.
var ErrFinished = errors.New("a finished game stays as it is")

// Book is the players and games of an app.
type Book[O any] struct {
	store   Store[O]
	log     logging.Logger
	players []played.Player
	games   []played.Game[O] // the last saved one last
	note    string
}

// Open reads what is kept. With no players yet there are two, named first and second.
func Open[O any](store Store[O], log logging.Logger, first, second string) *Book[O] {
	b := &Book[O]{store: store, log: log}
	var err [2]error
	b.players, err[0] = store.Players()
	b.games, err[1] = store.Games()
	for _, e := range err {
		if e != nil {
			log.Printf("reading players and games: %v", e)
			b.note = Unreadable
		}
	}
	if len(b.players) == 0 {
		b.players = []played.Player{{ID: 1, Name: ink.Words{Typed: first}}, {ID: 2, Name: ink.Words{Typed: second}}}
	}
	b.sort()
	return b
}

func (b *Book[O]) sort() {
	slices.SortFunc(b.games, func(x, y played.Game[O]) int { return cmp.Compare(x.Order, y.Order) })
}

// Note is what the reader has to know of what was read; empty for nothing.
func (b *Book[O]) Note() string { return b.note }

// Players are all there are, in the order they were added.
func (b *Book[O]) Players() []played.Player { return b.players }

// Player is one of them.
func (b *Book[O]) Player(id int) (played.Player, bool) {
	for _, p := range b.players {
		if p.ID == id {
			return p, true
		}
	}
	return played.Player{}, false
}

// Add adds a player and Rename names one anew; what they played stays with them.
func (b *Book[O]) Add(name ink.Words) (played.Player, error) {
	p := played.Player{ID: 1, Name: name}
	for _, o := range b.players {
		p.ID = max(p.ID, o.ID+1)
	}
	return p, b.keep(append(slices.Clone(b.players), p))
}

func (b *Book[O]) Rename(id int, name ink.Words) error {
	of := slices.Clone(b.players)
	for i := range of {
		if of[i].ID == id {
			of[i].Name = name
		}
	}
	return b.keep(of)
}

func (b *Book[O]) keep(of []played.Player) error {
	if err := b.store.KeepPlayers(of); err != nil {
		b.log.Printf("saving the players: %v", err)
		return err
	}
	b.players = of
	return nil
}

// Save keeps a game as the last one saved, a new one under a number of its own; it answers the game as kept.
// One that is not kept leaves the book as it was.
func (b *Book[O]) Save(g played.Game[O]) (played.Game[O], error) {
	if old, ok := b.Game(g.ID); ok && old.Over() {
		return g, ErrFinished
	}
	return b.put(g)
}

// Settle gives a game whose end was left open, one that counts for nothing, the end both agreed on.
func (b *Book[O]) Settle(id int, end played.End) (played.Game[O], error) {
	g, ok := b.Game(id)
	if !ok || !g.Over() || !g.End.Void {
		return g, ErrFinished
	}
	g.End = &end
	return b.put(g)
}

// put keeps a game in its place, else in a new one.
func (b *Book[O]) put(g played.Game[O]) (played.Game[O], error) {
	at := -1
	top, last := 0, 0
	for i, o := range b.games {
		top, last = max(top, o.ID), max(last, o.Order)
		if o.ID == g.ID {
			at = i
		}
	}
	kept := g
	if kept.Order = last + 1; at < 0 {
		kept.ID = top + 1
	}
	if err := b.store.Keep(kept); err != nil {
		b.log.Printf("saving game %d: %v", kept.ID, err)
		return g, err
	}
	if at < 0 {
		b.games = append(b.games, kept)
	} else {
		b.games[at] = kept
		b.sort()
	}
	return kept, nil
}

// Drop gives up a game that has not ended: nothing is kept of it.
func (b *Book[O]) Drop(id int) error {
	at := slices.IndexFunc(b.games, func(g played.Game[O]) bool { return g.ID == id })
	if at < 0 {
		return nil
	}
	if b.games[at].Over() {
		return ErrFinished
	}
	if err := b.store.Drop(id); err != nil {
		b.log.Printf("dropping game %d: %v", id, err)
		return err
	}
	b.games = slices.Delete(b.games, at, at+1)
	return nil
}

// Games are those that wanted answers, the last saved first; nil wants all.
func (b *Book[O]) Games(wanted func(played.Game[O]) bool) (out []played.Game[O]) {
	for _, g := range slices.Backward(b.games) {
		if wanted == nil || wanted(g) {
			out = append(out, g)
		}
	}
	return out
}

// Game is the one of a number.
func (b *Book[O]) Game(id int) (played.Game[O], bool) {
	for _, g := range b.games {
		if g.ID == id {
			return g, true
		}
	}
	return played.Game[O]{}, false
}

// Tally is how games ended for a player.
type Tally struct{ Games, Won, Drawn, Lost int }

// Tally counts a player's finished games, those alone that wanted answers for the seat they had.
func (b *Book[O]) Tally(player int, wanted func(g played.Game[O], seat int) bool) (t Tally) {
	for _, g := range b.games {
		for i, s := range g.Seats {
			if !g.Over() || s.Who != played.Named || s.Player != player || wanted != nil && !wanted(g, i) {
				continue
			}
			t.Games++
			switch {
			case g.Won(i):
				t.Won++
			case g.End.Winner == played.Nobody:
				t.Drawn++
			default:
				t.Lost++
			}
		}
	}
	return t
}

// Ratings are those a player had in the games that wanted answers, the one before the first of them first.
func (b *Book[O]) Ratings(player int, wanted func(played.Game[O]) bool) []int {
	of := map[int][]int{}
	now := func(id int) int {
		if len(of[id]) == 0 {
			of[id] = []int{rating.Start}
		}
		return of[id][len(of[id])-1]
	}
	now(player)
	for _, g := range b.games {
		if !g.Counts() || !wanted(g) {
			continue
		}
		one, two, score := g.Seats[0].Player, g.Seats[1].Player, rating.Loss
		switch g.End.Winner {
		case 0:
			score = rating.Win
		case played.Nobody:
			score = rating.Draw
		}
		first, second := rating.After(now(one), now(two), score)
		of[one], of[two] = append(of[one], first), append(of[two], second)
	}
	return of[player]
}
