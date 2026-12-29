package records

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/infrastructure/atomic"
	"remarkablepro-common/infrastructure/table"
)

// mostBytes is the largest file that is read in: far more than anybody writes by hand, far less than the
// tablet holds in memory.
const mostBytes = 64 << 20

// Copies are folders by day in one of their own, each with the entries of an app and its tables.
type Copies struct {
	in, app string
	log     logging.Logger
}

// CopiesIn are those of an app in a folder.
func CopiesIn(path, app string, log logging.Logger) Copies {
	return Copies{in: path, app: app, log: log}
}

// Where is the folder they are in.
func (c Copies) Where() string { return filepath.ToSlash(c.in) }

// head stands before the entries of a copy.
type head struct {
	App    string
	Format int
}

// Write puts a copy in the folder of a day in place of the one there, the entries last: a copy that has them
// is whole. Each entry has a line of its own, so that a fault has a line to name.
func (c Copies) Write(day dates.Date, all []record.Entry, tables []diary.Table) error {
	in := filepath.Join(c.in, day.Format(diary.DayFolder))
	for _, t := range tables {
		if _, err := table.File(filepath.Join(in, t.File)).Copy(t.Rows); err != nil {
			return err
		}
	}
	name, err := json.Marshal(c.app)
	if err != nil {
		return err
	}
	var out bytes.Buffer
	fmt.Fprintf(&out, "{\"App\":%s,\"Format\":%d,\"Entries\":[", name, format)
	for i, one := range wired(all) {
		line, err := json.Marshal(one)
		if err != nil {
			return err
		}
		if i > 0 {
			out.WriteByte(',')
		}
		out.WriteByte('\n')
		out.Write(line)
	}
	out.WriteString("\n]}\n")
	return atomic.Write(filepath.Join(in, diary.EntriesFile), out.Bytes())
}

// Days are the folders that have entries, the latest first; none where there is no folder at all.
func (c Copies) Days() (out []string, err error) {
	in, err := os.ReadDir(c.in)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	for _, of := range in {
		if _, not := time.Parse(diary.DayFolder, of.Name()); not != nil {
			continue
		}
		if _, not := os.Stat(filepath.Join(c.in, of.Name(), diary.EntriesFile)); not == nil {
			out = append(out, of.Name())
		}
	}
	slices.Sort(out)
	slices.Reverse(out)
	return out, err
}

// Read is what a copy holds; Broken says what is wrong with one that is not whole or not of this app.
func (c Copies) Read(day string) ([]record.Entry, *diary.Broken) {
	path := filepath.Join(c.in, day, diary.EntriesFile)
	raw, broken := Open(path, c.log)
	if broken != nil {
		return nil, broken
	}
	broken = &diary.Broken{File: diary.EntriesFile}
	var whose head
	if err := json.Unmarshal(raw, &whose); err != nil {
		c.log.Printf("the copy %s: %v", path, err)
		at := len(raw)
		var syntax *json.SyntaxError
		if errors.As(err, &syntax) {
			at = int(syntax.Offset)
		}
		broken.Where, broken.Wanted = "line "+strconv.Itoa(1+bytes.Count(raw[:min(at, len(raw))], []byte("\n"))), "the rest of an entry"
		return nil, broken
	}
	switch {
	case whose.App != c.app:
		broken.Where, broken.Found, broken.Wanted = "line 1", "a file of another kind", "a copy written by "+c.app
		return nil, broken
	case whose.Format != format:
		broken.Where, broken.Found, broken.Wanted = "line 1", "a copy of form "+strconv.Itoa(whose.Format), "form "+strconv.Itoa(format)+", which this "+c.app+" reads"
		return nil, broken
	}
	var of struct{ Entries wire }
	if err := json.Unmarshal(raw, &of); err != nil {
		c.log.Printf("the copy %s: %v", path, err)
		broken.Found, broken.Wanted = "an entry that could not have been written down", "entries as "+c.app+" writes them"
		return nil, broken
	}
	return of.Entries.entries(), nil
}

// Open reads a file that the reader put on the tablet; Broken says why it cannot be.
func Open(path string, log logging.Logger) ([]byte, *diary.Broken) {
	broken := &diary.Broken{File: filepath.Base(path)}
	info, err := os.Stat(path)
	var raw []byte
	if err == nil && info.Size() > mostBytes {
		broken.Found, broken.Wanted = strconv.FormatInt(info.Size()>>20, 10)+" MB", strconv.Itoa(mostBytes>>20)+" MB at the most"
		return nil, broken
	}
	if err == nil {
		raw, err = os.ReadFile(path)
	}
	if err != nil {
		log.Printf("a file: %v", err)
		broken.Found, broken.Wanted = "a file that cannot be opened", "one that can"
		return nil, broken
	}
	return raw, nil
}
