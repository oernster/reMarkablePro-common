package leaves

import "remarkablepro-common/domain/ink"

import "remarkablepro-common/domain/cutaway"

// The hues a fill may have, as ui/theme names them.
const (
	Black  = "000000"
	White  = "ffffff"
	Grey   = "aaaaaa"
	Red    = "ff0000"
	Orange = "ff8000"
	Yellow = "ffff00"
	Green  = "00ff00"
	Cyan   = "00ffff"
	Blue   = "0000ff"
	Purple = "8000ff"
)

// Fill is how an area is told from others: its hue with a pattern over it, so that it is never by the
// hue alone.
type Fill struct {
	Hue     string
	Pattern cutaway.Pattern
}

// Looks is the style of words.
type Looks int

const (
	Plain Looks = iota
	Bold
	Slanted
	Titled // the bold serif of titles
)

// Picture is a photograph by its key, with its size.
type Picture struct {
	Key  string
	W, H int
}

// Has says that there is one.
func (p Picture) Has() bool { return p.Key != "" }

// Block is a part of a column. Each kind is a struct of this file.
type Block interface{ block() }

type (
	// Bar is a heading, white on black, with a count at its right end.
	Bar struct {
		Title, Right string
		Cut          bool // the title is of the reader's words: what does not go on is left out behind three points
	}

	// Say is sentences run together. Its last ones may be left out where there is no room, down to the
	// first; Whole says that none may. Most is how many are said at the most, 0 for all; Plus is how much
	// larger than the rest of the column they are set.
	Say struct {
		Words  []string
		Looks  Looks
		Whole  bool
		Most   int
		Plus   int
		Middle bool
	}

	// Note is a small slanted line.
	Note struct{ Words string }

	// Name is what the page is about, large, with a line under it. Px is its size at the most; 0 for
	// the usual. Hand is one written by hand, in place of the typed one.
	Name struct {
		Name, Under string
		Px          int
		Hand        []ink.Stroke
	}

	// Facts are labels with their values.
	Facts struct{ Rows [][2]string }

	// See is ways to other pages.
	See struct {
		Title string
		Ways  []Button
	}

	// Shot is a photograph, whole, with what it shows under it. Low is its least height and Tall its most,
	// 0 for any; Weight its share of what room is left; Bare one with no line round it.
	Shot struct {
		Picture Picture
		Says    string
		Low     int
		Tall    int
		Weight  float64
		Bare    bool
	}

	// Draw is a drawing that takes what room there is, from Low to Most high.
	Draw struct {
		What   Drawing
		Low    int
		Most   int
		Weight float64
	}

	// Items are rows, most of which a tap opens. First is how wide what stands before the names is.
	// Low and Most are the height of a row, 0 for the usual. Across is how many stand side by side, filled
	// down each column. Lines is how many a name may take, 0 for two. Of a list that takes more than a
	// page they are those showing.
	Items struct {
		Rows   []Item
		First  int
		Low    int
		Most   int
		Across int
		Lines  int
	}

	// Table has heads over columns, whose shares are given: the first column stands to the left, the
	// others to the right. Mark is the first cell of a row that stands out. Acts are what a tap on each row
	// asks for, in the order of Rows; a row that has one ends in an arrow.
	Table struct {
		Heads  []string
		Rows   [][]string
		Acts   []Act
		Shares []float64
		Mark   string
		Px     int
		Low    int
		Most   int
	}

	// Split is columns side by side within a column.
	Split struct {
		Parts  []Column
		Gap    int
		Weight float64
	}

	// Settings are dials: rows of one or two.
	Settings struct{ Rows [][]Setting }

	// Big is a result, larger than what is beside it.
	Big struct {
		Label, Value string
		Fill         string
		Deep         int
	}

	// Told are headings, each with what stands under it.
	Told struct{ Parts [][2]string }

	// Steps are numbered sentences, from First on; 0 for 1. One in square brackets names a part and has no number.
	Steps struct {
		Steps []string
		First int
	}

	// Key is fills with what they stand for, in so many columns.
	Key struct {
		Rows   []Keyed
		Across int
	}

	// Grid is cards of one size, so many across.
	Grid struct {
		Cards  []Card
		Across int
		Gap    int
		Px     int
		Low    int
		Most   int
	}

	// Warn is a warning in a red frame: a heading, words and whose they are.
	Warn struct{ Title, Words, Whose string }
)

// Item is a row of Items: Before stands in front of its name with BeforeUnder slanted under that,
// Under under the name with Line slanted under that, End at the right. Picture stands at the right end.
type Item struct {
	Before, BeforeUnder, Name, Under, Line, End string
	Picture                                     Picture
	Act                                         Act
}

// Setting is a dial as a page shows it: its name, how it stands and its limits. Less and More are the
// taps; one that is None is at its limit and grey.
type Setting struct {
	Label, Value, Limits string
	Less, More           Act
}

// Keyed is a line of a Key: End stands at its right.
type Keyed struct {
	Fill       Fill
	Words, End string
}

// Card is one of a Grid: a photograph or a drawing over its name and what stands under that. One with
// neither says something of itself.
type Card struct {
	Name    string
	Under   []string
	Picture Picture
	Draw    Drawing
	Says    []string
	Act     Act
}

func (Bar) block()      {}
func (Say) block()      {}
func (Note) block()     {}
func (Name) block()     {}
func (Facts) block()    {}
func (See) block()      {}
func (Shot) block()     {}
func (Draw) block()     {}
func (Items) block()    {}
func (Table) block()    {}
func (Split) block()    {}
func (Settings) block() {}
func (Big) block()      {}
func (Told) block()     {}
func (Steps) block()    {}
func (Key) block()      {}
func (Grid) block()     {}
func (Warn) block()     {}
