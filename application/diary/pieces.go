package diary

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
)

// fromTheCopy marks an entry that came in from a copy beside one that says something else.
const fromTheCopy = ", from the copy"

// NameOf is what an entry is called, by hand or typed; empty where it has no name. One whose name is covered
// is called what stands for it.
func (d *Diary) NameOf(e record.Entry) ink.Words {
	w := e.Words[Name]
	if stands := d.Covers(e); stands != "" {
		w = ink.Words{Typed: stands}
	}
	if w.Typed != "" && e.Copied {
		w.Typed += fromTheCopy
	}
	return w
}

// Called is what an entry is called in type: the name that was typed, else what it is and of which day.
func (d *Diary) Called(e record.Entry) string {
	if w := d.NameOf(e); w.Typed != "" {
		return w.Typed
	}
	return "the " + d.SortOf(e.Sort).One + " of " + record.Said(e)
}

// Dated is what an entry is called with its day.
func (d *Diary) Dated(e record.Entry) string {
	if d.NameOf(e).Typed == "" {
		return capital(d.Called(e))
	}
	return d.Called(e) + ", " + record.Said(e)
}

// NoName is what stands for a name that nobody gave.
const NoName = "no name yet"

// Head is what an entry is called over a column of its own.
func (d *Diary) Head(e record.Entry) ink.Words {
	if w := d.NameOf(e); !w.Empty() {
		return w
	}
	return ink.Words{Typed: NoName}
}

// Listed is what an entry is called on a row: the first line of a name by hand, else what it is called in type.
func (d *Diary) Listed(e record.Entry) ink.Words {
	if w := d.NameOf(e); w.Typed == "" && len(w.Strokes) > 0 {
		return ink.Words{Strokes: ink.FirstLine(w.Strokes)}
	}
	return ink.Words{Typed: capital(d.Called(e))}
}

// Entitled is the name of an entry over a page about something of its, by hand where it was written so.
func (d *Diary) Entitled(e record.Entry, under string) leaves.Name {
	if w := d.NameOf(e); w.Typed == "" && len(w.Strokes) > 0 {
		return leaves.Name{Hand: w.Strokes, Under: under}
	}
	return leaves.Name{Name: capital(d.Called(e)), Under: under}
}

// Kept are entries as rows, each with the first line of what was written of it in a field; press is what a tap on one does.
func (d *Diary) Kept(all []record.Entry, says string, press func(record.Entry) leaves.Act) (out []leaves.Kept) {
	for _, e := range all {
		row := leaves.Kept{Name: d.Head(e), Under: record.Said(e), Says: e.Words[says], Act: press(e)}
		row.Name.Strokes, row.Says.Strokes = ink.FirstLine(row.Name.Strokes), ink.FirstLine(row.Says.Strokes)
		if e.Copied && d.NameOf(e).Typed == "" {
			row.Under += fromTheCopy
		}
		if d.SortOf(e.Sort).Rated {
			row.Rating, row.Most = e.Rating, record.MostRating
		}
		out = append(out, row)
	}
	return out
}

// Opens goes to the page of an entry.
func (d *Diary) Opens(e record.Entry) leaves.Act { return leaves.To(d.Page(e)) }

// ByRating are entries with the best first; those of one rating stay as they stood.
func ByRating(all []record.Entry) []record.Entry {
	out := slices.Clone(all)
	slices.SortStableFunc(out, func(a, b record.Entry) int { return cmp.Compare(b.Rating, a.Rating) })
	return out
}

// Pen is the box of a field that is written by hand.
func (d *Diary) Pen(e record.Entry, f record.Field, low, most int) leaves.Pen {
	here := d.place(e, f.ID)
	return leaves.Pen{
		Label: f.Name, Slot: slotOf(e, f.ID), Words: e.Words[f.ID], Low: low, Most: most,
		Type: leaves.To(d.Link(TypeView, e.No, f.ID)),
		Clear: leaves.Write(func() leaves.Link {
			now, _ := d.Numbered(e.No)
			return d.Change(now.Writing(f.ID, ink.Words{}), here)
		}),
	}
}

// Bare is the box of a field with neither its name nor its buttons.
func (d *Diary) Bare(e record.Entry, f record.Field, low, most int) leaves.Pen {
	return leaves.Pen{Slot: slotOf(e, f.ID), Words: e.Words[f.ID], Low: low, Most: most}
}

