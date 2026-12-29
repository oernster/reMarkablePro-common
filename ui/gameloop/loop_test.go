package gameloop_test

import (
	"errors"
	"image"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/testkit/deskkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"
)

const (
	plain = 4 // rows of the menu with nothing of a game's own
	about = 1
)

type (
	seen  = deskkit.Seen
	think = func(deskkit.ToyJob, func() bool) (int, error)
)

// answers is a computer that takes one.
func answers(deskkit.ToyJob, func() bool) (int, error) { return 1, nil }

// set is the toy before it runs, after some taps.
type set struct {
	*deskkit.Rig
	kit *deskkit.ToyKit
	toy *deskkit.Toy
}

func ready(taps ...sample.Tap) *set {
	k := sample.New[deskkit.Sticks, deskkit.ToyState]()
	s := &set{kit: k, toy: deskkit.NewToy(k, deskkit.ToySet())}
	k.Does(taps...)
	return s
}

func (s *set) starts(t *testing.T, by think) *set {
	t.Helper()
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	s.Rig = deskkit.Runs(t, deskkit.ToyApp(s.toy, deskkit.ToyPainters(f, gameroom.Kit{}), by), deskkit.ToyFiles(), func() (string, int) {
		return s.toy.View().Said, len(s.toy.Sit.Game().Moves)
	})
	return s
}

func (s *set) takes(n int) {
	s.T.Helper()
	was := s.Panel.Now().Moves
	s.Taps(deskkit.Take, n)
	s.Sees("the move", func(now seen) bool { return now.Moves > was })
}

func begun(how int) sample.Tap { return sample.On(gamedesk.Start, how) }

var machine = sample.On(gamedesk.SeatMachine, 1)

// What a move changes is shown again, the rest of the page is left alone.
func TestAMoveShowsOnlyWhatChanged(t *testing.T) {
	t.Parallel()
	r := ready(begun(0)).starts(t, answers)
	r.takes(3)
	s := r.Sees("parts", func(s seen) bool { return s.Moves == 1 && len(s.Parts) > 0 })
	if s.Whole != 1 {
		t.Errorf("%d whole frames for one move", s.Whole)
	}
	r.Panel.Tap(image.Pt(1, 1)) // nothing is there
	r.Panel.Turn(t, surface.Portrait)
	r.Sees("the page upright", func(s seen) bool { return s.Whole == 2 && s.Size.X < s.Size.Y })
	r.takes(1)
}

func TestTheMenu(t *testing.T) {
	t.Parallel()
	r := ready(begun(deskkit.Timed)).starts(t, answers)
	r.Sees("the clock", func(seen) bool { return r.Holds.Held() == 1 })
	n := r.Panel.Now().Whole
	r.Taps(gamedesk.Menu, 0)
	s := r.Sees("the menu", func(s seen) bool { return s.Whole > n })
	testkit.Eventually(t, "the clock standing", func() bool { return r.Holds.Held() == 0 })
	r.Panel.Tap(deskkit.Middle(screens.MenuRows(s.Size, plain+1)[0])) // Back
	testkit.Eventually(t, "the clock going on", func() bool { return r.Holds.Held() == 1 })
	r.Menu(1, plain+1) // Delete, which the menu of a game that goes on has
	r.Sees("the question", func(s seen) bool { return s.Said == "Delete this match?" })
	r.Taps(gamedesk.Yes, 0)
	r.Sees("the front page", func(s seen) bool { return s.Page == gamedesk.Front })
	r.Menu(plain-1, plain)
	testkit.Stopped(t, r.Done)
	if !r.Log.Says("closed from the menu") {
		t.Error("closing was not logged")
	}
}

func TestAboutAndTheEndOfTheRun(t *testing.T) {
	t.Parallel()
	r := ready().starts(t, answers)
	n := r.Panel.Now().Whole
	r.Menu(about, plain)
	r.Sees("About", func(s seen) bool { return s.Whole == n+2 })
	r.Panel.Tap(deskkit.Middle(r.Room(surface.Landscape).Menu(nil).Shared().AboutBack))
	s := r.Sees("the menu again", func(s seen) bool { return s.Whole == n+3 })
	r.Panel.Tap(deskkit.Middle(screens.MenuRows(s.Size, plain)[about+1]))
	r.Sees("the licence", func(s seen) bool { return s.Whole == n+4 })
	r.Panel.Close()
	testkit.Stopped(t, r.Done)
}

