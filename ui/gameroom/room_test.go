package gameroom_test

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/application/gamedesk/sample"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/deskkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gamepage"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/gameroom/shots"
)

func fonts(t *testing.T) *canvas.Fonts {
	t.Helper()
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func toy(taps ...sample.Tap) *deskkit.Toy {
	k := sample.New[deskkit.Sticks, deskkit.ToyState]()
	t := deskkit.NewToy(k, deskkit.ToySet())
	k.Does(taps...)
	return t
}

func on(a gamedesk.Act, at int) sample.Tap { return sample.On(a, at) }

// played are taps of a few games that ended with one that goes on.
func played(more ...sample.Tap) []sample.Tap {
	var out []sample.Tap
	for _, how := range []int{deskkit.Rated, deskkit.Rated | deskkit.Drawn, 0} {
		out = append(out, on(gamedesk.Start, how), on(deskkit.Take, 3), on(deskkit.Take, 3), on(deskkit.Take, 1))
	}
	return append(append(out, on(gamedesk.Start, deskkit.Timed), on(deskkit.Take, 2)), more...)
}

func written() *deskkit.Toy {
	t := toy(on(gamedesk.AddPlayer, 0))
	t.Named(ink.Words{Strokes: []ink.Stroke{{Points: []ink.Point{{X: 10, Y: 10}, {X: 200, Y: 60}}}}})
	return t
}

func pages() []shots.Shot[*deskkit.Toy] {
	return []shots.Shot[*deskkit.Toy]{
		{Name: "front", Desk: toy(played(on(gamedesk.GoHome, 0))...)},
		{Name: "front-first", Desk: toy()},
		{Name: "new", Desk: toy(on(gamedesk.GoNew, 0), on(gamedesk.SeatMachine, 0))},
		{Name: "game", Desk: toy(played()...)},
		{Name: "menu", Desk: toy(played()...), Menu: true},
		{Name: "question", Desk: toy(played(on(gamedesk.Resign, 0))...)},
		{Name: "paused", Desk: toy(played(on(gamedesk.Pause, 0))...)},
		{Name: "computer", Desk: toy(on(gamedesk.SeatMachine, 0), on(gamedesk.Start, 0))},
		{Name: "games", Desk: toy(played(on(gamedesk.GoGames, 0))...)},
		{Name: "games-none", Desk: toy(on(gamedesk.GoGames, 0))},
		{Name: "replay", Desk: toy(played(on(gamedesk.OpenGame, 1), on(gamedesk.Step, 1))...)},
		{Name: "players", Desk: toy(played(on(gamedesk.GoPlayers, 0))...)},
		{Name: "player", Desk: toy(played(on(gamedesk.OpenPlayer, 1))...)},
		{Name: "name", Desk: written()},
		{Name: "name-typed", Desk: toy(on(gamedesk.AddPlayer, 0), on(gamedesk.TypeName, 0))},
		{Name: "name-none", Desk: toy(on(gamedesk.AddPlayer, 0), on(gamedesk.KeepName, 0))},
		{Name: "looks", Desk: toy(on(gamedesk.GoLooks, 0))},
		{Name: "how", Desk: toy(on(gamedesk.GoHow, 0), on(gamedesk.Turn, 1))},
	}
}

// Every page as an app draws it, in the way most are made up and in that of an app whose board needs more room.
func TestEveryPage(t *testing.T) {
	t.Parallel()
	for name, kit := range map[string]gameroom.Kit{"usual": {}, "tall": {Left: 1640, Room: 490, Tall: true, Grid: true}} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
				p := deskkit.ToyPainters(fonts(t), kit).For(l)
				for _, s := range pages() {
					deskkit.Fits(t, strings.Join([]string{name, s.Name, string(l)}, "-"), s.Draw(p))
				}
			}
		})
	}
}

func TestShotsAreKeptUnderTheirNames(t *testing.T) {
	t.Parallel()
	var names []string
	of := pages()[:2]
	err := shots.Each(of, deskkit.ToyPainters(fonts(t), gameroom.Kit{}), func(name string, _ *image.RGBA) error {
		names = append(names, name)
		if len(names) == 3 {
			return errFull
		}
		return nil
	})
	if err != errFull || strings.Join(names, " ") != "front-landscape front-first-landscape front-portrait" {
		t.Error(names, err)
	}
}

type full string

func (f full) Error() string { return string(f) }

const errFull = full("full")

func TestTheToolsOfAnApp(t *testing.T) {
	t.Parallel()
	own := gameroom.Tool{Sign: gamepage.Again, Label: "Roll"}
	p := gameroom.New(fonts(t), surface.Landscape, gameroom.Kit{Tools: map[gamedesk.Act]gameroom.Tool{gamedesk.Own: own}})
	got := p.Along(gamedesk.GoHome, gamedesk.Own)
	if len(got) != 2 || got[0].Label != "Home" || got[1].Label != "Roll" || got[1].Act != gamedesk.Own {
		t.Errorf("%+v", got)
	}
}

// Every key of the page a name is typed on enters something or rubs out.
func TestTheKeysOfAName(t *testing.T) {
	t.Parallel()
	p := gameroom.New(fonts(t), surface.Landscape, gameroom.Kit{})
	if s, out := p.Typed(0); s != "1" || out {
		t.Errorf("the first enters %q", s)
	}
}

func TestAFaultKeepsItsCorner(t *testing.T) {
	t.Parallel()
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		d := gameroom.New(fonts(t), l, gameroom.Kit{}).Fault("Toy has a fault", "why")
		if len(d.Spots) != 1 || d.Spots[0].Act != gamedesk.Menu || !d.Spots[0].Box.In(d.Frame.Rect) {
			t.Errorf("%s: %+v", l, d.Spots)
		}
	}
}

func TestWhatHasNoRoomIsSaid(t *testing.T) {
	t.Parallel()
	p := gameroom.New(fonts(t), surface.Landscape, gameroom.Kit{Left: 1610, Room: 510})
	g := p.Begin()
	v := gamedesk.Table{Said: "One", Buttons: make([]gamedesk.Button, 14)}
	p.Table(g, v, nil, nil)
	if len(g.Cut) == 0 {
		t.Error("a column too full is not told of")
	}
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		p := gameroom.New(fonts(t), l, gameroom.Kit{})
		g := p.Begin()
		long := strings.Repeat("many words that go on ", 60)
		p.Lesson(g, gameroom.Lesson{Title: "Long", Says: long, Under: long, Wide: 1.6, Draw: func(*gameroom.Page, image.Rectangle) {}}, 0, 1)
		if len(g.Cut) == 0 {
			t.Errorf("%s: a lesson too long is not told of", l)
		}
	}
}
