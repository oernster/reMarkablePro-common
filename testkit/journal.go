package testkit

// Numbered keeps the notebooks of a journal's entries in memory by their
// numbers.
type Numbered struct{ Notebooks[int] }

// Highest is the highest number kept.
func (n *Numbered) Highest() (most int) {
	for _, number := range n.Names() {
		most = max(most, number)
	}
	return most
}

// Table is a copier that keeps the last copy made.
type Table struct {
	Rows [][]string
	Err  error
}

// CopyPath is where a Table says its copies are.
const CopyPath = "/somewhere/journal.csv"

// Copy keeps rows.
func (t *Table) Copy(rows [][]string) (string, error) {
	t.Rows = rows
	return CopyPath, t.Err
}
