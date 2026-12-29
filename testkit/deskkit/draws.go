package deskkit

import (
	"bytes"
	"image"
	"image/png"

	"remarkablepro-common/application/gamedesk"
	"remarkablepro-common/domain/played"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/gameloop"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
	"remarkablepro-common/ui/writing"
)

// ToyPainter draws the toy in one layout.
type ToyPainter struct{ *gameroom.Painter }

// ToyPainters are those of both. kit is how its pages are made up where that is not as usual.
func ToyPainters(f *canvas.Fonts, kit gameroom.Kit) gameroom.Both[ToyPainter] {
	kit.Name, kit.Motto = "Toy", "Sticks to take"
	if kit.Left == 0 {
		kit.Left, kit.Room = 1610, 510
	}
	mark := image.NewRGBA(image.Rect(0, 0, 10, 10))
	mark.Set(5, 5, theme.Black)
	kit.Mark = mark
	return gameroom.Pair(func(l surface.Layout) ToyPainter { return ToyPainter{gameroom.New(f, l, kit)} })
}

func blot(g *gameroom.Page) func(image.Rectangle) {
	return func(r image.Rectangle) { g.Fill(r, theme.Red) }
}

// Page draws the page that is showing.
func (p ToyPainter) Page(t *Toy) gameroom.Drawn {
	const each, figure = 3, 165
	g := p.Begin()
	note := t.Note()
	var box *writing.Box
	home := p.Along(gamedesk.GoHome)
	tile := gameroom.Tile{Under: "of the toy", Mark: func(g *gameroom.Page, r image.Rectangle) { g.Fill(r, theme.Blue) }}
	switch t.Page() {
	case gamedesk.Front:
		v := t.Front(func(played.Game[Sticks]) []string { return []string{"One line", "Another"} })
		act := gamedesk.GoNew
		if v.Open != nil {
			act = gamedesk.GoOn
		}
		r := p.Front(g, act, gameroom.Tiles(v, tile, tile, tile, tile, tile))
		if gameroom.FrontTitle(g, r, "Go on"); v.Open != nil {
			gameroom.Panel(g, r, "Go on", blot(g), v.Open.Who, v.Open.How)
		}
	case gamedesk.New:
		for i := range t.Seats() {
			gameroom.Who(g, image.Pt(40, 160+i*gameroom.WhoStep), g.W-80, t.SeatView(i, t.Side(i), i == 1), i, gameroom.Strength, blot(g))
		}
		gameroom.Start(g, "Start", gamedesk.Start)
		g.Along(home...)
	case gamedesk.Play, gamedesk.Trying, gamedesk.Replay:
		note = ""
		p.table(g, t)
	case gamedesk.Games:
		gameroom.Games(p.Painter, g, t.Games(gameroom.GamesEach), func(g *gameroom.Page, r image.Rectangle, _ gamedesk.Row[Sticks]) int {
			g.Fill(r.Inset(40), theme.Green)
			return r.Min.X + 200
		})
	case gamedesk.Players:
		p.Players(g, t.Everyone(gameroom.PlayersEach(g.Wide)), "What the ratings are worth.")
	case gamedesk.Player:
		p.Player(g, t.PlayerView(ToySet().Pool), figure)
	case gamedesk.Naming:
		box = p.Naming(g, t.Naming(), "left", blot(g))
	case gamedesk.Looks:
		g.Titled("Looks", "Toy", p.Mark)
		of := []gameroom.Look{{Name: "Plain", What: "Of wood"}, {Name: "Bright", What: "Of glass"}}
		gameroom.Looks(g, of, t.S.Look, gameroom.Cards{Picture: 400, Beside: 400}, func(_ int, card image.Rectangle) { g.Fill(card.Inset(60), theme.Red) })
		gameroom.Facing(g, gameroom.Pick(g.Wide, 940, 1606), t.S.Turning)
		g.Along(home...)
	case gamedesk.How:
		p.Lesson(g, gameroom.Lesson{Title: "Taking", Says: "Take one, two or three.", Draw: func(g *gameroom.Page, r image.Rectangle) { g.Fill(r, theme.Red) }}, t.S.Told, ToySet().Lessons)
	}
	return p.Ends(g, note, box)
}

// table draws the game: three heaps to tap, one for each number to take.
func (p ToyPainter) table(g *gameroom.Page, t *Toy) {
	const top, side, step = 600, 300, 400
	v := t.View()
	seat := func(g *gameroom.Page, r image.Rectangle, i int) { g.Seat(r, gameroom.Plate(v.Plates[i]), blot(g)) }
	if v.Covered {
		p.Paused(g, v, seat)
		return
	}
	left := Of(t.Sit.Game())
	for i := range 3 {
		r := screens.Rect(60+i*step, top, side, side)
		g.Box(r, 5)
		if i < left {
			g.Fill(r.Inset(100), theme.Red)
		}
		if v.Live {
			g.Spot(r, Take, i+1)
		}
	}
	p.Table(g, v, seat, p.Along(v.Tools...))
}

// ToyApp is what the run loop runs.
func ToyApp(t *Toy, by gameroom.Both[ToyPainter], think func(ToyJob, func() bool) (int, error)) gameloop.App[ToyJob, int] {
	return gameloop.App[ToyJob, int]{
		Desk: t, Job: t.Job, Think: think, Took: t.Took,
		Page: func(l surface.Layout) gameroom.Drawn { return by.For(l).Page(t) },
		Room: func(l surface.Layout) *gameroom.Painter { return by.For(l).Painter },
	}
}

// ToyFiles are an app's files as the menu's screens need them.
func ToyFiles() screens.Files {
	var logo bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 40, 40))
	for i := range 40 {
		img.Set(i, i, theme.Black)
	}
	if err := png.Encode(&logo, img); err != nil {
		panic(err) // a picture in memory has nothing to fail on
	}
	return screens.Files{Manifest: []byte(`{"name":"Toy"}`), Logo: logo.Bytes(), Subtitle: "s", Version: "1", Licence: "one line\n", Address: "a"}
}
