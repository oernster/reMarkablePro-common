package gamedesk

import (
	"fmt"
	"strings"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"
)

// Choice is one of a row of buttons, with a second line under some.
type Choice struct {
	Name  ink.Words
	Under string
	On    bool
}

// Said is a word of the app's own as a name is given.
func Said(s string) ink.Words { return ink.Words{Typed: s} }

// Choices are a row of them of which one is on.
func Choices(on int, names ...string) (out []Choice) {
	for i, n := range names {
		out = append(out, Choice{Name: Said(n), On: i == on})
	}
	return out
}

// Many is a number of things and Lower a word with a small first letter.
func Many(n int, of string) string {
	if n == 1 {
		return "1 " + of
	}
	if strings.HasSuffix(of, "ch") {
		of += "e"
	}
	return fmt.Sprintf("%d %ss", n, of)
}

func Lower(s string) string { return strings.ToLower(s[:1]) + s[1:] }

// Narrowing is a way to narrow the list of games, called Under on its button. The first of its Choices wants them
// all; one by Player needs none.
type Narrowing[O any] struct {
	Under   string
	Player  bool
	Choices []Wanted[O]
}

// Wanted is one choice of it. Before and After are its words about "games" where none fits. One that is Theirs
// is about the player chosen, so it comes last and waits for one.
type Wanted[O any] struct {
	Button, Before, After string
	Theirs                bool
	Wants                 func(g played.Game[O], player int) bool
}

// anyone is the button of a list that is of everyone's games.
const anyone = "Everyone"

// ByResult and ByKind are narrowings most games have.
func ByResult[O any]() Narrowing[O] {
	over := func(g played.Game[O], _ int) bool { return g.Over() }
	seat := func(g played.Game[O], player int, wanted func(won bool) bool) bool {
		if !g.Over() || g.End.Winner == played.Nobody {
			return false
		}
		for i, s := range g.Seats {
			if s.Who == played.Named && s.Player == player && wanted(g.Won(i)) {
				return true
			}
		}
		return false
	}
	return Narrowing[O]{Under: "by result", Choices: []Wanted[O]{
		{Button: "Any result"},
		{Button: "Unfinished", Before: "unfinished ", Wants: func(g played.Game[O], _ int) bool { return !g.Over() }},
		{Button: "Finished", Before: "finished ", Wants: over},
		{Button: "Draws", Before: "drawn ", Wants: func(g played.Game[O], _ int) bool { return g.Over() && g.End.Winner == played.Nobody }},
		{Button: "Won", Before: "won ", Theirs: true, Wants: func(g played.Game[O], p int) bool { return seat(g, p, func(won bool) bool { return won }) }},
		{Button: "Lost", Before: "lost ", Theirs: true, Wants: func(g played.Game[O], p int) bool { return seat(g, p, func(won bool) bool { return !won }) }},
	}}
}

func ByKind[O any]() Narrowing[O] {
	return Narrowing[O]{Under: "by kind", Choices: []Wanted[O]{
		{Button: "Every kind"},
		{Button: "Casual", Before: "casual ", Wants: func(g played.Game[O], _ int) bool { return !g.Rated }},
		{Button: "Rated", Before: "rated ", Wants: func(g played.Game[O], _ int) bool { return g.Rated }},
		{Button: "Computer", After: " against the computer", Wants: func(g played.Game[O], _ int) bool { return Machine(g) != None }},
	}}
}

// chosen is the player the list is narrowed to, 0 for none.
func (t *Desk[O]) chosen() int {
	for i, n := range t.set.Narrowings {
		if n.Player {
			return t.S.Narrowed[i]
		}
	}
	return 0
}

// narrows goes to the next choice of one of the ways.
func (t *Desk[O]) narrows(by int) {
	n, v := t.set.Narrowings[by], &t.S.Narrowed[by]
	t.S.List = 0
	if n.Player {
		*v = t.after(*v)
	} else {
		*v = (*v + 1) % len(n.Choices)
	}
	if t.chosen() != 0 {
		return
	}
	for i, n := range t.set.Narrowings {
		if at := t.S.Narrowed[i]; !n.Player && n.Choices[at].Theirs {
			t.S.Narrowed[i] = 0
		}
	}
}

// after is the player after one in the list, the first after none and none after the last.
func (t *Desk[O]) after(player int) int {
	of := t.Book.Players()
	if player == 0 {
		return of[0].ID
	}
	for i, p := range of[:len(of)-1] {
		if p.ID == player {
			return of[i+1].ID
		}
	}
	return 0
}

func (t *Desk[O]) wants(g played.Game[O]) bool {
	player := t.chosen()
	for i, n := range t.set.Narrowings {
		if n.Player {
			if player != 0 && !g.Has(player) {
				return false
			}
		} else if c := n.Choices[t.S.Narrowed[i]]; c.Wants != nil && !c.Wants(g, player) {
			return false
		}
	}
	return true
}

