package gamedesk_test

import (
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/played"
	"remarkablepro-common/testkit/deskkit"
)

var (
	errDisk = errors.New("no room")
	on      = sample.On
)

const take = deskkit.Take

// desk is the toy with what it stands on.
type desk struct {
	*deskkit.Toy
	k   *deskkit.ToyKit
	set gamedesk.Set[deskkit.Sticks]
}

func made(set gamedesk.Set[deskkit.Sticks], taps ...sample.Tap) *desk {
	d := &desk{k: sample.New[deskkit.Sticks, deskkit.ToyState](), set: set}
	d.again()
	d.Does(taps...)
	return d
}

func fresh(taps ...sample.Tap) *desk { return made(deskkit.ToySet(), taps...) }

// again is the app ended and started.
func (d *desk) again() { d.Toy = deskkit.NewToy(d.k, d.set) }

func (d *desk) Does(of ...sample.Tap) { d.k.Does(of...) }

func start(how int) sample.Tap { return on(gamedesk.Start, how) }

// whole is a game from its start to its end, which the first player wins.
func whole(how int) []sample.Tap {
	return []sample.Tap{start(how), on(take, 3), on(take, 3), on(take, 1)}
}

func (d *desk) on(t *testing.T, p gamedesk.Page) {
	t.Helper()
	if d.Page() != p {
		t.Errorf("it is at page %d, want %d", d.Page(), p)
	}
}

func (d *desk) says(t *testing.T, want string) {
	t.Helper()
	if got := d.Note(); !strings.Contains(got, want) || want == "" && got != "" {
		t.Errorf("it says %q, want %q", got, want)
	}
}

func TestTheWaysBetweenThePages(t *testing.T) {
	t.Parallel()
	d := fresh(on(gamedesk.GoOn, 0))
	d.on(t, gamedesk.Front)
	if d.Name() != "Toy" || !d.Now().Equal(d.k.Clock.Now()) || d.Clocked() != 0 || d.Turned() {
		t.Error("it is not as it begins")
	}
	for a, p := range map[gamedesk.Act]gamedesk.Page{
		gamedesk.GoNew: gamedesk.New, gamedesk.GoGames: gamedesk.Games, gamedesk.GoPlayers: gamedesk.Players, gamedesk.GoLooks: gamedesk.Looks, gamedesk.GoHow: gamedesk.How,
	} {
		d.Do(a, 0)
		d.on(t, p)
		d.Do(gamedesk.GoHome, 0)
		d.on(t, gamedesk.Front)
	}
	d.Does(on(gamedesk.GoHow, 0), on(gamedesk.Turn, 9), on(gamedesk.SetLook, 1), on(gamedesk.SetTurning, 1), on(gamedesk.Own+50, 0))
	if d.S.Told != 2 || d.S.Look != 1 || !d.S.Turning {
		t.Errorf("%+v", d.S)
	}
	d.Does(on(gamedesk.GoGames, 0), on(gamedesk.Turn, 4), on(gamedesk.Pause, 0))
	if d.S.List != 4 || d.Games(8).Page != 0 {
		t.Error("a page past the last is not the last")
	}
}

func TestAGameIsPlayedAndGoneOnWith(t *testing.T) {
	t.Parallel()
	d := fresh(start(0), on(take, 2))
	if !d.Live() || d.ToMove().Player != 2 || d.Thinks() || d.View().Said != "Player 2 to take" {
		t.Errorf("%+v", d.View())
	}
	d.again()
	d.on(t, gamedesk.Play)
	d.Does(on(gamedesk.GoHome, 0), on(gamedesk.GoOn, 0), on(take, 3), on(take, 2))
	d.on(t, gamedesk.Play)
	if v := d.View(); v.Said != "It is over." || v.Plates[0].Tag != "" || d.Live() {
		t.Errorf("%+v", v)
	}
	acts, _ := d.Extras()
	d.Does(on(gamedesk.OpenGame, 1), on(gamedesk.Step, 1))
	if d.on(t, gamedesk.Replay); d.View().Step != 1 || acts != nil {
		t.Error("it is not played through")
	}
	d.again()
	if d.on(t, gamedesk.Replay); d.View().Step != 1 {
		t.Error("it is not where it was")
	}
	d.Does(on(gamedesk.OpenGame, 44))
	d.k.State.State.Game = 44
	d.again()
	d.on(t, gamedesk.Front)
}

