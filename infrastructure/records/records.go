// Package records keeps what a reader wrote down of their own in one file and copies it out to folders by
// day, from which it is read back in.
package records

import (
	"encoding/json"
	"errors"
	"fmt"

	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/infrastructure/strokes"
)

// format versions the file and a copy.
const format = 1

// ErrDamaged refuses entries that could not have been entered.
var ErrDamaged = errors.New("not entries")

// Store keeps the entries. Only the run loop uses it.
type Store struct {
	kept    *statefile.Own[kept]
	highest int
}

// At keeps them at path.
func At(path string) *Store { return &Store{kept: statefile.NewOwn[kept](path, format)} }

// Read answers the entries kept, none when there is no file. A file that cannot be read is moved aside.
func (s *Store) Read() ([]record.Entry, error) {
	k, err := s.kept.Read()
	if err != nil {
		return nil, err
	}
	s.highest = k.Highest
	return k.Entries.entries(), nil
}

// Write keeps all in place of those before; never over a file that could not be read.
func (s *Store) Write(all []record.Entry) error {
	k := kept{Highest: s.highest, Entries: wired(all)}
	for _, e := range all {
		k.Highest = max(k.Highest, e.No)
	}
	if err := s.kept.Write(k); err != nil {
		return err
	}
	s.highest = k.Highest
	return nil
}

// Highest is the highest number an entry was ever kept with.
func (s *Store) Highest() int { return s.highest }

// The entries as a file has them.
type (
	kept struct {
		Highest int
		Entries wire
	}
	wire  []entry
	entry struct {
		Number int
		Sort   string
		Day    dates.Date
		Rating int                 `json:",omitempty"`
		Words  map[string]words    `json:",omitempty"`
		Facts  map[string]string   `json:",omitempty"`
		Marks  []string            `json:",omitempty"`
		Lines  []record.Ingredient `json:",omitempty"`
		Log    []record.Reading    `json:",omitempty"`
		Refs   map[string]int      `json:",omitempty"`
		Copied bool                `json:",omitempty"`
	}
	words struct {
		Typed   string          `json:",omitempty"`
		Strokes strokes.Strokes `json:",omitempty"`
	}
)

func wired(all []record.Entry) wire {
	out := make(wire, 0, len(all))
	for _, e := range all {
		one := entry{Number: e.No, Sort: e.Sort, Day: e.Day, Rating: e.Rating, Facts: e.Facts, Marks: e.Marks, Lines: e.Lines, Log: e.Log, Refs: e.Refs, Copied: e.Copied}
		for id, w := range e.Words {
			if one.Words == nil {
				one.Words = map[string]words{}
			}
			one.Words[id] = words{Typed: w.Typed, Strokes: w.Strokes}
		}
		out = append(out, one)
	}
	return out
}

func (w wire) entries() (all []record.Entry) {
	for _, one := range w {
		e := record.Entry{No: one.Number, Sort: one.Sort, Day: one.Day, Rating: one.Rating, Facts: one.Facts, Marks: one.Marks, Lines: one.Lines, Log: one.Log, Refs: one.Refs, Copied: one.Copied}
		for id, of := range one.Words {
			if e.Words == nil {
				e.Words = map[string]ink.Words{}
			}
			e.Words[id] = ink.Words{Typed: of.Typed, Strokes: of.Strokes}
		}
		all = append(all, e)
	}
	return all
}

// UnmarshalJSON refuses entries that could not have been entered and two of one number, so that the file they
// are from is set aside and not written over.
func (w *wire) UnmarshalJSON(raw []byte) error {
	type plain wire
	if err := json.Unmarshal(raw, (*plain)(w)); err != nil {
		return err
	}
	seen := map[int]bool{}
	for i, e := range w.entries() {
		if !e.Valid() || seen[e.No] {
			return fmt.Errorf("%w: the one in place %d", ErrDamaged, i+1)
		}
		seen[e.No] = true
	}
	return nil
}
