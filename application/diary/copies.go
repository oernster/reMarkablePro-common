package diary

import (
	"fmt"
	"slices"
	"strconv"
	"time"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
)

// The pages of a copy: written out and brought in.
const (
	CopyView   = "copy"
	ComingView = "coming"
)

// EntriesFile is the file of a copy that a copy is brought in from.
const EntriesFile = "entries.json"

// DayFolder is how the folder of a day is called.
const DayFolder = "2006-01-02"

// Table is a file of a copy with its rows, heads first.
type Table struct {
	File string
	Rows [][]string
}

// Broken is what is wrong with a file that cannot be taken in: where in it that is, what is there and what
// was wanted; empty where that is not known.
type Broken struct{ File, Where, Found, Wanted string }

// Facts are what is known of it as a page has them.
func (b Broken) Facts() (out [][2]string) {
	for _, f := range [][2]string{{"File", b.File}, {"Where", b.Where}, {"What is there", b.Found}, {"What is wanted", b.Wanted}} {
		if f[1] != "" {
			out = append(out, f)
		}
	}
	return out
}

// Copies are the copies on the tablet, a folder for each day.
type Copies interface {
	// Where is the folder they are in.
	Where() string
	Write(day dates.Date, all []record.Entry, tables []Table) error
	// Days are the copies there are, the latest first.
	Days() ([]string, error)
	// Read is what a copy holds; Broken says why it cannot be read.
	Read(day string) ([]record.Entry, *Broken)
}

// copied is what was written out last, when.
type copied struct {
	on dates.Date
	n  int
}

// brought is a copy that was read: what it holds; else what is wrong with it.
type brought struct {
	day    string
	days   int // there are so many copies
	all    []record.Entry
	broken *Broken
}

func (d *Diary) tables() (out []Table) {
	for _, s := range d.Sorts {
		if s.File != "" {
			out = append(out, d.table(s))
		}
		if s.Logged {
			out = append(out, d.logs(s))
		}
	}
	return out
}

// byHand stands in a table for what was drawn by the pen.
const byHand = "by hand"

func cell(w ink.Words) string {
	if len(w.Strokes) > 0 {
		return byHand
	}
	return w.Typed
}

func (d *Diary) table(s Sort) Table {
	heads := []string{"Number", "Day"}
	for _, f := range s.Fields {
		if f.Kind != record.Day {
			heads = append(heads, f.Name)
		}
	}
	extra := func(on bool, head string) {
		if on {
			heads = append(heads, head)
		}
	}
	extra(s.Rated, "Rating")
	extra(s.Marks != "", s.Marks)
	extra(d.weighs(s), "What went in")
	out := Table{File: s.File, Rows: [][]string{heads}}
	for _, e := range d.All(s.ID) {
		row := []string{strconv.Itoa(e.No), e.Day.Format(DayFolder)}
		for _, f := range s.Fields {
			if f.Kind != record.Day {
				row = append(row, cell(f.Of(e)))
			}
		}
		if s.Rated {
			rating := ""
			if e.Rating > 0 {
				rating = strconv.Itoa(e.Rating)
			}
			row = append(row, rating)
		}
		if s.Marks != "" {
			row = append(row, leaves.Joined(e.Marks))
		}
		if d.weighs(s) {
			row = append(row, SaysLines(e))
		}
		out.Rows = append(out.Rows, row)
	}
	return out
}

// weighs says that entries of a sort have ingredients.
func (d *Diary) weighs(s Sort) bool { return s.ID == d.Recipes.Sort || s.ID == d.Recipes.Batch }

// LogsFile is the table of all the logs.
const LogsFile = "logs.csv"

func (d *Diary) logs(s Sort) Table {
	out := Table{File: LogsFile, Rows: [][]string{{"Number", "Name", "Minute", "Celsius"}}}
	for _, e := range d.All(s.ID) {
		for _, r := range e.Log {
			out.Rows = append(out.Rows, []string{strconv.Itoa(e.No), cell(e.Words[Name]), short(r.Minute), short(r.Celsius)})
		}
	}
	return out
}