// What is given up, made casual or deleted is asked about first, while the clocks stand.
func TestWhatIsAskedAbout(t *testing.T) {
	t.Parallel()
	d := fresh(start(deskkit.Rated), on(gamedesk.Resign, 0))
	if v := d.View(); v.Said != "Resign? Player 2 then wins." || len(v.Buttons) != 2 {
		t.Errorf("%+v", v)
	}
	d.Does(on(gamedesk.No, 0), on(gamedesk.MakeCasual, 0))
	if v := d.View(); v.Said != "Make this match casual?" {
		t.Errorf("%+v", v)
	}
	acts, labels := d.Extras()
	if len(acts) != 2 || labels[0] != "Make this match casual" {
		t.Error(labels)
	}
	if d.Do(gamedesk.Yes, 0); d.k.Last().Rated {
		t.Error("it is rated still")
	}
	if d.Does(on(gamedesk.Resign, 0), on(gamedesk.Yes, 0)); d.k.Ends().Winner != 1 {
		t.Error(d.k.Ends())
	}
	d.Does(start(0), on(gamedesk.TakeBack, 0))
	if v := d.View(); v.Said != "" {
		t.Error("it answers a question that is the app's own")
	}
	d.Do(gamedesk.Yes, 0) // of the app's own, nothing here
	d.Does(on(gamedesk.Delete, 0))
	if v := d.View(); v.Said != "Delete this match?" {
		t.Error(v.Said)
	}
	d.k.Games.Err = errDisk
	d.Do(gamedesk.Yes, 0)
	d.says(t, gamedesk.NotMade)
	d.k.Games.Err, d.k.Books.Err = nil, errDisk
	d.Does(on(gamedesk.Delete, 0), on(gamedesk.Yes, 0))
	if d.on(t, gamedesk.Front); len(d.k.Games.Kept) != 1 {
		t.Error("it is there still")
	}
}

func TestWhatCannotBeSaved(t *testing.T) {
	t.Parallel()
	d := fresh(start(deskkit.Timed))
	d.k.Games.Err = errDisk
	for _, a := range []sample.Tap{start(0), on(take, 1), on(gamedesk.Pause, 0)} {
		d.Does(a)
		d.says(t, gamedesk.NotMade)
	}
	d.k.Clock.Pass(2 * time.Hour)
	if !d.Tick() {
		t.Error("a tick that could not be saved says nothing")
	}
	d.says(t, gamedesk.NotMade)
	d.Do(gamedesk.GoHome, 0)
	d.says(t, gamedesk.NotKept)
	d.k.Games.Err, d.k.State.Err = nil, errDisk
	d.Do(gamedesk.GoNew, 0)
	d.says(t, gamedesk.NotKept)
	d.again()
	d.on(t, gamedesk.Front)
	d.says(t, "could not be read")
}

func TestTheClocks(t *testing.T) {
	t.Parallel()
	d := fresh(start(deskkit.Timed), on(take, 1))
	if d.Clocked() == 0 || d.Tick() || d.View().Plates[1].Clock == "" {
		t.Error("no clock runs")
	}
	d.Stands(true)
	if d.Clocked() != 0 {
		t.Error("it runs behind another screen")
	}
	d.Stands(false)
	d.Do(gamedesk.Pause, 0)
	if v := d.View(); !v.Covered || v.Said != "The clocks are stopped. The heap is covered." {
		t.Errorf("%+v", v)
	}
	d.Do(gamedesk.Resume, 0)
	d.k.Clock.Pass(10 * time.Minute)
	if !d.Tick() || d.View().Beside != "Nobody touched the tablet for a while." {
		t.Errorf("%+v", d.View())
	}
	d.Does(on(gamedesk.Resume, 0), on(take, 1))
	d.again()
	if v := d.View(); v.Beside != "The clocks stand as they were last saved." {
		t.Errorf("%+v", v)
	}
	d.Does(on(gamedesk.Resume, 0), on(gamedesk.TryMove, 0))
	d.on(t, gamedesk.Trying)
	for d.k.Ends().Winner == sample.Going { // someone is there all the while
		d.Touched()
		d.k.Passes(time.Minute)
	}
	d.on(t, gamedesk.Play)
	d.says(t, "while you tried moves")
	d.Does(start(0), on(gamedesk.TryMove, 0), on(gamedesk.LeaveTrying, 0))
	d.on(t, gamedesk.Play)
}

