package diary_test

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit/leafkit"
	"remarkablepro-common/testkit/leafkit/ledger"
)

// reader is somebody on the first page of a ledger with some entries.
type reader struct {
	leafkit.Reader
	*ledger.Book
}

func open(t *testing.T, all ...record.Entry) *reader {
	t.Helper()
	b := ledger.Open(&ledger.Store{All: all}, &ledger.Copies{})
	return &reader{leafkit.Reader{TB: t, Book: b, At: b.Home()}, b}
}

// at puts the reader on the page of an entry.
func (r *reader) at(no int) *reader {
	r.Helper()
	e, has := r.Numbered(no)
	if !has {
		r.Fatalf("there is no %d", no)
	}
	r.At = r.Page(e)
	return r
}

// Leaf is the page the reader is on.
func (r *reader) Leaf() leaves.Leaf { return r.Reader.Leaf() }

func (r *reader) entry(no int) record.Entry { e, _ := r.Numbered(no); return e }

// kept is an entry as the store has it.
func (r *reader) kept(no int) (record.Entry, bool) {
	i := slices.IndexFunc(r.Store.All, func(e record.Entry) bool { return e.No == no })
	if i < 0 {
		return record.Entry{}, false
	}
	return r.Store.All[i], true
}

// Every page a tap leads to is there with whose it is.
func TestEveryPageIsThere(t *testing.T) {
	leafkit.Walk{Book: ledger.Open(&ledger.Store{All: ledger.Full()}, &ledger.Copies{}), Least: 60}.Everywhere(t)
}

// A new tasting is kept once something of it is entered; the first page begins one.
func TestTheFirstEntry(t *testing.T) {
	t.Parallel()
	r := open(t)
	r.Sees("Nothing written down yet", "through every update").Tap("New tasting")
	if len(r.Store.All) != 0 || r.Offers("Delete") {
		t.Error("an empty one is kept")
	}
	r.Tap("Its name").Types("plain dark")
	if e, has := r.kept(1); !has || e.Words[diary.Name].Typed != "Plain dark" || e.Day != ledger.Today {
		t.Errorf("kept is %+v", r.Store.All)
	}
	r.Rates(4).Tap("Clear Its name")
	if e, _ := r.kept(1); e.Rating != 4 || !e.Words[diary.Name].Empty() {
		t.Errorf("kept is %+v", e)
	}
	r.Rates(0).Tap("Lot").Types("7").Tap("Lot").Types("")
	if _, has := r.kept(1); !has {
		t.Error("one that was kept is gone once it is emptied")
	}
}

// One that is emptied before anything was kept of it is still a new one.
func TestANewOneLeftEmpty(t *testing.T) {
	t.Parallel()
	r := open(t)
	r.Tap("New tasting", "Its name").Types("").Rates(0)
	if len(r.Store.All) != 0 {
		t.Errorf("kept is %+v", r.Store.All)
	}
}

// Each kind of field is entered on its own page: letters, a figure within its limits, a choice, a day.
func TestEachKindOfField(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...).at(1)
	r.Tap("Lot").Types("ab-7")
	r.Tap("Cocoa").Sees("From 1 to 100.", "Cocoa, %").Types("85")
	if r.At != r.Page(r.entry(1)) {
		t.Errorf("a figure that was set leads to %v", r.At)
	}
	r.Tap("Kind").Sees("As the wrapper says.").Tap("Milk", "Done")
	r.Tap("Origin").Sees("Countries", "1 to 36 of 52").Tap("Bia")
	r.Tap("Tasted on", "Day down", "Month down", "Year down", "Done")
	e, _ := r.kept(1)
	if e.Facts["lot"] != "Ab-7" || e.Facts["cocoa"] != "85" || e.Facts["kind"] != "Milk" || e.Facts["origin"] != "Bia" || record.Said(e) != "12 February 2025" {
		t.Errorf("kept is %+v", e)
	}
	r.Tap("Origin", "Write another").Types("Nowhere").Tap("Origin").Sees("You wrote: Nowhere.").Tap("Leave it empty")
	r.Tap("Tasted on", "Today")
	if r.Offers("Day up") {
		t.Error("a day later than today is offered")
	}
	if e, _ := r.kept(1); e.Facts["origin"] != "" || e.Day != ledger.Today {
		t.Errorf("kept is %+v", e)
	}
}

