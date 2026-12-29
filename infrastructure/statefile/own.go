package statefile

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
)

// ErrInTheWay refuses to write over a file that could be neither read nor moved aside.
var ErrInTheWay = errors.New("a file that could not be read is in the way")

// Own keeps what the reader entered themselves, which nothing can bring back: a file that could not be read
// is never written over, whether or not it could be read by the time of the next save.
type Own[T any] struct {
	File[T]
	unread bool // the file there could not be read and is there still
}

// NewOwn keeps the state at path in format.
func NewOwn[T any](path string, format int) *Own[T] { return &Own[T]{File: New[T](path, format)} }

// Read is File.Read, which moves a file aside that it cannot read.
func (o *Own[T]) Read() (T, error) {
	st, err := o.File.Read()
	if err != nil {
		_, there := os.Lstat(o.path)
		o.unread = !errors.Is(there, fs.ErrNotExist)
	}
	return st, err
}

// Write keeps st, once a file that could not be read is out of its way.
func (o *Own[T]) Write(st T) error {
	if o.unread {
		if err := o.SetAside(); err != nil && !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("%w: %w", ErrInTheWay, err)
		}
		o.unread = false
	}
	return o.File.Write(st)
}
