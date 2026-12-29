package gamefiles

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"
)

type set struct{ Size int }

var errRules = errors.New("not by the rules")

func files(dir string) *Files[set] {
	return In(dir, 1, func(g played.Game[set]) error {
		if g.Set.Size == 0 {
			return errRules
		}
		return nil
	})
}

func game(id int) played.Game[set] {
	left := []time.Duration{time.Minute, time.Second}
	return played.Game[set]{
		Start: played.Start[set]{Set: set{7}, Seats: []played.Seat{{Player: 1}, {Who: played.Machine, Level: 2}}, Clock: gameclock.Setting{Kind: gameclock.Total, Base: time.Minute}, Seed: 1 << 63},
		ID:    id, Order: id, Left: left, Moves: []played.Move{{Text: "4", Left: left}}, End: &played.End{Winner: 1, Reason: played.TimeUp},
	}
}

func TestPlayersAndGamesComeBackAsTheyWere(t *testing.T) {
	t.Parallel()
	f := files(t.TempDir())
	if p, err := f.Players(); p != nil || err != nil {
		t.Errorf("at first: %v, %v", p, err)
	}
	if g, err := f.Games(); g != nil || err != nil {
		t.Errorf("at first: %v, %v", g, err)
	}
	drawn := ink.Drawn(ink.Fineliner, 0, []ink.Point{{X: 1, Y: 2, W: 3}, {X: 4, Y: 5, W: 3}})
	people := []played.Player{{ID: 1, Name: ink.Words{Typed: "Player 1"}}, {ID: 4, Name: ink.Words{Strokes: []ink.Stroke{drawn}}}}
	if err := f.KeepPlayers(people); err != nil {
		t.Fatal(err)
	}
	if back, err := f.Players(); err != nil || len(back) != 2 || back[1].ID != 4 || !back[1].Name.Same(people[1].Name) || back[0].Name.Typed != "Player 1" {
		t.Errorf("players come back as %+v, %v", back, err)
	}
	for _, id := range []int{1, 12} {
		if err := f.Keep(game(id)); err != nil {
			t.Fatal(err)
		}
	}
	if back, err := f.Games(); err != nil || !reflect.DeepEqual(back, []played.Game[set]{game(1), game(12)}) {
		t.Errorf("games come back as %+v, %v", back, err)
	}
	for range 2 { // the second time there is none
		if err := f.Drop(1); err != nil {
			t.Fatal(err)
		}
	}
	if back, _ := f.Games(); len(back) != 1 {
		t.Errorf("%d games are left", len(back))
	}
}

// A damaged file is set aside and the others are read.
func TestWhatIsRefused(t *testing.T) {
	t.Parallel()
	for name, change := range map[string]func(string) string{
		"cut short":            func(s string) string { return s[:len(s)/2] },
		"a field of another's": func(s string) string { return strings.Replace(s, `"Size":7`, `"Size":7,"line":5`, 1) },
		"another number":       func(s string) string { return strings.Replace(s, `"ID":2`, `"ID":3`, 1) },
		"against the rules":    func(s string) string { return strings.Replace(s, `"Size":7`, `"Size":0`, 1) },
		"a kind of clock":      func(s string) string { return strings.Replace(s, `"Kind":2`, `"Kind":9`, 1) },
		"no such winner":       func(s string) string { return strings.Replace(s, `"Winner":1`, `"Winner":2`, 1) },
		"a time too few":       func(s string) string { return strings.Replace(s, `"Left":[60000000000,1000000000]`, `"Left":[1]`, 1) },
		"times and no clock":   func(s string) string { return strings.Replace(s, `"Kind":2`, `"Kind":0`, 1) },
		"no such sitter":       func(s string) string { return strings.Replace(s, `"Who":2`, `"Who":7`, 1) },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			dir := t.TempDir()
			f := files(dir)
			for id := range 2 {
				if err := f.Keep(game(id + 1)); err != nil {
					t.Fatal(err)
				}
			}
			path := filepath.Join(dir, gamesDir, "2.json")
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			changed := change(string(raw))
			if changed == string(raw) {
				t.Fatal("nothing was changed")
			}
			if err := os.WriteFile(path, []byte(changed), 0o600); err != nil {
				t.Fatal(err)
			}
			if back, err := f.Games(); err == nil || len(back) != 1 || back[0].ID != 1 {
				t.Errorf("%d games, %v", len(back), err)
			}
			if kept, err := os.ReadFile(path + ".unread"); err != nil || string(kept) != changed {
				t.Errorf("it is not aside: %v", err)
			}
			if back, err := f.Games(); err != nil || len(back) != 1 {
				t.Errorf("the next time: %d games, %v", len(back), err)
			}
		})
	}
}

func TestPlayersWhoCannotBe(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	f := files(dir)
	if err := f.KeepPlayers([]played.Player{{ID: 1}, {ID: 1}}); err != nil {
		t.Fatal(err)
	}
	if back, err := f.Players(); !errors.Is(err, ErrDamaged) || back != nil {
		t.Errorf("two of one number: %v, %v", back, err)
	}
}
