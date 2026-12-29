package records

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/leafkit/ledger"
)

func write(t *testing.T, path, words string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(words), 0o600); err != nil {
		t.Fatal(err)
	}
}

// Every entry is as it was entered after a restart, handwriting included; the number of one removed is not
// given again.
func TestEntriesAfterARestart(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "mine.json")
	s, all := At(path), ledger.Full()
	if none, err := s.Read(); none != nil || err != nil {
		t.Fatalf("before the first: %v, %v", none, err)
	}
	if err := s.Write(all); err != nil {
		t.Fatal(err)
	}
	if err := s.Write(all[:4]); err != nil {
		t.Fatal(err)
	}
	after := At(path)
	if got, err := after.Read(); err != nil || !reflect.DeepEqual(got, all[:4]) {
		t.Errorf("after a restart: %+v, %v", got, err)
	}
	if after.Highest() != 6 {
		t.Errorf("the highest number was %d", after.Highest())
	}
}

// A file that is damaged or holds what nobody can have entered is set aside whole; a new one takes its place.
func TestAFileThatCannotBeRead(t *testing.T) {
	t.Parallel()
	const day = `"Sort":"batch","Day":{"Year":2026,"Month":3,"Day":4}`
	for name, words := range map[string]string{
		"cut short":         `{"Format":1,"State":{"Highest":1,"Entries":[{"Num`,
		"a later version":   `{"Format":2,"State":{"Highest":1}}`,
		"of another kind":   `{"Format":1,"State":{"Entries":[1]}}`,
		"no number":         `{"Format":1,"State":{"Entries":[{` + day + `}]}}`,
		"two of one number": `{"Format":1,"State":{"Entries":[{"Number":1,` + day + `},{"Number":1,` + day + `}]}}`,
		"no handwriting":    `{"Format":1,"State":{"Entries":[{"Number":1,` + day + `,"Words":{"name":{"Strokes":[{"Pen":99}]}}}]}}`,
	} {
		path := filepath.Join(t.TempDir(), "mine.json")
		write(t, path, words)
		s := At(path)
		if _, err := s.Read(); err == nil {
			t.Errorf("%s: read", name)
		}
		if err := s.Write(ledger.Full()); err != nil {
			t.Errorf("%s: a new file: %v", name, err)
		}
		if old, err := os.ReadFile(path + statefile.AsideExt); err != nil || string(old) != words {
			t.Errorf("%s: set aside is %q, %v", name, old, err)
		}
	}
}

// A save that fails is told and leaves the highest number as it was.
func TestASaveThatFails(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "file")
	write(t, file, "")
	s := At(filepath.Join(file, "mine.json"))
	if err := s.Write(ledger.Full()); err == nil || s.Highest() != 0 {
		t.Errorf("%v; the highest is %d", err, s.Highest())
	}
}

func copies(t *testing.T) (Copies, string) {
	t.Helper()
	in := filepath.Join(t.TempDir(), "copies")
	return CopiesIn(in, "Ledger", &testkit.Log{}), in
}

// A copy is read back as it was written, its tables beside it; the latest day is first and no other folder
// is one.
func TestCopies(t *testing.T) {
	t.Parallel()
	c, in := copies(t)
	if days, err := c.Days(); days != nil || err != nil {
		t.Errorf("with no folder there are %v, %v", days, err)
	}
	all := ledger.Full()
	tables := []diary.Table{{File: "tastings.csv", Rows: [][]string{{"Number", "Name"}, {"1", "Dark, plain"}}}}
	for _, day := range []int{-1, 0} {
		if err := c.Write(ledger.Today.AddDays(day), all, tables); err != nil {
			t.Fatal(err)
		}
	}
	write(t, filepath.Join(in, "2026-02-02", "other.txt"), "")
	write(t, filepath.Join(in, "logs", diary.EntriesFile), "")
	days, err := c.Days()
	if err != nil || !reflect.DeepEqual(days, []string{"2026-03-14", "2026-03-13"}) {
		t.Fatalf("the days are %v, %v", days, err)
	}
	if got, broken := c.Read(days[0]); broken != nil || !reflect.DeepEqual(got, all) {
		t.Errorf("read is %+v, %+v", got, broken)
	}
	if raw, err := os.ReadFile(filepath.Join(in, days[0], "tastings.csv")); err != nil || !strings.Contains(string(raw), `1,"Dark, plain"`) {
		t.Errorf("the table is %q, %v", raw, err)
	}
	if c.Where() != filepath.ToSlash(in) {
		t.Errorf("they are in %s", c.Where())
	}
	if err := c.Write(ledger.Today, nil, nil); err != nil {
		t.Fatal(err)
	}
	if got, broken := c.Read(days[0]); len(got) != 0 || broken != nil {
		t.Errorf("a copy of nothing is %+v, %+v", got, broken)
	}
}

// What is wrong with a file is said with its line, what is there and what was wanted.
func TestCopiesThatAreBroken(t *testing.T) {
	t.Parallel()
	c, in := copies(t)
	if err := c.Write(ledger.Today, ledger.Full(), nil); err != nil {
		t.Fatal(err)
	}
	const day = "2026-03-14"
	path := filepath.Join(in, day, diary.EntriesFile)
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	whole := string(raw)
	lines := strings.SplitAfter(whole, "\n")
	for name, of := range map[string]struct {
		words string
		want  diary.Broken
	}{
		"cut short":       {strings.Join(lines[:3], "") + `{"Num`, diary.Broken{Where: "line 4", Wanted: "the rest of an entry"}},
		"a slip":          {strings.Replace(whole, lines[2], "what\n", 1), diary.Broken{Where: "line 3", Wanted: "the rest of an entry"}},
		"another app's":   {strings.Replace(whole, "Ledger", "Other", 1), diary.Broken{Where: "line 1", Found: "a file of another kind", Wanted: "a copy written by Ledger"}},
		"a later form":    {strings.Replace(whole, `"Format":1`, `"Format":2`, 1), diary.Broken{Where: "line 1", Found: "a copy of form 2", Wanted: "form 1, which this Ledger reads"}},
		"no such entries": {strings.Replace(whole, `"Number":1`, `"Number":0`, 1), diary.Broken{Found: "an entry that could not have been written down", Wanted: "entries as Ledger writes them"}},
	} {
		write(t, path, of.words)
		of.want.File = diary.EntriesFile
		if got, broken := c.Read(day); got != nil || broken == nil || *broken != of.want {
			t.Errorf("%s: %+v, %+v", name, got, broken)
		}
	}
	if _, broken := c.Read("2020-01-01"); broken == nil || broken.Found == "" {
		t.Errorf("one that is not there: %+v", broken)
	}
}

// A file far larger than anybody writes is not read at all.
func TestAFileTooLarge(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "large.csv")
	write(t, path, "")
	if err := os.Truncate(path, mostBytes+1); err != nil {
		t.Fatal(err)
	}
	if raw, broken := Open(path, &testkit.Log{}); raw != nil || broken == nil || broken.Wanted != "64 MB at the most" {
		t.Errorf("it is %d long, %+v", len(raw), broken)
	}
}

// A copy that cannot be written says so.
func TestACopyThatFails(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "file")
	write(t, file, "")
	c := CopiesIn(file, "Ledger", &testkit.Log{})
	for _, tables := range [][]diary.Table{nil, {{File: "a.csv"}}} {
		if err := c.Write(ledger.Today, []record.Entry{}, tables); err == nil {
			t.Error("it is written")
		}
	}
}
