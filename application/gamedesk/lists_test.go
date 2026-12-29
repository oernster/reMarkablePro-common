package gamedesk_test

import (
	"slices"
	"testing"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"
	"remarkablepro-common/testkit/deskkit"
)

// behind is a desk with games of every kind behind it: one won by each of two, a draw, one against the computer
// that Player 1 lost and one that goes on.
func behind(set gamedesk.Set[deskkit.Sticks]) *desk {
	d := made(set)
	d.Does(whole(deskkit.Rated)...)
	d.Does(whole(deskkit.Rated | deskkit.Drawn)...)
	d.Does(on(gamedesk.SeatMachine, 0), start(0))
	for _, n := range []int{3, 3, 1} {
		if j, ok := d.Job(); ok {
			d.Took(j, n, nil)
		} else {
			d.Do(take, n)
		}
	}
	d.Does(on(gamedesk.SeatNamed, 0), start(0))
	return d
}

func TestTheListOfGames(t *testing.T) {
	t.Parallel()
	d := behind(deskkit.ToySet())
	d.Do(gamedesk.GoGames, 0)
	narrows := func(ways ...int) gamedesk.GamesView[deskkit.Sticks] {
		for _, w := range ways {
			d.Do(gamedesk.Narrow, w)
		}
		return d.Games(3)
	}
	v := narrows()
	if v.Of != 4 || v.Pages != 2 || len(v.Rows) != 3 || v.Rows[0].How[0].Typed != "Unfinished" || v.Rows[1].Who[2].Typed != "Computer, Easy" ||
		v.Rows[1].How[0].Typed != "Computer" || v.Rows[2].How[0].Typed != "Draw" || v.Order != "the latest first" {
		t.Errorf("%+v", v)
	}
	for i, want := range []int{1, 3, 1, 4} { // unfinished, finished, drawn, any; won and lost want a player
		if got := narrows(1); got.Of != want {
			t.Errorf("result %d has %d games, want %d", i+1, got.Of, want)
		}
	}
	for i, want := range []int{2, 2, 1, 4} {
		if got := narrows(2); got.Of != want {
			t.Errorf("kind %d has %d games, want %d", i+1, got.Of, want)
		}
	}
	if got := narrows(0); got.Narrowed[0].Name.Typed != "Player 1" || got.Of != 3 {
		t.Errorf("%+v", got)
	}
	for i, want := range []int{1, 2, 1, 1, 0} { // his unfinished, finished, drawn, won, lost
		if got := narrows(1); got.Of != want {
			t.Errorf("result %d of his has %d games, want %d", i+1, got.Of, want)
		}
	}
	if got := d.Games(3); got.None != "No lost games with Player 1" {
		t.Error(got.None)
	}
	if got := narrows(0); got.Narrowed[0].Name.Typed != "Player 2" || got.Of != 2 {
		t.Errorf("he lost %d", got.Of)
	}
	if got := narrows(0); got.Of != 4 || got.Narrowed[1].Name.Typed != "Any result" {
		t.Errorf("a list of everyone keeps %q", got.Narrowed[1].Name.Typed)
	}
}

// An app may count steps in its own way, list the unfinished first and put right how a game and a player read.
func TestWhatAnAppPutsRight(t *testing.T) {
	t.Parallel()
	set := deskkit.ToySet()
	set.GoingFirst = true
	set.Steps = func(played.Game[deskkit.Sticks]) int { return 9 }
	set.Row = func(r *gamedesk.Row[deskkit.Sticks]) { r.What = "put right" }
	set.Someone = func(s *gamedesk.Someone) { s.Rated = "put right" }
	set.Narrowings = set.Narrowings[1:]
	d := behind(set)
	d.Does(whole(0)...)
	d.Do(gamedesk.GoGames, 0)
	v := d.Games(9)
	if v.Rows[0].Game.Over() || v.Rows[0].What != "put right" || v.Order != "unfinished first, then the latest" {
		t.Errorf("%+v", v)
	}
	d.Do(gamedesk.OpenGame, 1)
	if d.S.Step != 9 {
		t.Errorf("it has %d steps", d.S.Step)
	}
	if e := d.Everyone(9); e.Of[0].Rated != "put right" {
		t.Errorf("%+v", e)
	}
}

func TestPlayersAndTheirPages(t *testing.T) {
	t.Parallel()
	d := behind(deskkit.ToySet())
	d.Do(gamedesk.GoPlayers, 0)
	e := d.Everyone(4)
	if e.Title != "Players" || e.Pool != "Rating" || e.Of[0].Played != "2 games: 1 won, 1 drawn, 0 lost" || e.Of[0].Rated != "2 rated" || e.Of[0].Rating == "1200" {
		t.Errorf("%+v", e)
	}
	d.Do(gamedesk.OpenPlayer, 1)
	d.on(t, gamedesk.Player)
	v := d.PlayerView(d.set.Pool)
	if v.Rated != 2 || v.First != 0 || len(v.Ratings) != 3 || len(v.Buttons) != 2 {
		t.Errorf("%+v", v)
	}
	if f := gamedesk.Counted("All", d.Book.Tally(1, nil)); !slices.Equal(f.Of, []int{2, 1, 1, 0}) || len(f.Of) != len(gamedesk.Ended) {
		t.Errorf("%+v", f)
	}
	if d.Do(gamedesk.OpenGame, 1); d.View().Plates[0].Under == "Left" {
		t.Error("a rated game tells no rating")
	}
}

func TestTheFrontPage(t *testing.T) {
	t.Parallel()
	lines := func(played.Game[deskkit.Sticks]) []string { return []string{"a line"} }
	if v := fresh().Front(lines); v.Open != nil || v.Games != "" || v.Players != "2 names, local ratings" {
		t.Errorf("%+v", v)
	}
	d := fresh(start(0))
	for _, want := range []string{"", "1 more unfinished match is under Games.", "2 more unfinished matches are under Games."} {
		if v := d.Front(lines); v.More != want || v.Open == nil || v.Turn[0] != "a line" {
			t.Errorf("%+v, want %q", v, want)
		}
		d.Do(gamedesk.Start, 0)
	}
	rated := played.Game[deskkit.Sticks]{Start: played.Start[deskkit.Sticks]{Rated: true}}
	if gamedesk.Counts(rated) != "rated" || gamedesk.Counts(played.Game[deskkit.Sticks]{}) != "casual" {
		t.Error("what it counts for is not told")
	}
	if gamedesk.Many(1, "game") != "1 game" {
		t.Error("one is said as many")
	}
	if c := gamedesk.Choices(1, "a", "b"); c[0].On || !c[1].On {
		t.Error(c)
	}
}