// copying is the page that writes a copy.
func (d *Diary) copying() leaves.Leaf {
	facts := leaves.Facts{Rows: [][2]string{{"Where", d.Copies.Where()}, {"In a folder of its day", d.Today().Format(DayFolder)}, {"All of it", EntriesFile}}}
	for _, s := range d.Sorts {
		if s.File != "" {
			facts.Rows = append(facts.Rows, [2]string{capital(s.Many), s.File})
		}
		if s.Logged {
			facts.Rows = append(facts.Rows, [2]string{"Logs", LogsFile})
		}
	}
	left := []leaves.Block{leaves.Bar{Title: "What is written"}, facts}
	if d.copied.n > 0 && d.copied.on == d.Today() {
		left = append(left, leaves.Big{Label: "Written today", Value: entries(d.copied.n), Fill: leaves.Green})
	}
	var foot []leaves.Button
	if !d.Empty() {
		foot = append(foot, leaves.Button{Label: "Write a copy", Act: leaves.Write(d.writeCopy)})
	}
	return TwoAcross(d.Leaf("A copy", "", leaves.Button{}, append(foot, d.Bringing())...), 1, left, []leaves.Block{
		leaves.Bar{Title: "Good to know"},
		Said("A copy is files on this tablet. Nothing is sent anywhere. Fetch them over the cable when you like."),
		Said("Handwriting goes into the first file as lines drawn by the pen. The tables say 'by hand' in its place, since a table holds no drawing."),
		Said("The pages under Notes are not part of a copy."),
		Said("A second copy on one day takes the place of the first. Copies of other days stay."),
	})
}

func entries(n int) string { return Count(n, "entry", "entries") }

func (d *Diary) writeCopy() leaves.Link {
	here, all := d.Link(CopyView, 0, ""), d.kept.Entries()
	if err := d.Copies.Write(d.Today(), all, d.tables()); err != nil {
		d.Log.Printf("writing a copy: %v", err)
		d.trouble = &trouble{
			at: here, title: "A copy", what: "The copy could not be written",
			facts: [][2]string{{"Where", d.Copies.Where()}, {"Why", "the tablet would not write the files"}},
			says:  []string{"What you wrote down is as it was."},
			foot:  []leaves.Button{d.over("Leave it", here)},
		}
		return here
	}
	d.copied = copied{on: d.Today(), n: len(all)}
	return here
}

// Bringing is the button that looks at the latest copy.
func (d *Diary) Bringing() leaves.Button {
	return leaves.Button{Label: "Bring a copy in", Act: d.looks("")}
}

// looks reads a copy: the one after a day, the latest where that is the last or none is given.
func (d *Diary) looks(after string) leaves.Act {
	return leaves.Write(func() leaves.Link {
		days, err := d.Copies.Days()
		if err != nil {
			d.Log.Printf("the copies: %v", err)
		}
		d.brought = &brought{days: len(days)}
		if len(days) > 0 {
			d.brought.day = days[(slices.Index(days, after)+1)%len(days)]
			d.brought.all, d.brought.broken = d.Copies.Read(d.brought.day)
		}
		return d.Link(ComingView, 0, "")
	})
}

// again reads the same copy once more.
func (d *Diary) again() leaves.Act {
	return leaves.Write(func() leaves.Link {
		d.brought.all, d.brought.broken = d.Copies.Read(d.brought.day)
		return d.Link(ComingView, 0, "")
	})
}

// came is an entry of a copy with what becomes of it: it is here already as another, differs from one that is
// here or is new.
type came struct {
	record.Entry
	here    int
	differs bool
}

// compared is what a copy holds beside what is kept.
func (d *Diary) compared(all []record.Entry) (out []came) {
	kept := d.kept.Entries()
	for _, e := range all {
		c := came{Entry: e}
		for _, o := range kept {
			if e.Same(o) {
				c.here, c.differs = o.No, false
				break
			}
			c.differs = c.differs || e.Sort == o.Sort && e.Day == o.Day && d.alike(e, o)
		}
		out = append(out, c)
	}
	return out
}

// alike says that two entries go by one name: the one given or what stands for it where none was.
func (d *Diary) alike(e, o record.Entry) bool {
	name, other := e.Words[Name], o.Words[Name]
	if name.Empty() && other.Empty() {
		stands := d.Covers(e)
		return stands != "" && stands == d.Covers(o)
	}
	return name.Same(other)
}

