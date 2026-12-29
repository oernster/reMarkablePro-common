package sample

import "remarkablepro-common/domain/ink"

// Books are notebooks in memory; they fail with Err while it is set.
type Books struct {
	Of  map[int]ink.Book
	Err error
}

// NewBooks are none yet.
func NewBooks() *Books { return &Books{Of: map[int]ink.Book{}} }

// Read, Write and Remove do as the files do.
func (b *Books) Read(n int) (ink.Book, error) { return b.Of[n], b.Err }

func (b *Books) Write(n int, of ink.Book) error {
	if b.Err == nil {
		b.Of[n] = of
	}
	return b.Err
}

func (b *Books) Remove(n int) error {
	if b.Err == nil {
		delete(b.Of, n)
	}
	return b.Err
}
