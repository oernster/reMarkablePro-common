package testkit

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
