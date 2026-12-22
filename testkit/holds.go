package testkit

import (
	"sync"
	"sync/atomic"
)

// Holds counts what holds a pretend tablet awake.
type Holds struct{ held atomic.Int64 }

// Hold stands in for awake.Keeper's Hold.
func (h *Holds) Hold() (release func()) {
	h.held.Add(1)
	return sync.OnceFunc(func() { h.held.Add(-1) })
}

// Held is how many holds are yet to be released.
func (h *Holds) Held() int { return int(h.held.Load()) }
