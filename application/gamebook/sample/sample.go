// Package sample keeps in memory what a board game keeps in files, for pictures of its pages and for its tests.
package sample

import (
	"slices"
	"sync"
	"time"

	"remarkablepro-common/domain/played"
)

// Games keeps a board game's players and games in memory; it fails with Err while that is set and answers
// Unread with what it reads.
type Games[O any] struct {
	Err, Unread error
	People      []played.Player
	Kept        []played.Game[O]
	Writes      int
}

func (k *Games[O]) Players() ([]played.Player, error) { return slices.Clone(k.People), k.Unread }
func (k *Games[O]) Games() ([]played.Game[O], error)  { return slices.Clone(k.Kept), k.Unread }

// KeepPlayers, Keep and Drop do as the files do.
func (k *Games[O]) KeepPlayers(of []played.Player) error {
	if k.Err == nil {
		k.People = slices.Clone(of)
	}
	return k.Err
}

func (k *Games[O]) Keep(g played.Game[O]) error {
	if k.Err != nil {
		return k.Err
	}
	k.Writes++
	k.without(g.ID)
	k.Kept = append(k.Kept, g)
	return nil
}

func (k *Games[O]) Drop(id int) error {
	if k.Err == nil {
		k.without(id)
	}
	return k.Err
}

func (k *Games[O]) without(id int) {
	k.Kept = slices.DeleteFunc(k.Kept, func(g played.Game[O]) bool { return g.ID == id })
}

// Clock is one moved by hand.
type Clock struct {
	mu  sync.Mutex
	now time.Time
}

// NewClock starts at a moment that is no one's own.
func NewClock() *Clock { return &Clock{now: time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)} }

// Now is the time by it and Pass moves it on.
func (c *Clock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *Clock) Pass(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

// Kept is what an app remembers, held in memory in place of a state file; it
// fails with Err when that is set.
type Kept[T any] struct {
	State T
	Err   error
}

// Read is the state kept.
func (k *Kept[T]) Read() (T, error) { return k.State, k.Err }

// Write keeps s unless it is told to fail.
func (k *Kept[T]) Write(s T) error {
	if k.Err == nil {
		k.State = s
	}
	return k.Err
}
