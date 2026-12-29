package gameloop

import (
	"fmt"
	"sync/atomic"
)

// search is the one under way: there is never a second beside it, since they would share what they work with.
type search[J comparable] struct {
	job  J
	halt *atomic.Bool
	// left says that its game was left: what it had by then is no move, even once the same one is wanted again.
	left bool
}

type answer[J comparable, A any] struct {
	job  J
	made A
	err  error
}

// searches begins the search there is to do. One that is no longer wanted is told to end; the next begins once it
// has.
func (l *Loop[J, A]) searches() {
	job, wanted := l.app.Job()
	switch {
	case l.search != nil && (!wanted || job != l.search.job):
		l.search.left = true
		l.halts()
	case l.search == nil && wanted:
		halt := new(atomic.Bool)
		l.search = &search[J]{job: job, halt: halt}
		go func() {
			release := l.t.Awake()
			defer release()
			a := answer[J, A]{job: job}
			defer func() {
				if p := recover(); p != nil {
					a.err = fmt.Errorf("the search failed: %v", p)
				}
				l.found <- a
			}()
			a.made, a.err = l.app.Think(job, halt.Load)
		}()
	}
}

// halts has the search under way answer with the best it has.
func (l *Loop[J, A]) halts() {
	if l.search != nil {
		l.search.halt.Store(true)
	}
}