func TestTheComputer(t *testing.T) {
	t.Parallel()
	d := fresh(on(gamedesk.SeatMachine, 1), on(gamedesk.SeatLevel, 3), start(0), on(take, 1))
	j, ok := d.Job()
	if !ok || !d.Thinks() || d.Live() || d.Resigns() != 0 || d.View().Plates[1].Under != "Hard" {
		t.Errorf("%+v %v", j, ok)
	}
	d.Took(j, 0, errDisk)
	if v := d.View(); d.Thinks() || v.Said != "The computer could not find a move." {
		t.Errorf("%+v", v)
	}
	if d.Do(gamedesk.TryAgain, 0); !d.Thinks() || d.Tries != 1 {
		t.Error("it is not tried again")
	}
	d.Took(j, 3, nil)
	if _, more := d.Job(); more || !d.Live() {
		t.Error("the computer has a move still")
	}
	if g := d.k.Last(); gamedesk.Machine(g) != 1 || d.Called(g, 1).Typed != "Computer, Hard" || d.Sitter(g, 1).Typed != "Computer" {
		t.Error("its seat is not told")
	}
}

func TestThePageTurnedToTheSecond(t *testing.T) {
	t.Parallel()
	d := fresh(on(gamedesk.SetTurning, 1), start(0))
	if d.Turned() {
		t.Error("it is turned for the first")
	}
	if d.Do(take, 1); !d.Turned() {
		t.Error("it is not turned for the second")
	}
}

func TestNotes(t *testing.T) {
	t.Parallel()
	d := fresh(start(0))
	n := d.Write()
	_ = n.Saving()()
	n.Take(notebook.Tools{Tool: notebook.Rubs})
	if len(d.k.Books.Of) != 1 || d.k.State.State.Tools == nil {
		t.Error("the notes and the tools in hand are not kept")
	}
	if d.k.Books.Err = errDisk; d.Write() == nil {
		t.Error("no notes where they cannot be read")
	}
}

// What was remembered of a state that no app wrote is put right.
func TestAStateOfNonsense(t *testing.T) {
	t.Parallel()
	d := fresh(whole(0)...)
	d.k.State.State.State = gamedesk.State{Page: 99, Look: -1, Told: 7, List: -3, Narrowed: []int{0, 88, 1}, Player: 55}
	d.k.State.State.Seats = []played.Seat{{Player: 77}, {Player: 2}}
	d.again()
	s := d.S
	if s.Page != gamedesk.Front || s.Look != 0 || s.Told != 0 || s.List != 0 || !slices.Equal(s.Narrowed, []int{0, 0, 1}) || s.Player != 1 || d.Seats()[0].Player != 1 {
		t.Errorf("%+v", s)
	}
	d.Do(gamedesk.AddPlayer, 0)
	d.again()
	d.on(t, gamedesk.Players)
	for _, c := range []struct {
		of   played.Seat
		open int
		want bool
	}{{played.Seat{}, 1, true}, {played.Seat{Who: played.Absent}, 1, false}, {played.Seat{Who: played.Absent}, 0, true}, {played.Seat{Level: 2}, 1, false}} {
		if d.SoundSeats([]played.Seat{c.of}, c.open) != c.want {
			t.Errorf("%+v", c)
		}
	}
}
