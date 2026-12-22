// Package statefile keeps what an app remembers in one versioned file of its
// own.
package statefile

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"

	"remarkablepro-common/infrastructure/atomic"
)

// AsideExt marks a state file that could not be read.
const AsideExt = ".unread"

// ErrFormat refuses a state written in another format.
var ErrFormat = errors.New("state in another format")

// File keeps a T.
type File[T any] struct {
	path   string
	format int
}

// New keeps the state at path in format, a number the app raises when an
// older version could not read what it writes.
func New[T any](path string, format int) File[T] { return File[T]{path: path, format: format} }

type content[T any] struct {
	Format int
	State  T
}

// Read is the state kept, the zero one when there is no file. A file that
// cannot be read is moved aside before the error is answered, so the next
// save does not write over what may still be saved from it by hand.
func (f File[T]) Read() (T, error) {
	var none T
	raw, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return none, nil
	}
	var c content[T]
	if err == nil {
		err = json.Unmarshal(raw, &c)
	}
	if err == nil && c.Format != f.format {
		err = fmt.Errorf("%w: %d, want %d", ErrFormat, c.Format, f.format)
	}
	if err != nil {
		return none, errors.Join(fmt.Errorf("state file %s: %w", f.path, err), os.Rename(f.path, f.path+AsideExt))
	}
	return c.State, nil
}

// Write keeps st in place of the state before it.
func (f File[T]) Write(st T) error {
	raw, err := json.Marshal(content[T]{Format: f.format, State: st})
	if err != nil {
		return err
	}
	return atomic.Write(f.path, raw)
}
