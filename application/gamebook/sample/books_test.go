package sample

import (
	"errors"
	"testing"

	"remarkablepro-common/domain/ink"
)

func TestNotebooksInMemory(t *testing.T) {
	t.Parallel()
	b := NewBooks()
	if err := b.Write(1, ink.Book{}); err != nil || len(b.Of) != 1 {
		t.Error(err, len(b.Of))
	}
	b.Err = errors.New("no room")
	if _, err := b.Read(1); err == nil || b.Write(2, ink.Book{}) == nil || b.Remove(1) == nil || len(b.Of) != 1 {
		t.Error("a store that fails did not")
	}
	b.Err = nil
	if err := b.Remove(1); err != nil || len(b.Of) != 0 {
		t.Error(err, len(b.Of))
	}
}
