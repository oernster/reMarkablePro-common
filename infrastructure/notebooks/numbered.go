package notebooks

import (
	"strconv"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/ink"
)

// Numbered keeps the notebooks of a journal's entries, each in a file named by
// the entry's number.
type Numbered struct{ in Folder }

// ByNumber keeps them at path.
func ByNumber(path string, log logging.Logger) Numbered { return Numbered{In(path, log)} }

// Read answers the notebook kept, one of no pages when there is none.
func (n Numbered) Read(number int) (ink.Book, error) { return n.in.Read(strconv.Itoa(number)) }

// Write keeps b.
func (n Numbered) Write(number int, b ink.Book) error { return n.in.Write(strconv.Itoa(number), b) }

// Remove deletes a notebook if there is one.
func (n Numbered) Remove(number int) error { return n.in.Remove(strconv.Itoa(number)) }

// Highest is the highest number a file is kept for, one set aside included.
func (n Numbered) Highest() (most int) {
	for _, name := range n.in.Names() {
		if number, err := strconv.Atoi(name); err == nil {
			most = max(most, number)
		}
	}
	return most
}