// What is typed and left stays as it was; a figure past its limits cannot be set.
func TestWhatIsNotSet(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...).at(1)
	r.Tap("Cocoa")
	pad := func() leaves.Pad { return r.Leaf().Wide[1].Blocks[0].(leaves.Pad) }
	r.Do(pad().Types("0"))
	if !r.Sees("700").Misses("Set it").Offers("Leave it as it was") {
		t.Error("it cannot be left")
	}
	r.Tap("Leave it as it was", "Cocoa").Sees("70").Misses("700")
}

// A page of an entry or a field that is not there is none.
func TestPagesThatAreNotThere(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...)
	for _, at := range []leaves.Link{
		r.Link(diary.TypeView, 99, diary.Name), r.Link(diary.TypeView, 1, "nothing"), r.Link(diary.FigureView, 1, "nothing"), r.Link(diary.ChoiceView, 1, "lot"), r.Link(diary.DayView, 1, "nothing"),
		r.Link(diary.LineView, 4, "9"), r.Link(diary.LineView, 4, "x"), r.Link(diary.CostView, 1, ""), r.Link(diary.ScaleView, 4, "9"), r.Link(diary.ComingView, 0, ""), r.Link("nothing", 1, ""), r.Link("nothing", 0, ""),
	} {
		if _, has := r.Book.Leaf(at, nil); has {
			t.Errorf("%v is a page", at)
		}
	}
	if s := r.SortOf("nothing"); s.ID != "" {
		t.Errorf("there is a sort %+v", s)
	}
}

// What the pen writes is kept under the box's name; words for an entry that is gone are nobody's.
func TestWritingWithThePen(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...).at(1)
	r.Writes("Taste", ledger.Stroke(1, 1))
	if e, _ := r.kept(1); len(e.Words["taste"].Strokes) != 1 {
		t.Errorf("kept is %+v", e.Words)
	}
	r.Put("99/name", ink.Words{Typed: "x"})
	if r.Keep() || r.Penned(ledger.Mine+1) || !r.Penned(ledger.Mine) {
		t.Error("words were kept for nobody")
	}
}

// What cannot be saved is told on whichever page of the diary the reader is, stays entered and is saved by
// another try.
func TestASaveThatFails(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...).at(1)
	r.Store.Err = ledger.ErrFull
	r.Rates(1).Sees("This could not be saved", "Plain dark").Tap("Try again").Sees("This could not be saved")
	r.At = r.Home()
	r.Sees("This could not be saved").Tap("Go back to it")
	if r.At != r.Page(r.entry(1)) {
		t.Errorf("it goes back to %v", r.At)
	}
	r.Put("1/name", ink.Words{Typed: "Other"})
	if !r.Keep() || r.Keep() {
		t.Error("words that could not be saved are told wrongly")
	}
	r.Store.Err = nil
	r.Tap("Try again")
	if e, _ := r.kept(1); e.Rating != 1 || e.Words[diary.Name].Typed != "Other" {
		t.Errorf("kept is %+v", e)
	}
}

// What was written before and cannot be read is said to be kept beside the new one.
func TestAnOldFileThatCannotBeRead(t *testing.T) {
	t.Parallel()
	b := ledger.Open(&ledger.Store{ReadErr: ledger.ErrFull}, &ledger.Copies{})
	r := leafkit.Reader{TB: t, Book: b, At: b.Home()}
	r.Sees(diary.NotRead)
}

// Before anything is deleted it is said what goes with it and what stays; its notes go too.
func TestDeleting(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...).at(1)
	if err := r.Notes.Write("mine-1", ink.NewBook()); err != nil {
		t.Fatal(err)
	}
	r.Notes.Set(ledger.ErrFull, nil, nil)
	r.Tap("Delete").Sees("Plain dark, 13 March 2026", "taste", "berry, honey", "Your two other tastings, your recipe and your batches.")
	r.Store.Err = ledger.ErrFull
	r.Tap("Yes, delete it").Sees("This could not be deleted").Tap("Go back to it", "Delete")
	r.Store.Err = nil
	r.Tap("Yes, delete it")
	if _, has := r.kept(1); has || r.At.View != ledger.Listed {
		t.Errorf("it is still there; the reader is at %v", r.At)
	}
	if names := r.Notes.Names(); len(names) != 0 {
		t.Errorf("there are still the notes %q", names)
	}
}

