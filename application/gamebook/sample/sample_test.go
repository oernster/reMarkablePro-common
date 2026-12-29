package sample

import (
	"errors"
	"testing"
	"time"

	"remarkablepro-common/domain/played"
)

func TestWhatIsKeptInMemory(t *testing.T) {
	t.Parallel()
	full := errors.New("no room")
	g, s := &Games[string]{}, &Kept[int]{}
	if err := errors.Join(g.KeepPlayers([]played.Player{{ID: 1}}), g.Keep(played.Game[string]{ID: 1}), g.Keep(played.Game[string]{ID: 2}), g.Keep(played.Game[string]{ID: 1}), g.Drop(2), s.Write(3)); err != nil {
		t.Fatal(err)
	}
	g.Err, s.Err, g.Unread = full, full, full
	for i, err := range []error{g.KeepPlayers(nil), g.Keep(played.Game[string]{ID: 5}), g.Drop(1), s.Write(4)} {
		if !errors.Is(err, full) {
			t.Errorf("store %d kept what it had no room for: %v", i, err)
		}
	}
	people, err := g.Players()
	kept, unread := g.Games()
	if len(people) != 1 || len(kept) != 1 || kept[0].ID != 1 || g.Writes != 3 || !errors.Is(err, full) || !errors.Is(unread, full) {
		t.Errorf("%v, %v after %d writes", people, kept, g.Writes)
	}
	if n, err := s.Read(); n != 3 || !errors.Is(err, full) {
		t.Errorf("%d, %v", n, err)
	}
}

func TestAClockMovedByHand(t *testing.T) {
	t.Parallel()
	c := NewClock()
	began := c.Now()
	if c.Pass(time.Minute); c.Now().Sub(began) != time.Minute {
		t.Error(c.Now())
	}
}
