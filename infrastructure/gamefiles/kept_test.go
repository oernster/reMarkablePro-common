package gamefiles

import (
	"io"
	"log"
	"testing"
	"time"

	"remarkablepro-common/domain/played"
)

// All that an app keeps comes back from one folder.
func TestAllOfAnAppIsKeptTogether(t *testing.T) {
	t.Parallel()
	folder, when := t.TempDir(), time.Unix(1, 0)
	opens := func() (deps struct {
		games interface {
			Games() ([]played.Game[set], error)
			Keep(played.Game[set]) error
		}
	}, state interface {
		Read() (int, error)
		Write(int) error
	}) {
		d, s := Kept[set, int](folder, Formats{State: 3, Games: 1}, func(played.Game[set]) error { return nil },
			func() time.Time { return when }, func() uint64 { return 4 }, log.New(io.Discard, "", 0))
		if !d.Now().Equal(when) || d.Seed() != 4 || d.Books == nil || d.Log == nil {
			t.Errorf("%+v", d)
		}
		deps.games = d.Games
		return deps, s
	}
	d, s := opens()
	if err := d.games.Keep(game(1)); err != nil {
		t.Fatal(err)
	}
	if err := s.Write(9); err != nil {
		t.Fatal(err)
	}
	d, s = opens()
	if g, err := d.games.Games(); err != nil || len(g) != 1 {
		t.Errorf("%v, %v", g, err)
	}
	if n, err := s.Read(); err != nil || n != 9 {
		t.Errorf("%v, %v", n, err)
	}
}
