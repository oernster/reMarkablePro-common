// Package sample is what a board game's app stands on in its tests and its pictures: stores in memory, a clock moved
// by hand and a chance that is the same every time.
package sample

import (
	"io"
	"log"
	"time"

	memory "remarkablepro-common/application/gamebook/sample"
	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"
)

// Tap is a tap on a place: what it asks for with its number.
type Tap struct {
	Do gamedesk.Act
	At int
}

// On is one.
func On(a gamedesk.Act, at int) Tap { return Tap{a, at} }

// Desk is what a kit does with the app's own.
type Desk interface {
	Do(a gamedesk.Act, at int)
	Clocked() time.Duration
	Tick() (changed bool)
}

// Kit is all of it, for games asked for with an O by an app that remembers an S. An app's own kit holds one and
// puts its desk in On.
type Kit[O, S any] struct {
	Games *memory.Games[O]
	State *memory.Kept[S]
	Books *memory.Books
	Clock *memory.Clock
	On    Desk
	seeds uint64
}

// New is a kit of an app never started before.
func New[O, S any]() *Kit[O, S] {
	return &Kit[O, S]{Games: &memory.Games[O]{}, State: &memory.Kept[S]{}, Books: memory.NewBooks(), Clock: memory.NewClock()}
}

// Deps are what the desk is opened with. Each second number of its chance is odd and even in turn.
func (k *Kit[O, S]) Deps() gamedesk.Deps[O] {
	return gamedesk.Deps[O]{
		Games: k.Games, Books: k.Books, Now: k.Clock.Now, Log: log.New(io.Discard, "", 0),
		Seed: func() uint64 { k.seeds++; return k.seeds/2 + 1 },
	}
}

// Does taps one place after another.
func (k *Kit[O, S]) Does(of ...Tap) {
	for _, t := range of {
		k.On.Do(t.Do, t.At)
	}
}

// Chooses taps through the page of a new game and starts it.
func (k *Kit[O, S]) Chooses(of ...Tap) {
	k.Does(On(gamedesk.GoNew, 0))
	k.Does(of...)
	k.Does(On(gamedesk.Start, 0))
}

// Last is the game saved last and Text its moves.
func (k *Kit[O, S]) Last() played.Game[O] { return k.Games.Kept[len(k.Games.Kept)-1] }

func (k *Kit[O, S]) Text() (s string) {
	for _, m := range k.Last().Moves {
		s += m.Text
	}
	return s
}

// Going is the winner Ends gives of a game that goes on.
const Going = -9

// Ends is how the last game ended.
func (k *Kit[O, S]) Ends() played.End {
	if g := k.Last(); g.Over() {
		return *g.End
	}
	return played.End{Winner: Going}
}

// Passes moves the clock on, the app looking at it as often as it asks to.
func (k *Kit[O, S]) Passes(d time.Duration) {
	for d > 0 {
		wait := k.On.Clocked()
		if wait == 0 || wait > d {
			k.Clock.Pass(d)
			return
		}
		k.Clock.Pass(wait)
		k.On.Tick()
		d -= wait
	}
}
