package gamedesk_test

import (
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"
)

func TestTheSeatsOfANewGame(t *testing.T) {
	t.Parallel()
	d := fresh(on(gamedesk.GoNew, 0), on(gamedesk.SeatGuest, 0), on(gamedesk.SeatNobody, 1))
	v := d.SeatView(1, "Right", true)
	if v.Chosen().Typed != "Nobody" || len(v.Who) != 5 || d.SeatView(0, "Left", false).Chosen().Typed != "Guest" {
		t.Errorf("%+v", v)
	}
	if got := gamedesk.Taken(d.Seats()); len(got) != 1 || got[0].Who != played.Guest {
		t.Error(got)
	}
	d.Do(gamedesk.SeatMachine, 1)
	if v := d.SeatView(1, "Right", true); len(v.Levels) != 2 || !v.Levels[0].On {
		t.Errorf("%+v", v)
	}
	if d.Do(gamedesk.Start, 0); d.Sitter(d.k.Last(), 0).Typed != "Guest" || d.Seed() == 0 {
		t.Error("a guest is not told")
	}
	d.Does(on(gamedesk.GoNew, 0), on(gamedesk.SeatAnother, 1))
	if v := d.Everyone(4); v.Title != "Who plays right?" {
		t.Error(v.Title)
	}
	d.Does(on(gamedesk.OpenPlayer, 2), on(gamedesk.SeatNamed, 0))
	d.on(t, gamedesk.New)
	if d.SeatView(1, "Right", false).Chosen().Typed != "Player 2" {
		t.Error("the one chosen has no seat")
	}
	ladder := []time.Duration{time.Minute, time.Hour}
	if got := gamedesk.Dialled(ladder, time.Minute); got.Value != "1 min" || got.Down || !got.Up {
		t.Errorf("%+v", got)
	}
}

func TestWhoCannotPlay(t *testing.T) {
	t.Parallel()
	named, other, guest, machine, nobody := played.Seat{Player: 1}, played.Seat{Player: 2}, played.Seat{Who: played.Guest}, played.Seat{Who: played.Machine}, played.Seat{Who: played.Absent}
	for _, c := range []struct {
		of    []played.Seat
		rated bool
		want  string
	}{
		{[]played.Seat{named, other}, true, ""},
		{[]played.Seat{named, named}, false, ""},
		{[]played.Seat{named, named}, true, "both sides"},
		{[]played.Seat{named, guest}, true, "A guest"},
		{[]played.Seat{named, machine}, true, "no rated games"},
		{[]played.Seat{machine, guest}, false, ""},
		{[]played.Seat{machine, machine}, false, "one side only"},
		{[]played.Seat{machine, machine, nobody}, false, "cannot play alone"},
	} {
		if got := gamedesk.Unfit(c.of, c.rated); !strings.Contains(got, c.want) || c.want == "" && got != "" {
			t.Errorf("%v rated %v: %q", c.of, c.rated, got)
		}
	}
}

func TestNames(t *testing.T) {
	t.Parallel()
	d := fresh(on(gamedesk.AddPlayer, 0), on(gamedesk.KeepName, 0))
	d.says(t, "Write a name first.")
	if v := d.Naming(); v.Title != "Add a player" || v.Types || d.Jot() == nil {
		t.Errorf("%+v", v)
	}
	d.Do(gamedesk.TypeName, 0)
	for _, l := range []string{"s", "a", "m"} {
		d.Types(l, false)
	}
	d.k.Games.Err = errDisk
	d.Do(gamedesk.KeepName, 0)
	d.says(t, gamedesk.NotMade)
	d.k.Games.Err = nil
	d.Do(gamedesk.KeepName, 0)
	d.on(t, gamedesk.Players)
	d.Does(on(gamedesk.OpenPlayer, 3), on(gamedesk.Rename, 0))
	if v := d.Naming(); v.Title != "Change a name" || !v.Types || !strings.EqualFold(v.Name.Typed, "sam") {
		t.Errorf("%+v", v)
	}
	d.Do(gamedesk.ClearName, 0)
	byHand := ink.Words{Strokes: []ink.Stroke{{Points: []ink.Point{{X: 1, Y: 1}, {X: 9, Y: 9}}}}}
	d.Named(byHand)
	d.k.Games.Err = errDisk
	d.Do(gamedesk.KeepName, 0)
	d.says(t, gamedesk.NotMade)
	d.k.Games.Err = nil
	d.Do(gamedesk.KeepName, 0)
	d.on(t, gamedesk.Player)
	if v := d.PlayerView(d.set.Pool); len(v.Name.Strokes) != 1 || len(v.Buttons) != 1 {
		t.Errorf("%+v", v)
	}
	// a name by hand gives way to its seat in a sentence and in a list of none
	d.Does(on(gamedesk.SeatAnother, 0), on(gamedesk.OpenPlayer, 3), start(0))
	if d.View().Said != "Left to take" {
		t.Error(d.View().Said)
	}
	d.Does(on(gamedesk.OpenPlayer, 3), on(gamedesk.TheirGames, 0), on(gamedesk.Narrow, 1), on(gamedesk.Narrow, 1))
	if v := d.Games(8); v.None != "No finished games with that player" {
		t.Errorf("%+v", v)
	}
}
