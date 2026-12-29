// Package gamefiles keeps the players of a board game in one file and each game in a file of its own, so that
// a move writes no more than the game it is made in.
package gamefiles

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

	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/infrastructure/strokes"
)

const (
	playersFile = "players.json"
	gamesDir    = "games"
	extension   = ".json"
	// playersFormat versions the players' file. That of the games is raised by the app whose games they are.
	playersFormat = 1
)

// ErrDamaged refuses a file that holds what no app could have written.
var ErrDamaged = errors.New("not a game kept by this app")

// Files keeps the games of one app. Check refuses a game its rules do not know.
type Files[O any] struct {
	folder  string
	format  int
	check   func(played.Game[O]) error
	players *statefile.Own[people]
}

// In keeps them in a folder; format is that of the app's games.
func In[O any](folder string, format int, check func(played.Game[O]) error) *Files[O] {
	return &Files[O]{folder, format, check, statefile.NewOwn[people](filepath.Join(folder, playersFile), playersFormat)}
}

type (
	people []person
	person struct {
		ID   int
		Name strokes.Words
	}
)

// UnmarshalJSON refuses two players of one number and one without.
func (p *people) UnmarshalJSON(raw []byte) error {
	type plain people
	if err := json.Unmarshal(raw, (*plain)(p)); err != nil {
		return err
	}
	seen := map[int]bool{}
	for _, one := range *p {
		if one.ID <= 0 || seen[one.ID] {
			return ErrDamaged
		}
		seen[one.ID] = true
	}
	return nil
}

// Players are those kept, none where there is no file.
func (f *Files[O]) Players() (out []played.Player, err error) {
	of, err := f.players.Read()
	for _, p := range of {
		out = append(out, played.Player{ID: p.ID, Name: ink.Words{Typed: p.Name.Typed, Strokes: p.Name.Strokes}})
	}
	return out, err
}

// KeepPlayers keeps them all.
func (f *Files[O]) KeepPlayers(all []played.Player) error {
	var of people
	for _, p := range all {
		of = append(of, person{p.ID, strokes.Words{Typed: p.Name.Typed, Strokes: p.Name.Strokes}})
	}
	return f.players.Write(of)
}

// strict is a game as its file has it: a field it does not know makes it another's.
type strict[O any] played.Game[O]

func (s *strict[O]) UnmarshalJSON(raw []byte) error {
	type plain strict[O]
	from := json.NewDecoder(bytes.NewReader(raw))
	from.DisallowUnknownFields()
	return from.Decode((*plain)(s))
}

func (f *Files[O]) at(id int) *statefile.Own[strict[O]] {
	return statefile.NewOwn[strict[O]](filepath.Join(f.folder, gamesDir, strconv.Itoa(id)+extension), f.format)
}

// Games are all that can be read. The error tells of the others, each of which is set aside.
func (f *Files[O]) Games() (out []played.Game[O], err error) {
	files, err := os.ReadDir(filepath.Join(f.folder, gamesDir))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	for _, file := range files {
		name, whole := file.Name(), false
		id, bad := 0, error(nil)
		if filepath.Ext(name) == extension {
			id, bad = strconv.Atoi(name[:len(name)-len(extension)])
			whole = bad == nil
		}
		if !whole {
			continue // one set aside before or cut short while it was written
		}
		one, bad := f.at(id).Read()
		if bad == nil {
			g := played.Game[O](one)
			if bad = f.sound(g, id); bad == nil {
				out = append(out, g)
				continue
			}
			bad = errors.Join(bad, f.at(id).SetAside())
		}
		err = errors.Join(err, fmt.Errorf("game %d: %w", id, bad))
	}
	return out, err
}

// sound refuses a game that does not hold together.
func (f *Files[O]) sound(g played.Game[O], id int) error {
	seats, timed := len(g.Seats), g.Clock.Timed()
	good := g.ID == id && seats > 1 && g.Starter >= 0 && g.Starter < seats && g.Clock.Kind >= 0 && g.Clock.Kind < gameclock.Kinds && g.Teams >= 0 && g.Teams <= seats && fits(len(g.Left), seats, timed) && counts(g.Made, seats)
	for _, s := range g.Seats {
		good = good && s.Who >= 0 && s.Who < played.Sitters
	}
	for _, m := range g.Moves {
		good = good && fits(len(m.Left), seats, timed) && counts(m.Made, seats)
	}
	if g.End != nil {
		good = good && g.End.Winner >= played.Nobody && g.End.Winner < seats && g.End.Reason >= 0 && g.End.Reason < played.Reasons
	}
	if !good {
		return ErrDamaged
	}
	return f.check(g)
}

// fits reports whether there is a time for each seat, else none without a clock.
func fits(times, seats int, timed bool) bool {
	if timed {
		return times == seats
	}
	return times == 0
}

// counts reports whether there is a number of moves for each seat, else none.
func counts(made []int, seats int) bool {
	return len(made) == 0 || len(made) == seats && slices.Min(made) >= 0
}

// Keep keeps a game and Drop deletes one, if there is one.
func (f *Files[O]) Keep(g played.Game[O]) error { return f.at(g.ID).Write(strict[O](g)) }

func (f *Files[O]) Drop(id int) error {
	err := os.Remove(filepath.Join(f.folder, gamesDir, strconv.Itoa(id)+extension))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return err
}
