package testkit

import (
	"maps"
	"slices"
	"sync"

	"remarkablepro-common/domain/ink"
)

// Notebooks keeps notebooks in memory. A test changes its errors through Set
// while an app that writes beside its loop is running.
type Notebooks[K comparable] struct {
	mu       sync.Mutex
	kept     map[K]ink.Book
	writes   int
	readErr  error
	writeErr error
	dropErr  error
}

// Set makes reading, writing and removing fail, each with its error when it
// has one.
func (n *Notebooks[K]) Set(read, write, remove error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	n.readErr, n.writeErr, n.dropErr = read, write, remove
}

// Writes is how many times a notebook was written.
func (n *Notebooks[K]) Writes() int {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.writes
}

// Read answers the notebook kept.
func (n *Notebooks[K]) Read(name K) (ink.Book, error) {
	n.mu.Lock()
	defer n.mu.Unlock()
	return n.kept[name], n.readErr
}

// Write keeps b unless it is told to fail.
func (n *Notebooks[K]) Write(name K, b ink.Book) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.writeErr != nil {
		return n.writeErr
	}
	if n.kept == nil {
		n.kept = map[K]ink.Book{}
	}
	n.kept[name] = b
	n.writes++
	return nil
}

// Remove forgets a notebook unless it is told to fail.
func (n *Notebooks[K]) Remove(name K) error {
	n.mu.Lock()
	defer n.mu.Unlock()
	if n.dropErr == nil {
		delete(n.kept, name)
	}
	return n.dropErr
}

// Names are those notebooks are kept under, in no order.
func (n *Notebooks[K]) Names() []K {
	n.mu.Lock()
	defer n.mu.Unlock()
	return slices.Collect(maps.Keys(n.kept))
}