// Row is a game in the list. How and Who are said in parts, since a name may be written by hand.
type Row[O any] struct {
	Game     played.Game[O]
	How, Who []ink.Words
	What     string
}

// GamesView is a page of the list: Narrowed are its buttons, None what is said where no game fits.
type GamesView[O any] struct {
	Narrowed    []Choice
	Rows        []Row[O]
	None, Order string
	Listing
}

// Games is the page of the list showing, with so many games on it.
func (t *Desk[O]) Games(each int) GamesView[O] {
	v := GamesView[O]{Order: "the latest first"}
	p, chosen := t.Book.Player(t.chosen())
	before, after := "", ""
	for i, n := range t.set.Narrowings {
		c := Choice{Name: Said(anyone), Under: n.Under}
		if chosen {
			c.Name = p.Name
		}
		if !n.Player {
			of := n.Choices[t.S.Narrowed[i]]
			c.Name, before, after = Said(of.Button), before+of.Before, after+of.After
		}
		v.Narrowed = append(v.Narrowed, c)
	}
	all := t.Book.Games(t.wants)
	if t.set.GoingFirst {
		var still, over []played.Game[O]
		for _, g := range all {
			if g.Over() {
				over = append(over, g)
			} else {
				still = append(still, g)
			}
		}
		all, v.Order = append(still, over...), "unfinished first, then the latest"
	}
	v.Listing = t.listed(len(all), each)
	for _, g := range all[v.From:v.To] {
		v.Rows = append(v.Rows, t.row(g))
	}
	if len(all) == 0 {
		v.None = "No " + before + "games" + after
		if chosen {
			if v.None += " with "; p.Name.Typed != "" {
				v.None += p.Name.Typed
			} else {
				v.None += "that player"
			}
		}
	}
	return v
}

// row is a game as a list and the front page show it.
func (t *Desk[O]) row(g played.Game[O]) Row[O] {
	r := Row[O]{Game: g, What: t.app.About(g), How: []ink.Words{Said("Unfinished")}}
	one, two := 0, 1
	if Machine(g) == 0 {
		one, two = two, one
	}
	r.Who = []ink.Words{t.Called(g, one), Said(" against "), t.Called(g, two)}
	if g.Over() {
		if r.How = []ink.Words{Said("Draw")}; g.End.Winner != played.Nobody {
			r.How = []ink.Words{t.Sitter(g, g.End.Winner), Said(" won")}
		}
	}
	if t.set.Row != nil {
		t.set.Row(&r)
	}
	return r
}

// Sitter is who has a seat, Called the same with the computer's level and Spoken the same in a sentence, where a
// name written by hand gives way to what the seat is called.
func (t *Desk[O]) Sitter(g played.Game[O], at int) ink.Words {
	switch s := g.Seats[at]; s.Who {
	case played.Guest:
		return Said("Guest")
	case played.Machine:
		return Said("Computer")
	default:
		p, _ := t.Book.Player(s.Player)
		return p.Name
	}
}

func (t *Desk[O]) Called(g played.Game[O], at int) ink.Words {
	if g.Seats[at].Who == played.Machine {
		return Said("Computer, " + t.Level(g, at))
	}
	return t.Sitter(g, at)
}

func (t *Desk[O]) Spoken(g played.Game[O], at int) string {
	if w := t.Sitter(g, at); w.Typed != "" {
		return w.Typed
	}
	return t.app.Side(at)
}

// Level is what the computer in a seat plays at.
func (t *Desk[O]) Level(g played.Game[O], at int) string { return t.set.Levels[g.Seats[at].Level].Name }

// Counts is what a game counts for in a word.
func Counts[O any](g played.Game[O]) string {
	if g.Rated {
		return "rated"
	}
	return "casual"
}

// FrontView is the front page: Open is the game to go on with, nil for none; Turn is the lines under it.
// More, Games and Players are empty where there is nothing to say.
type FrontView[O any] struct {
	Open                 *Row[O]
	Turn                 []string
	More, Games, Players string
}

// Front is the front page; lines are what is said under an unfinished game.
func (t *Desk[O]) Front(lines func(played.Game[O]) []string) (v FrontView[O]) {
	if n := len(t.Book.Games(nil)); n > 0 {
		v.Games = fmt.Sprintf("%d kept", n)
	}
	v.Players = Many(len(t.Book.Players()), "name") + ", local ratings"
	open := t.Book.Games(going[O])
	if len(open) == 0 {
		return v
	}
	r := t.row(open[0])
	v.Open, v.Turn = &r, lines(open[0])
	switch more := len(open) - 1; more {
	case 0:
	case 1:
		v.More = "1 more unfinished " + t.set.Noun + " is under Games."
	default:
		v.More = fmt.Sprintf("%d more unfinished %s are under Games.", more, strings.TrimPrefix(Many(more, t.set.Noun), fmt.Sprint(more, " ")))
	}
	return v
}
