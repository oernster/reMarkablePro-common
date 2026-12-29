package gamefiles

import (
	"path/filepath"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/played"
	"remarkablepro-common/infrastructure/notebooks"
	"remarkablepro-common/infrastructure/statefile"
)

// StateFile is where a board game's app keeps what it remembers and notesDir where its notes are.
const (
	StateFile = "state.json"
	notesDir  = "notes"
)

// Formats are the versions of an app's files: of its state, else of its games with their players.
type Formats struct{ State, Games int }

// Kept is all that a board game's app keeps in a folder, with the clock, the chance and the log it is to use. S is
// what it remembers between runs.
func Kept[O, S any](folder string, f Formats, check func(played.Game[O]) error, now func() time.Time, seed func() uint64, log logging.Logger) (gamedesk.Deps[O], statefile.File[S]) {
	return gamedesk.Deps[O]{
		Games: In(folder, f.Games, check),
		Books: notebooks.ByNumber(filepath.Join(folder, notesDir), log),
		Now:   now, Seed: seed, Log: log,
	}, statefile.New[S](filepath.Join(folder, StateFile), f.State)
}