// A page turned to the second player, whose taps and menu are turned with it.
func TestThePageTurnedToTheMover(t *testing.T) {
	t.Parallel()
	r := ready(sample.On(gamedesk.SetTurning, 1), begun(0)).starts(t, answers)
	r.takes(1)
	r.Sees("the page turned", func(s seen) bool { return s.Turned })
	r.Menu(0, plain+1)
	r.Menu(about+1, plain+1)
	s := r.Sees("About", func(s seen) bool { return s.Whole >= 5 })
	g := r.Room(surface.Landscape).Menu(nil).Shared()
	r.Panel.Tap(r.At(s, deskkit.Middle(g.AboutBack)))
	r.Sees("the menu again", func(s seen) bool { return s.Whole >= 6 })
	r.Panel.Tap(r.At(s, deskkit.Middle(screens.MenuRows(s.Size, plain+1)[about+2])))
	r.Sees("the licence", func(s seen) bool { return s.Whole >= 7 })
	r.Panel.Tap(r.At(s, deskkit.Middle(g.StoryBack)))
	r.Sees("the menu once more", func(s seen) bool { return s.Whole >= 8 })
	r.Panel.Tap(r.At(s, deskkit.Middle(screens.MenuRows(s.Size, plain+1)[0])))
	r.Sees("the game", func(s seen) bool { return s.Whole >= 9 })
	r.takes(1)
	if s := r.Panel.Now(); s.Turned {
		t.Error("the page stayed turned for the first player")
	}
}

// The clock is looked at as often as it asks to be and the tablet stays awake.
func TestThePaceOfAClock(t *testing.T) {
	t.Parallel()
	r := ready(begun(deskkit.Timed)).starts(t, answers)
	testkit.Eventually(t, "a hold", func() bool { return r.Holds.Held() == 1 })
	if d := time.Duration(r.Waits.Load()); d != 10*time.Second {
		t.Errorf("looks again after %v", d)
	}
	r.kit.Clock.Pass(10 * time.Second)
	r.Due <- time.Time{}
	s := r.Sees("the clock's figure", func(s seen) bool { return len(s.Parts) > 0 })
	if len(s.Parts) != 1 || s.Parts[0].Dx() > 200 || s.Whole != 1 {
		t.Errorf("a tick shows %v again, with %d whole frames", s.Parts, s.Whole)
	}
	r.kit.Clock.Pass(6 * time.Minute)
	r.Due <- time.Time{}
	r.Box(gamedesk.Resume, 0)
	testkit.Eventually(t, "the tablet let go", func() bool { return r.Holds.Held() == 0 })
}

func TestTheComputerAnswers(t *testing.T) {
	t.Parallel()
	r := ready(machine, begun(0)).starts(t, answers)
	r.Taps(deskkit.Take, 2)
	r.Sees("both moves", func(s seen) bool { return s.Moves == 2 })
	testkit.Eventually(t, "the tablet let go", func() bool { return r.Holds.Held() == 0 })
}

// slow thinks until it is halted and counts those that think at once.
type slow struct{ now, most, began atomic.Int32 }

func (s *slow) think(_ deskkit.ToyJob, halted func() bool) (int, error) {
	s.began.Add(1)
	s.most.Store(max(s.most.Load(), s.now.Add(1)))
	defer s.now.Add(-1)
	for !halted() {
		time.Sleep(time.Millisecond)
	}
	return 1, nil
}

// Move now has the best so far; a search no one waits for ends before another begins.
func TestASearchIsHalted(t *testing.T) {
	t.Parallel()
	s := &slow{}
	r := ready(sample.On(gamedesk.SeatMachine, 0), begun(0)).starts(t, s.think)
	r.Taps(gamedesk.MoveNow, 0)
	r.Sees("its move", func(s seen) bool { return s.Moves == 1 })
	r.takes(1)
	r.Sees("the computer thinking", func(s seen) bool { return s.Said == "The computer is thinking." })
	r.Taps(gamedesk.GoHome, 0)
	r.Sees("the front page", func(s seen) bool { return s.Page == gamedesk.Front })
	r.Taps(gamedesk.GoOn, 0)
	r.Sees("the game", func(s seen) bool { return s.Page == gamedesk.Play && s.Moves == 2 })
	testkit.Eventually(t, "a third search", func() bool { return s.began.Load() == 3 })
	r.Ends()
	if s.now.Load() != 0 || s.most.Load() != 1 {
		t.Errorf("%d searches go on, %d went at once", s.now.Load(), s.most.Load())
	}
}

