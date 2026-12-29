package leaves

import "remarkablepro-common/domain/ink"

// The blocks of the reader's own pages.
type (
	// Pen is a box to write in by hand; what is typed takes the place of what was written. Slot is what the
	// app knows it by; Type opens the keys and Clear empties it. One with no Label is the box alone.
	Pen struct {
		Label, Slot string
		Words       ink.Words
		Type, Clear Act
		Low, Most   int
	}

	// Lines are rows a tap changes, under a bar with Title where it has one.
	Lines struct {
		Title     string
		Rows      []Asked
		Low, Most int
	}

	// Rating is a row of buttons for a rating from 1 to Most; Give is what one of them does, 0 for none.
	Rating struct {
		Label       string
		Given, Most int
		Give        func(rating int) Act
	}

	// Entries are what the reader wrote down, a row for each. Boxes is for a list to choose from: each row
	// begins with a box that is ticked where it is On.
	Entries struct {
		Rows      []Kept
		Boxes     bool
		Low, Most int
	}

	// Side is things side by side: Heads over their columns and rows of a name with what each says.
	Side struct {
		Heads     []ink.Words
		Rows      []Compared
		Low, Most int
	}

	// Choices are buttons of which any may be On, so many across under a heading where there is one. A row
	// of First pixels before them has the name of Family. Cut shortens what does not go on a button, as words of the
	// reader may be of any length.
	Choices struct {
		Title     string
		Of        []Button
		Across    int
		Low, Most int
		Family    string
		First     int
		Cut       bool
	}

	// Keys is the board of keys: Types is what one that enters letters does, Space among them.
	Keys struct {
		Types   func(letters string) Act
		Deletes Act
	}

	// Pad is the board of figures, with the sign of one under nothing where it is Signed.
	Pad struct {
		Types   func(figure string) Act
		Deletes Act
		Signed  bool
	}

	// Typed is what was entered with the keys: the one they enter into is On.
	Typed struct {
		Words string
		On    bool
		Act   Act
	}
)

// Asked is a row of Lines: with no Value it says that nothing was written down.
type Asked struct {
	Label, Value string
	Act          Act
}

// NoRating is a rating nobody gave.
const NoRating = 0

// Kept is a row of Entries: its name typed or by hand, what stands under it, its rating out of Most and what
// was written of it; End stands at the right.
type Kept struct {
	Name   ink.Words
	Under  string
	Rating int
	Most   int
	Says   ink.Words
	End    string
	Act    Act
	On     bool
}

// Compared is a row of Side.
type Compared struct {
	Label string
	Cells []Cell
}

// Cell is what one of them says: Words or a Rating out of Most. One with neither was not written down.
type Cell struct {
	Words        ink.Words
	Rating, Most int
}

// Has says that something was written down.
func (c Cell) Has() bool { return c.Rating != NoRating || !c.Words.Empty() }

// NotWritten is what stands for what nobody wrote down.
const NotWritten = "not written down"

func (Pen) block()     {}
func (Lines) block()   {}
func (Rating) block()  {}
func (Entries) block() {}
func (Side) block()    {}
func (Choices) block() {}
func (Keys) block()    {}
func (Pad) block()     {}
func (Typed) block()   {}

// Rated is the marks of a rating: so many discs of which the first are filled, the first about x and y.
func Rated(x, y, r, step float64, rating, most int) (out []Mark) {
	const edge = 3
	for i := range most {
		fill := Fill{Hue: White}
		if i < rating {
			fill.Hue = Orange
		}
		out = append(out, Disc{X: x + step*float64(i), Y: y, R: r, Fill: fill, Edge: edge})
	}
	return out
}

// Penned says that the page showing has a box to write in.
func (d *Desk) Penned() bool {
	book, writes := d.book.(Jotter)
	if !writes || !book.Penned(d.page.Subject) {
		return false
	}
	of, _ := d.Leaf()
	return len(of.Pens()) > 0
}

// Pens are the boxes to write in of a page.
func (l Leaf) Pens() (out []Pen) {
	columns := l.Wide
	if len(columns) == 0 {
		columns = []Column{{Blocks: l.Tall}}
	}
	return pensOf(columns)
}

func pensOf(columns []Column) (out []Pen) {
	for _, c := range columns {
		for _, b := range c.Blocks {
			switch b := b.(type) {
			case Pen:
				out = append(out, b)
			case Split:
				out = append(out, pensOf(b.Parts)...)
			}
		}
	}
	return out
}

// Writes has other words in a place of the page showing. A book with no such place does nothing with them.
func (d *Desk) Writes(slot string, w ink.Words) {
	if book, writes := d.book.(Jotter); writes {
		book.Put(slot, w)
	}
}

// KeepWords saves what was written; it answers whether the page now has something else to say.
func (d *Desk) KeepWords() (says bool) {
	book, writes := d.book.(Jotter)
	return writes && book.Keep()
}