func (d *Diary) coming() (leaves.Leaf, bool) {
	const title = "Bring a copy in"
	b := d.brought
	leave := way("Leave it", d.Link(CopyView, 0, ""))
	switch {
	case b == nil:
		return leaves.Leaf{}, false
	case b.days == 0:
		return d.troubled(&trouble{title: title, what: "There is no copy here", facts: [][2]string{{"Where", d.Copies.Where()}, {"What is wanted", "a folder with " + EntriesFile + " in it"}},
			says: []string{"Put the folder of a copy there over the cable, then try again."}, foot: []leaves.Button{leave, {Label: "Try again", Act: d.looks("")}}}), true
	}
	var other []leaves.Button
	if b.days > 1 {
		other = []leaves.Button{{Label: "Another copy", Act: d.looks(b.day)}}
	}
	if b.broken != nil {
		return d.troubled(&trouble{title: title, what: "This copy is not whole", facts: b.broken.Facts(),
			says: []string{"Nothing was added and nothing was changed.", "Copy the file to the tablet again, then try once more."},
			foot: slices.Concat([]leaves.Button{leave}, other, []leaves.Button{{Label: "Try again", Act: d.again()}})}), true
	}
	all := d.compared(b.all)
	table, fresh := d.counted(all)
	foot := append([]leaves.Button{leave}, other...)
	says := []leaves.Block{leaves.Bar{Title: "What would happen"}, Loud("Nothing has been added yet."), Said("Those already here are left as they are.")}
	if fresh {
		foot = append(foot, leaves.Button{Label: "Add the new ones", Act: leaves.Write(func() leaves.Link { return d.adds(all) })})
		if words := d.different(all); words != "" {
			says = append(says, Said(words))
		}
		says = append(says, Said("Bringing the same copy in again would add nothing."))
	} else {
		says = append(says, Said("Nothing in it is new: all of it is here."))
	}
	return TwoAcross(d.Leaf(title, "", leaves.Button{}, foot...), 1.25, []leaves.Block{leaves.Bar{Title: "The copy of " + dayOf(b.day), Right: entries(len(all))}, table}, says), true
}

// dayOf is the day that a folder is called by as a page says it; whatever else it is called stays as it is.
func dayOf(folder string) string {
	on, err := time.Parse(DayFolder, folder)
	if err != nil {
		return folder
	}
	return record.Said(record.Entry{Day: dates.Of(on)})
}

// counted is how many of each sort are new, here or different; fresh says that something would be added.
func (d *Diary) counted(all []came) (out leaves.Table, fresh bool) {
	out = leaves.Table{Heads: []string{"In the copy", "New", "Already here", "Different"}, Shares: []float64{1.5, 1, 1.2, 1}, Px: 40, Low: 74, Most: 100}
	row := func(name string, of func(came) bool) {
		var added, here, differs int
		for _, c := range all {
			switch {
			case !of(c):
			case c.here > 0:
				here++
			case c.differs:
				differs++
			default:
				added++
			}
		}
		fresh = fresh || added+differs > 0
		out.Rows = append(out.Rows, []string{name, strconv.Itoa(added), strconv.Itoa(here), strconv.Itoa(differs)})
	}
	for _, s := range d.Sorts {
		row(capital(s.Many), func(c came) bool { return c.Sort == s.ID })
		if s.Logged {
			row("Logs", func(c came) bool { return c.Sort == s.ID && len(c.Log) > 0 })
		}
	}
	return out, fresh
}

// different says what becomes of those that are here with other words; empty where there are none.
func (d *Diary) different(all []came) string {
	var of []came
	for _, c := range all {
		if c.here == 0 && c.differs {
			of = append(of, c)
		}
	}
	if len(of) == 0 {
		return ""
	}
	called := d.Called(of[0].Entry)
	if len(of) == 1 {
		return fmt.Sprintf("One %s is here with other words, '%s'. Yours stays as it is; the other comes in beside it as '%s%s'.", d.SortOf(of[0].Sort).One, called, called, fromTheCopy)
	}
	return fmt.Sprintf("%d entries are here with other words, '%s' among them. Yours stay as they are; the others come in beside them, each marked as from the copy.", len(of), called)
}

// adds has what is new among those kept. An entry that points to another points to it by the number it has
// here.
func (d *Diary) adds(all []came) leaves.Link {
	now := map[int]int{}
	next := d.kept.Next()
	for _, c := range all {
		if now[c.No] = c.here; c.here == 0 {
			now[c.No] = next
			next++
		}
	}
	for _, c := range all {
		if c.here > 0 {
			continue
		}
		e := c.Numbered(now[c.No])
		e.Refs, e.Copied = nil, e.Copied || c.differs
		for what, no := range c.Refs {
			e = e.Linked(what, now[no])
		}
		d.kept.Put(e)
	}
	d.brought = nil
	d.save(d.Home())
	return d.Home()
}