// Rating is that of an entry as buttons.
func (d *Diary) Rating(e record.Entry) leaves.Rating {
	return leaves.Rating{Label: "Your rating", Given: e.Rating, Most: record.MostRating, Give: func(n int) leaves.Act {
		return leaves.Write(func() leaves.Link {
			now, _ := d.Numbered(e.No)
			return d.Change(now.Rated(n), d.place(e, RatingSlot))
		})
	}}
}

// RatingSlot is where the rating stands, as Place is asked for it.
const RatingSlot = "rating"

// Asked are fields as lines, each of which a tap changes.
func (d *Diary) Asked(e record.Entry, fields ...record.Field) (out []leaves.Asked) {
	for _, f := range fields {
		out = append(out, leaves.Asked{Label: f.Name, Value: f.Of(e).Typed, Act: leaves.To(d.asks(e, f))})
	}
	return out
}

// asks is the page a field is entered on.
func (d *Diary) asks(e record.Entry, f record.Field) leaves.Link {
	view := TypeView
	switch f.Kind {
	case record.Figure:
		view = FigureView
	case record.Choice:
		view = ChoiceView
	case record.Day:
		view = DayView
	}
	return d.Link(view, e.No, f.ID)
}

// Leaf is a page of the reader's own; middle is the way back from it, to the page the diary opens on where
// it is not given.
func (d *Diary) Leaf(title, credit string, middle leaves.Button, foot ...leaves.Button) leaves.Leaf {
	if middle.Label == "" {
		middle = d.Homeward()
	}
	return leaves.Leaf{Title: title, Kind: Yours, Credit: cmp.Or(credit, d.Ours()), Middle: middle, Foot: foot}
}

// Ours is whose what stands on a page is.
func (d *Diary) Ours() string {
	return "What you wrote and measured. " + d.App.Name + " has not checked it. " + Stays
}

// Stays is said on every page.
const Stays = "Nothing you enter leaves the tablet."

// Of is the page of an entry: its notes, the ones before and after it in its list and its way back.
func (d *Diary) Of(e record.Entry, title string, foot ...leaves.Button) leaves.Leaf {
	sort := d.SortOf(e.Sort)
	out := d.Leaf(title, "", leaves.Button{Label: "List", Act: leaves.To(d.listOf(sort))}, foot...)
	out.Called = d.Called(e)
	out.Matter = atlas.Thing{Key: key(e.No), Name: d.Called(e), Sort: sort.One}
	all := d.All(e.Sort)
	out.Arrows = len(all) > 1
	i := slices.IndexFunc(all, func(o record.Entry) bool { return o.No == e.No })
	if i > 0 {
		out.Before = d.Opens(all[i-1])
	}
	if i >= 0 && i < len(all)-1 {
		out.After = d.Opens(all[i+1])
	}
	return out
}

func (d *Diary) listOf(s Sort) leaves.Link {
	return leaves.Link{Subject: d.Subject, Place: s.List}
}

// way is a button that goes to a page.
func way(label string, to leaves.Link) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.To(to)}
}

// Both has the same blocks in one column of the landscape layout as in the portrait one.
func Both(of leaves.Leaf, blocks ...leaves.Block) leaves.Leaf {
	of.Wide, of.Tall = []leaves.Column{{Share: 1, Blocks: blocks}}, blocks
	return of
}

// TwoAcross has two columns in landscape, one over the other in portrait.
func TwoAcross(of leaves.Leaf, share float64, left, right []leaves.Block) leaves.Leaf {
	of.Wide = []leaves.Column{{Share: share, Blocks: left}, {Share: 1, Blocks: right}}
	of.Tall = append(left[:len(left):len(left)], right...)
	return of
}

// Said is some sentences, whole.
func Said(words ...string) leaves.Say { return leaves.Say{Words: words, Whole: true} }

// Loud is Said in bold.
func Loud(words ...string) leaves.Say {
	return leaves.Say{Words: words, Whole: true, Looks: leaves.Bold}
}

// Count is so many of something, one of which has a word of its own.
func Count(n int, one, many string) string {
	if n == 1 {
		return "1 " + one
	}
	return strconv.Itoa(n) + " " + many
}

func capital(s string) string { return leaves.Capital(s) }

// thing is the name of an ingredient where it stands first, as it was written.
func thing(i record.Ingredient) string {
	if i.Name == "" {
		return capital(record.Unnamed)
	}
	return i.Name
}

// lowered is the name of a field within a sentence: "What I saw" is "what I saw" there.
func lowered(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if w != "I" {
			words[i] = strings.ToLower(w)
		}
	}
	return strings.Join(words, " ")
}
