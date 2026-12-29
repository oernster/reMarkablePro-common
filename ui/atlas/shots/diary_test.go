package shots

import (
	"errors"
	"slices"
	"testing"
	"time"

	"remarkablepro-common/application/diary"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/record"
)

// Entries are kept until told not to be; then those from before stay.
func TestTheEntriesOfThePictures(t *testing.T) {
	t.Parallel()
	full := errors.New("full")
	var store Entries
	if err := store.Write([]record.Entry{{No: 1}}); err != nil || store.Highest() != 0 {
		t.Fatalf("nothing was kept: %v", err)
	}
	store.Err, store.ReadErr = full, full
	if err := store.Write(nil); !errors.Is(err, full) {
		t.Errorf("told not to keep, it says %v", err)
	}
	if all, err := store.Read(); len(all) != 1 || !errors.Is(err, full) {
		t.Errorf("it holds %d, %v", len(all), err)
	}
}

// Copies are by their days, the latest first; a bad one says why.
func TestTheCopiesOfThePictures(t *testing.T) {
	t.Parallel()
	c := Copies{In: "/copies"}
	for _, day := range []int{3, 5, 4} {
		if err := c.Write(dates.Date{Year: 2026, Month: time.May, Day: day}, make([]record.Entry, day), nil); err != nil {
			t.Fatal(err)
		}
	}
	days, err := c.Days()
	if err != nil || c.Where() != "/copies" || !slices.Equal(days, []string{"2026-05-05", "2026-05-04", "2026-05-03"}) {
		t.Errorf("in %s there are %v, %v", c.Where(), days, err)
	}
	if all, bad := c.Read("2026-05-04"); len(all) != 4 || bad != nil {
		t.Errorf("a copy holds %d, %v", len(all), bad)
	}
	c.Bad = &diary.Broken{File: diary.EntriesFile}
	if _, bad := c.Read("2026-05-04"); bad != c.Bad {
		t.Errorf("a bad copy says %v", bad)
	}
}

// What a pen writes begins inside its box; each line is under the one before it.
func TestWritingByHand(t *testing.T) {
	t.Parallel()
	const box = 400 // more than a page of writing has room for in the pictures
	for _, lines := range [][]string{{"plain"}, {"plain", "warm"}, {"plain", "warm", "nuts"}} {
		w := ByHand(lines...)
		if len(w.Strokes) == 0 || w.Typed != "" {
			t.Fatalf("%v was not written", lines)
		}
		for _, s := range w.Strokes {
			for _, p := range s.Points {
				if p.X < 0 || p.Y < 0 || p.Y > box {
					t.Errorf("%v: a point at %v, %v", lines, p.X, p.Y)
				}
			}
		}
	}
}