func TestASearchThatFailed(t *testing.T) {
	t.Parallel()
	for name, by := range map[string]think{
		"error": func(deskkit.ToyJob, func() bool) (int, error) { return 0, errors.New("lost") },
		"panic": func(deskkit.ToyJob, func() bool) (int, error) { panic("lost") },
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := ready(sample.On(gamedesk.SeatMachine, 0), begun(0)).starts(t, by)
			r.Sees("words that say so", func(s seen) bool { return strings.Contains(s.Said, "could not find a move") })
			r.Taps(gamedesk.TryAgain, 0)
		})
	}
}

// A name by hand, which the plate shows once the pen is away.
func TestANameIsWritten(t *testing.T) {
	t.Parallel()
	r := ready(sample.On(gamedesk.AddPlayer, 0)).starts(t, answers)
	r.Panel.Stroke(surface.Nib{Pressure: 1}, image.Pt(500, 400), image.Pt(700, 450), image.Pt(900, 400))
	r.Sees("the stroke", func(s seen) bool { return len(s.Parts) > 0 && s.Named })
	n := len(r.Panel.Now().Parts)
	r.Due <- time.Time{}
	r.Sees("the name on the plate", func(s seen) bool { return len(s.Parts) > n })
	r.Box(gamedesk.ClearName, 0)
	at := deskkit.Middle(r.Box(gamedesk.KeepName, 0))
	r.Panel.Stroke(surface.Nib{Pressure: 1}, at, at) // the pen taps outside the box
	r.Sees("the players", func(s seen) bool { return s.Page == gamedesk.Players })
	if r.Ends(); len(r.kit.Games.People) != 3 || r.kit.Games.People[2].Name.Empty() {
		t.Errorf("%d players are kept", len(r.kit.Games.People))
	}
}

func TestANameIsTyped(t *testing.T) {
	t.Parallel()
	r := ready(sample.On(gamedesk.AddPlayer, 0), sample.On(gamedesk.TypeName, 0)).starts(t, answers)
	r.Taps(gamedesk.Key, 0)
	r.Sees("a letter", func(s seen) bool { return s.Named })
}

func over() *set {
	return ready(begun(0), sample.On(deskkit.Take, 3), sample.On(deskkit.Take, 3), sample.On(deskkit.Take, 1))
}

func TestNotesOnAGame(t *testing.T) {
	t.Parallel()
	r := over().starts(t, answers)
	n := r.Panel.Now().Whole
	r.Taps(gamedesk.Notes, 0)
	r.Sees("the notes", func(s seen) bool { return s.Whole > n })
	r.Panel.Stroke(surface.Nib{Pressure: 1}, image.Pt(500, 700), image.Pt(700, 750))
	r.Sees("the stroke", func(s seen) bool { return len(s.Parts) > 0 })
	r.Ends()
	if len(r.kit.Books.Of) != 1 {
		t.Error("the notes were not kept")
	}
}

// Closed from the notes' own menu too, while the notes are kept.
func TestClosedFromTheNotes(t *testing.T) {
	t.Parallel()
	r := over().starts(t, answers)
	r.Taps(gamedesk.Notes, 0)
	s := r.Sees("the notes", func(s seen) bool { return s.Whole == 2 })
	g := r.Room(surface.Landscape).Notes().Geometry()
	r.Panel.Tap(deskkit.Middle(g.Menu))
	r.Sees("the menu", func(s seen) bool { return s.Whole == 3 })
	r.Panel.Tap(deskkit.Middle(screens.MenuRows(s.Size, plain)[plain-1]))
	testkit.Stopped(t, r.Done)
}

// A fault is told on a page whose corner still opens the menu; nothing draws over it.
func TestAFaultIsTold(t *testing.T) {
	t.Parallel()
	r := ready(begun(0)).starts(t, answers)
	r.Panel.Boom.Store(true)
	r.Taps(deskkit.Take, 3)
	r.Sees("the fault", func(s seen) bool { return s.Whole == 2 })
	if !r.Log.Says("panic: a bug") {
		t.Error("the log does not say it")
	}
	r.Menu(0, plain+1)
	r.Sees("the game again", func(s seen) bool { return s.Whole == 4 })
	r.Panel.Fails.Store(true)
	r.Taps(deskkit.Take, 1)
	testkit.Eventually(t, "a line of the log", func() bool { return r.Log.Says("showing a part") })
}
