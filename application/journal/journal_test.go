package journal

import (
	"errors"
	"slices"
	"testing"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/testkit"
)

var errFull = errors.New("no room")

// meal is an entry made up for the tests.
type meal struct {
	ID   int
	Date dates.Date
	Of   string
}

func (m meal) Number() int         { return m.ID }
func (m meal) Numbered(n int) meal { m.ID = n; return m }
func (m meal) On() dates.Date      { return m.Date }

// drawer keeps meals in memory.
type drawer struct {
	all         []meal
	read, write error
}

func (d *drawer) Read() ([]meal, error) { return d.all, d.read }

func (d *drawer) Write(all []meal) error {
	if d.write == nil {
		d.all = all
	}
	return d.write
}

var today = dates.Date{Year: 2026, Month: 12, Day: 22}

type kit struct {
	*Journal[meal]
	drawer *drawer
	books  *testkit.Numbered
	log    *testkit.Log
}

func (k *kit) open() { k.Journal = Open(k.drawer, k.books, k.log) }

func opened(all ...meal) *kit {
	k := &kit{drawer: &drawer{all: all}, books: &testkit.Numbered{}, log: &testkit.Log{}}
	k.open()
	return k
}

func numbers(all []meal) (out []int) {
	for _, m := range all {
		out = append(out, m.ID)
	}
	return out
}

// The latest day comes first, of one day the one kept last; an entry changed
// keeps its number.
func TestEntriesAreKeptInOrder(t *testing.T) {
	t.Parallel()
	k := opened()
	for _, m := range []meal{{Date: today, Of: "bread"}, {Date: today.AddDays(-1), Of: "soup"}, {Date: today, Of: "cake"}} {
		if _, note, saved := k.Keep(m, today); !saved || note != NoteSaved {
			t.Fatalf("keeping says %q", note)
		}
	}
	k.open()
	if got := numbers(k.Entries()); !slices.Equal(got, []int{3, 1, 2}) {
		t.Errorf("the order is %v", got)
	}
	soup := k.Entries()[2]
	soup.Date = today.AddDays(-2)
	if kept, _, _ := k.Keep(soup, today); kept != soup || k.Entries()[2] != soup || len(k.Entries()) != 3 {
		t.Errorf("changed it is %+v among %+v", kept, k.Entries())
	}
}

// An entry goes with its notebook. One whose notebook stays leaves its number
// taken.
func TestAnEntryGoesWithItsNotebook(t *testing.T) {
	t.Parallel()
	k := opened(meal{ID: 4, Date: today}, meal{ID: 5, Date: today})
	for _, n := range []int{4, 5} {
		if err := k.books.Write(n, ink.NewBook()); err != nil {
			t.Fatal(err)
		}
	}
	if note, removed := k.Remove(k.Entries()[1]); !removed || note != NoteRemoved || !slices.Equal(k.books.Names(), []int{5}) {
		t.Errorf("removing says %q and leaves %v", note, k.books.Names())
	}
	k.books.Set(nil, nil, errFull)
	if _, removed := k.Remove(k.Entries()[0]); !removed || !k.log.Says("removing a notebook: "+errFull.Error()) {
		t.Error("a notebook that stays is not logged")
	}
	if kept, _, _ := k.Keep(meal{Date: today}, today); kept.ID != 6 {
		t.Errorf("the next one has the number %d", kept.ID)
	}
}

// What cannot be written leaves the journal as it was.
func TestAnEntryThatIsNotKept(t *testing.T) {
	t.Parallel()
	k := opened(meal{ID: 1, Date: today})
	if _, note, saved := k.Keep(meal{Date: today.AddDays(1)}, today); saved || note != NoteFuture {
		t.Errorf("tomorrow says %q", note)
	}
	k.drawer.write = errFull
	if _, note, saved := k.Keep(meal{Date: today}, today); saved || note != NoteNotKept {
		t.Errorf("a full disk says %q", note)
	}
	if note, removed := k.Remove(k.Entries()[0]); removed || note != NoteNotKept || len(k.Entries()) != 1 {
		t.Errorf("removing from a full disk says %q", note)
	}
	if !k.log.Says("saving the journal: " + errFull.Error()) {
		t.Error("the log lacks the reason")
	}
}

// An entry put is there whatever comes of writing it, a new one with the next number.
func TestAnEntryPutStaysWhenItCannotBeWritten(t *testing.T) {
	t.Parallel()
	k := opened(meal{ID: 1, Date: today, Of: "soup"})
	k.drawer.write = errFull
	k.Put(meal{ID: 1, Date: today, Of: "stew"})
	k.Put(meal{ID: k.Next(), Date: today, Of: "bread"})
	if note, saved := k.Save(); saved || note != NoteNotKept || !k.Unsaved() || len(k.Entries()) != 2 || k.Entries()[1].Of != "stew" {
		t.Errorf("a full disk says %q and leaves %+v", note, k.Entries())
	}
	k.drawer.write = nil
	if _, saved := k.Save(); !saved || k.Unsaved() || len(k.drawer.all) != 2 {
		t.Errorf("then %+v are written", k.drawer.all)
	}
}

func TestAJournalThatCannotBeRead(t *testing.T) {
	t.Parallel()
	k := opened(meal{ID: 1, Date: today})
	k.drawer.read = errFull
	if k.open(); !k.Lost() || len(k.Entries()) != 0 || !k.log.Says("the journal: "+errFull.Error()) {
		t.Errorf("it has %v and is lost: %v", k.Entries(), k.Lost())
	}
	if k.Keep(meal{Date: today}, today); k.Lost() {
		t.Error("it is still lost once another is kept")
	}
}

func TestACopy(t *testing.T) {
	t.Parallel()
	k, to := opened(), &testkit.Table{}
	if note := k.Copy(to, [][]string{{"date"}}); note != "A copy is at "+testkit.CopyPath || len(to.Rows) != 1 {
		t.Errorf("copying says %q with %v", note, to.Rows)
	}
	to.Err = errFull
	if note := k.Copy(to, nil); note != NoteNotCopied || !k.log.Says("copying the journal: "+errFull.Error()) {
		t.Errorf("a copy that failed says %q", note)
	}
}
