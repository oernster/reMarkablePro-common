// Package keyed is a list of things that are found by their IDs.
package keyed

// List is the things in their order.
type List[T any] struct {
	all []T
	id  func(*T) string
	at  map[string]int
}

// New is a list of all; id is the ID of one of them.
func New[T any](all []T, id func(*T) string) *List[T] {
	l := &List[T]{all: all, id: id, at: map[string]int{}}
	for i := range all {
		l.at[id(&all[i])] = i
	}
	return l
}

// All are the things in their order. They are the list's own.
func (l *List[T]) All() []T { return l.all }

// One is that of an ID; nil for none.
func (l *List[T]) One(id string) *T {
	if i, ok := l.at[id]; ok {
		return &l.all[i]
	}
	return nil
}

// ID is that of one of them.
func (l *List[T]) ID(one *T) string { return l.id(one) }

// Place is where that of an ID stands in the order; -1 for none.
func (l *List[T]) Place(id string) int {
	if i, ok := l.at[id]; ok {
		return i
	}
	return -1
}

// Where are those that something holds of, in their order.
func (l *List[T]) Where(holds func(*T) bool) (out []*T) {
	for i := range l.all {
		if holds(&l.all[i]) {
			out = append(out, &l.all[i])
		}
	}
	return out
}

// Beside is the ID of the one n places after that of an ID, going round from the last to the
// first. An empty list has none.
func (l *List[T]) Beside(id string, n int) string {
	if len(l.all) == 0 {
		return ""
	}
	at := (l.Place(id) + n) % len(l.all)
	if at < 0 {
		at += len(l.all)
	}
	return l.id(&l.all[at])
}
