package diary

import (
	"cmp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/record"
)

// RemoveView is the page that asks before an entry is deleted.
const RemoveView = "remove"

// trouble is a page about what went wrong, which stands in place of the one at until the reader goes on; in
// place of every page of the diary where something is not saved, wherever the reader went from there.
type trouble struct {
	at    leaves.Link
	lost  bool
	title string
	what  string
	facts [][2]string
	says  []string
	foot  []leaves.Button
}

func (d *Diary) troubled(t *trouble) leaves.Leaf {
	blocks := []leaves.Block{leaves.Name{Name: t.what}, leaves.Facts{Rows: t.facts}}
	for _, s := range t.says {
		blocks = append(blocks, Said(s))
	}
	return Both(d.Leaf(t.title, "", leaves.Button{}, t.foot...), blocks...)
}

// over drops what was said of something that went wrong and goes to a page.
func (d *Diary) over(label string, to leaves.Link) leaves.Button {
	return leaves.Button{Label: label, Act: leaves.Write(func() leaves.Link {
		d.trouble = nil
		return to
	})}
}

// notSaved is told where an entry could not be written.
func (d *Diary) notSaved(at leaves.Link) *trouble {
	title, called := d.App.Called, d.App.Called
	if e, of := d.One(at.ID); of {
		title, called = d.SortOf(e.Sort).Title, d.Called(e)
	}
	return &trouble{
		at: at, lost: true, title: title, what: "This could not be saved",
		facts: [][2]string{{"Entry", called}, {"Why", "the tablet would not write the file"}},
		says:  []string{"What you entered is still here and stays on the screen until it is saved.", "Everything saved before is as it was."},
		foot: []leaves.Button{d.over("Go back to it", at), {Label: "Try again", Act: leaves.Write(func() leaves.Link {
			d.trouble = nil
			d.save(at)
			return at
		})}},
	}
}

// IsKept says that an entry is among those kept: a new one nothing is entered of is not.
func (d *Diary) IsKept(e record.Entry) bool { return e.No != d.fresh.No }

// Deleting is the button that asks before an entry is deleted; there is none for one that is not kept.
func (d *Diary) Deleting(e record.Entry) []leaves.Button {
	if !d.IsKept(e) {
		return nil
	}
	return []leaves.Button{way("Delete", d.Link(RemoveView, e.No, ""))}
}

// goes is what is deleted with an entry.
func (d *Diary) goes(e record.Entry) (out [][2]string) {
	sort := d.SortOf(e.Sort)
	add := func(name, says string, is bool) {
		if is {
			out = append(out, [2]string{name, says})
		}
	}
	said := map[string][]string{}
	for _, f := range sort.Fields {
		what := "What you chose"
		switch f.Kind {
		case record.Day:
			continue // its day stands over the page
		case record.Written, record.Short:
			what = "What you wrote"
		case record.Figure:
			what = "What you measured"
		}
		if !f.Of(e).Empty() {
			said[what] = append(said[what], lowered(f.Name))
		}
	}
	for _, what := range []string{"What you wrote", "What you measured", "What you chose"} {
		add(what, named(said[what]), len(said[what]) > 0)
	}
	add(sort.Marks, strings.Join(e.Marks, ", "), len(e.Marks) > 0)
	add("What went in", Count(len(e.Lines), "ingredient", "ingredients"), len(e.Lines) > 0)
	add("Its log", Count(len(e.Log), "temperature", "temperatures"), len(e.Log) > 0)
	notes, err := d.Books.Read(key(e.No))
	if err != nil {
		d.Log.Printf("reading the notes of an entry: %v", err)
	}
	add("Its notes", Count(notes.Written(), "page", "pages"), notes.Written() > 0)
	return out
}

// named are some names in a sentence, the first few of many.
func named(of []string) string {
	const most = 5
	if len(of) > most {
		of = append(of[:most-1:most-1], Count(len(of)-most+1, "more", "more"))
	}
	return leaves.Joined(of)
}

// small are numbers as a sentence has them.
var small = []string{"", "", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten"}

// stays is what is left when an entry goes.
func (d *Diary) stays(e record.Entry) string {
	var out []string
	for _, s := range d.Sorts {
		n := len(d.All(s.ID))
		other, others := "your "+s.One, "your "+s.Many
		if s.ID == e.Sort {
			if n--; n > 1 && n < len(small) {
				others = "your " + small[n] + " other " + s.Many
			} else {
				other, others = "your other "+s.One, "your "+strconv.Itoa(n)+" other "+s.Many
			}
		}
		switch {
		case n == 1:
			out = append(out, other)
		case n > 1:
			out = append(out, others)
		}
	}
	if len(out) == 0 {
		return "There is nothing else: this is all you wrote down."
	}
	return capital(leaves.Joined(out)) + "."
}

func (d *Diary) removal(e record.Entry) leaves.Leaf {
	sort := d.SortOf(e.Sort)
	out := d.Leaf("Delete it?", "", leaves.Button{}, way("No, keep it", d.Page(e)), leaves.Button{Label: "Yes, delete it", Act: leaves.Write(func() leaves.Link { return d.remove(e) })})
	name := leaves.Name{Name: d.Dated(e)}
	if by := d.Entitled(e, record.Said(e)); len(by.Hand) > 0 {
		name = by
	}
	blocks := []leaves.Block{name}
	if goes := d.goes(e); len(goes) > 0 {
		blocks = append(blocks, leaves.Bar{Title: "Goes with it"}, leaves.Told{Parts: goes})
	}
	out.Middle = leaves.Button{Label: "List", Act: leaves.To(d.listOf(sort))}
	return Both(out, append(blocks, leaves.Bar{Title: "Stays"}, Said(d.stays(e)), Loud("It cannot be brought back unless it is in a copy. A copy never holds the pages under Notes."))...)
}

func (d *Diary) remove(e record.Entry) leaves.Link {
	here := d.Link(RemoveView, e.No, "")
	if _, removed := d.kept.Remove(e); !removed {
		d.trouble = &trouble{
			at: here, title: "Delete it?", what: "This could not be deleted",
			facts: [][2]string{{"Entry", d.Called(e)}, {"Why", "the tablet would not write the file"}},
			says:  []string{"The entry and its notes are as they were."},
			foot:  []leaves.Button{d.over("Go back to it", d.Page(e))},
		}
		return here
	}
	return d.listOf(d.SortOf(e.Sort))
}

// First is the page before anything is written down: ways are what may be begun.
func (d *Diary) First(middle leaves.Button, ways []leaves.Item, foot ...leaves.Button) leaves.Leaf {
	const low, most = 120, 170
	rows := leaves.Items{Rows: ways, Low: low, Most: most}
	blocks := []leaves.Block{leaves.Name{Name: "Nothing written down yet"}, rows,
		Said("Write with the pen wherever there is a box; every box may stay empty. What you write stays on this tablet until you delete it, through every update.")}
	if d.Lost() {
		blocks = slices.Insert(blocks, 1, leaves.Block(Loud(NotRead)))
	}
	out := d.Leaf(d.App.Called, "", middle, foot...)
	out.Middle = middle // there is no way home from home
	return Both(out, blocks...)
}

// Homeward is the way back to the page the diary opens on.
func (d *Diary) Homeward() leaves.Button { return way(cmp.Or(d.Short, d.App.Called), d.Home()) }
