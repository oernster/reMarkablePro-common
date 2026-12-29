package gamebook_test

import (
	"errors"
	"io"
	"log"
	"slices"
	"testing"

	"remarkablepro-common/application/gamebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"
	"remarkablepro-common/testkit"
)

var (
	quiet   = log.New(io.Discard, "", 0)
	errDisk = errors.New("no room")
)

type game = played.Game[int]

func open(k *testkit.Games[int]) *gamebook.Book[int] {
	return gamebook.Open[int](k, quiet, "Player 1", "Player 2")
}

func ended(size, one, two, winner int) game {
	return game{Start: played.Start[int]{Set: size, Rated: true, Seats: []played.Seat{{Player: one}, {Player: two}}}, End: &played.End{Winner: winner}}
}

func saved(t *testing.T, b *gamebook.Book[int], g game) game {
	t.Helper()
	g, err := b.Save(g)
	if err != nil {
		t.Fatal(err)
	}
	return g
}

func TestPlayers(t *testing.T) {
	t.Parallel()
	k := &testkit.Games[int]{}
	b := open(k)
	if len(b.Players()) != 2 || b.Players()[1].Name.Typed != "Player 2" || k.People != nil || b.Note() != "" {
		t.Fatalf("at first there are %+v", b.Players())
	}
	p, err := b.Add(ink.Words{Typed: "Player 3"})
	if err != nil || p.ID != 3 || len(k.People) != 3 {
		t.Errorf("one more is %+v, %v", p, err)
	}
	saved(t, b, ended(7, 1, 3, 1))
	if err := b.Rename(3, ink.Words{Typed: "Third"}); err != nil {
		t.Fatal(err)
	}
	again := open(k)
	if p, ok := again.Player(3); !ok || p.Name.Typed != "Third" || again.Tally(3, nil).Won != 1 {
		t.Errorf("a renamed player is %+v with %+v", p, again.Tally(3, nil))
	}
	if _, ok := again.Player(9); ok {
		t.Error("there is a ninth player")
	}
	k.Err = errDisk
	if _, err := again.Add(ink.Words{}); !errors.Is(err, errDisk) || len(again.Players()) != 3 {
		t.Errorf("one that is not kept: %v, %d players", err, len(again.Players()))
	}
}

func TestGamesAreSavedInTurn(t *testing.T) {
	t.Parallel()
	k := &testkit.Games[int]{}
	b := open(k)
	one := saved(t, b, game{Start: played.Start[int]{Set: 7}})
	two := saved(t, b, game{Start: played.Start[int]{Set: 8}})
	one = saved(t, b, one.With("4"))
	if got := b.Games(nil); len(got) != 2 || got[0].ID != one.ID || got[1].ID != two.ID || one.ID == two.ID {
		t.Errorf("the last saved is not first: %+v", got)
	}
	if got := b.Games(func(g game) bool { return g.Set == 8 }); len(got) != 1 || got[0].ID != two.ID {
		t.Errorf("those on 8 are %+v", got)
	}
	k.Err = errDisk
	if _, err := b.Save(one.With("5")); !errors.Is(err, errDisk) {
		t.Errorf("one that is not kept: %v", err)
	}
	if g, ok := b.Game(one.ID); !ok || len(g.Moves) != 1 {
		t.Errorf("the game is now %+v", g)
	}
	if err := b.Drop(two.ID); !errors.Is(err, errDisk) || len(b.Games(nil)) != 2 {
		t.Errorf("one that is not dropped: %v", err)
	}
	k.Err = nil
	one.End = &played.End{Winner: 0}
	one = saved(t, b, one)
	if _, err := b.Save(one.With("5")); !errors.Is(err, gamebook.ErrFinished) {
		t.Errorf("a finished game is changed: %v", err)
	}
	if err := b.Drop(one.ID); !errors.Is(err, gamebook.ErrFinished) {
		t.Errorf("a finished game is dropped: %v", err)
	}
	for range 2 {
		if err := b.Drop(two.ID); err != nil {
			t.Fatal(err)
		}
	}
	if _, ok := b.Game(two.ID); ok || len(k.Kept) != 1 {
		t.Error("a game given up is still there")
	}
}

func TestAnEndLeftOpen(t *testing.T) {
	t.Parallel()
	b := open(&testkit.Games[int]{})
	g := saved(t, b, game{})
	draw := played.End{Winner: played.Nobody, Reason: played.Agreed}
	if _, err := b.Settle(g.ID, draw); !errors.Is(err, gamebook.ErrFinished) {
		t.Errorf("one that goes on is settled: %v", err)
	}
	g.End = &played.End{Winner: 1, Void: true}
	saved(t, b, g)
	if got, err := b.Settle(g.ID, draw); err != nil || *got.End != draw {
		t.Errorf("%+v, %v", got, err)
	}
	if _, err := b.Settle(g.ID, draw); !errors.Is(err, gamebook.ErrFinished) {
		t.Errorf("it is settled twice: %v", err)
	}
}

func TestFiguresByHowGamesEnded(t *testing.T) {
	t.Parallel()
	b := open(&testkit.Games[int]{})
	for _, g := range []game{ended(7, 1, 2, 0), ended(7, 2, 1, 0), ended(8, 1, 2, played.Nobody), {Start: played.Start[int]{Seats: []played.Seat{{Player: 1}, {Who: played.Guest}}}}} {
		saved(t, b, g)
	}
	if got := b.Tally(1, nil); got != (gamebook.Tally{Games: 3, Won: 1, Drawn: 1, Lost: 1}) {
		t.Errorf("in all: %+v", got)
	}
	if got := b.Tally(1, func(_ game, seat int) bool { return seat == 1 }); got != (gamebook.Tally{Games: 1, Lost: 1}) {
		t.Errorf("in the second seat: %+v", got)
	}
}

func TestRatings(t *testing.T) {
	t.Parallel()
	k := &testkit.Games[int]{}
	b := open(k)
	casual := ended(7, 1, 2, 0)
	casual.Rated = false
	for _, g := range []game{ended(7, 1, 2, 0), casual, ended(8, 2, 1, 0), ended(7, 2, 1, played.Nobody), ended(7, 1, 2, 1)} {
		saved(t, b, g)
	}
	on := func(size int) func(game) bool { return func(g game) bool { return g.Set == size } }
	for range 20 { // opened again and again, nothing is counted twice
		b = open(k)
	}
	// 1216 and 1184 are 32 apart: a draw then moves each by one, a loss by 17.
	if got := b.Ratings(1, on(7)); !slices.Equal(got, []int{1200, 1216, 1215, 1198}) {
		t.Errorf("on 7: %v", got)
	}
	if got := b.Ratings(1, on(8)); !slices.Equal(got, []int{1200, 1184}) {
		t.Errorf("on 8: %v", got)
	}
	if got := b.Ratings(5, on(7)); !slices.Equal(got, []int{1200}) {
		t.Errorf("one who never played: %v", got)
	}
}

func TestWhatCouldNotBeReadIsSaid(t *testing.T) {
	t.Parallel()
	b := open(&testkit.Games[int]{Unread: errDisk, Kept: []game{{ID: 4, Order: 9}}})
	if b.Note() != gamebook.Unreadable || len(b.Games(nil)) != 1 {
		t.Errorf("note %q with %d games", b.Note(), len(b.Games(nil)))
	}
	if g := saved(t, b, game{}); g.ID != 5 || g.Order != 10 {
		t.Errorf("the next game is %d, saved as %d", g.ID, g.Order)
	}
}