// A field keeps its great I in the middle of a sentence.
func TestWhatISaw(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...)
	i := slices.IndexFunc(r.Sorts, func(s diary.Sort) bool { return s.ID == ledger.Tasting })
	fields := slices.Clone(r.Sorts[i].Fields)
	at := slices.IndexFunc(fields, func(f record.Field) bool { return f.Name == "Taste" })
	fields[at].Name = "What I Saw"
	r.Sorts = slices.Clone(r.Sorts)
	r.Sorts[i].Fields = fields
	r.at(1).Tap("Delete").Sees("what I saw")
}

// The notes go by whoever else knows of them where there is one. The last entry of all leaves nothing.
func TestDeletingTheLast(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()[4])
	var gone string
	r.Unwrites(func(key string) error { gone = key; return nil })
	r.at(5).Tap("Delete").Sees("There is nothing else", "2 ingredients", "2 temperatures").Tap("Yes, delete it")
	if gone != "mine-5" || !r.Empty() {
		t.Errorf("the notes %q went", gone)
	}
}

// A number is never given twice: not that of one deleted, nor that of notes left behind.
func TestNumbersAreGivenOnce(t *testing.T) {
	t.Parallel()
	b := ledger.Open(&ledger.Store{Most: 7}, &ledger.Copies{})
	for _, name := range []string{"mine-9", "mine-x", "sugar"} {
		if err := b.Notes.Write(name, ink.NewBook()); err != nil {
			t.Fatal(err)
		}
	}
	if e := b.Add(record.Entry{Sort: ledger.Tasting}); e.No != 10 {
		t.Errorf("the new one has the number %d", e.No)
	}
}

// One with no typed name is called by its day; a covered name is never shown; one from a copy says so.
func TestWhatAnEntryIsCalled(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...)
	one := r.entry(1)
	from := one
	from.Copied = true
	unnamed := r.entry(3)
	unnamed.Copied = true
	for _, c := range []struct{ got, want string }{
		{r.Called(one), "Plain dark"}, {r.Called(r.entry(2)), "the tasting of 12 March 2026"}, {r.Dated(r.entry(2)), "The tasting of 12 March 2026"},
		{r.Called(from), "Plain dark, from the copy"}, {r.Called(one.With(ledger.Hidden, "Number 3")), "Number 3"}, {r.Kept([]record.Entry{unnamed}, "", r.Opens)[0].Under, "11 March 2026, from the copy"},
		{r.Head(r.entry(3)).Typed, diary.NoName},
	} {
		if c.got != c.want {
			t.Errorf("%q is not %q", c.got, c.want)
		}
	}
	penned := one.Writing(diary.Name, ink.Words{Strokes: []ink.Stroke{{Points: []ink.Point{{X: 1, Y: 1}, {X: 9, Y: 9}}}}})
	if of := r.Listed(penned); of.Typed != "" || len(of.Strokes) != 1 || r.Listed(r.entry(2).Writing(diary.Name, ink.Words{})).Typed != "The tasting of 12 March 2026" {
		t.Errorf("a name by hand is listed as %v", of)
	}
	if rows := r.Kept(r.All(ledger.Recipe), "", r.Opens); rows[0].Most != 0 {
		t.Error("a recipe has a rating")
	}
}

// Two or three are chosen; a fourth takes the place of the first. They stand side by side.
func TestSideBySide(t *testing.T) {
	t.Parallel()
	all := append(ledger.Full(), record.Entry{No: 7, Sort: ledger.Tasting, Day: ledger.Today}.Writing(diary.Name, ink.Words{Typed: "Fourth"}))
	r := open(t, all...)
	r.Tap("Side by side").Sees("0 chosen").Misses("Put them side by side").Tap("Plain dark", "Fourth").Sees("2 chosen").Tap("Plain dark").Sees("1 chosen").Tap("Plain dark")
	r.At = r.Picking(ledger.Tasting, "2,3,7")
	r.Tap("Plain dark")
	if r.At.With != "3,7,1" {
		t.Errorf("chosen are %s", r.At.With)
	}
	r.Tap("Put them side by side").Sees("Rating", "Plain dark", "Fourth", "70%")
	few := open(t, all[0])
	few.Tap("Side by side").Sees("Two are needed", "two tastings")
}

// Every page says whose it is and that nothing leaves the tablet.
func TestWhoseItIs(t *testing.T) {
	t.Parallel()
	r := open(t, ledger.Full()...)
	if c := r.Leaf().Credit; !strings.Contains(c, "Ledger has not checked it") || !strings.Contains(c, diary.Stays) {
		t.Errorf("it is credited to %q", c)
	}
}
