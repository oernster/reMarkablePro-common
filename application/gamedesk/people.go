package gamedesk

import (
	"fmt"

	"remarkablepro-common/application/gamebook"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/letters"
	"remarkablepro-common/domain/played"
)

// naming is a name being written: that of a player there is, else of a new one.
type naming struct {
	player int
	name   ink.Words
	types  bool
}

// nameLetters is how many letters a typed name has at most.
const nameLetters = 16

// people answers a tap on the lists and on the players' pages.
func (t *Desk[O]) people(a Act, at int) {
	switch a {
	case Narrow:
		t.narrows(at)
	case OpenGame:
		if g, ok := t.Book.Game(at); ok {
			if t.Opens(g); g.Over() {
				t.S.Page = Replay
			}
		}
	case OpenPlayer:
		if t.picks != None {
			seat := &t.app.Seats()[t.picks]
			seat.Player, seat.Who = at, played.Named
			t.picks, t.S.Page = None, New
			return
		}
		t.S.Page, t.S.Player = Player, at
	case AddPlayer:
		t.naming, t.S.Page = naming{}, Naming
	case Rename:
		p := t.Looked()
		t.naming, t.S.Page = naming{player: p.ID, name: p.Name, types: len(p.Name.Strokes) == 0}, Naming
	case TheirGames:
		t.S.Page, t.S.List = Games, 0
		clear(t.S.Narrowed)
		for i, n := range t.set.Narrowings {
			if n.Player {
				t.S.Narrowed[i] = t.S.Player
			}
		}
	case KeepName:
		t.keepsName()
	case TypeName:
		t.naming.types = !t.naming.types
		t.naming.name = ink.Words{}
	case ClearName:
		t.naming.name = ink.Words{}
	}
}

// Looked is the player whose page it is.
func (t *Desk[O]) Looked() played.Player {
	p, _ := t.Book.Player(t.S.Player)
	return p
}

// keepsName keeps the name written; an empty one is asked for again.
func (t *Desk[O]) keepsName() {
	n := t.naming
	if n.name.Empty() {
		t.Says = "Write a name first."
		return
	}
	if n.player != 0 {
		if err := t.Book.Rename(n.player, n.name); err != nil {
			t.Says = NotMade
			return
		}
		t.S.Page = Player
		return
	}
	if _, err := t.Book.Add(n.name); err != nil {
		t.Says = NotMade
		return
	}
	t.S.Page = Players
}

// NamingView is the page a name is written on.
type NamingView struct {
	Title string
	Name  ink.Words
	Types bool
}

// Naming is that page; Named puts another name there, Types enters a letter and Jot opens it for the pen.
func (t *Desk[O]) Naming() NamingView {
	v := NamingView{Title: "Add a player", Name: t.naming.name, Types: t.naming.types}
	if t.naming.player != 0 {
		v.Title = "Change a name"
	}
	return v
}

func (t *Desk[O]) Named(w ink.Words) { t.naming.name = w }

func (t *Desk[O]) Types(letter string, deletes bool) {
	t.Says = ""
	t.naming.name = t.naming.name.Typing(letters.Entered(t.naming.name.Typed, letter, deletes, nameLetters))
}

func (t *Desk[O]) Jot() *notebook.Notebook { return t.kit.Jot(t.naming.name.Strokes) }

// Someone is a player in the list of them. All are their finished games.
type Someone struct {
	ID            int
	Name          ink.Words
	Played        string
	Rating, Rated string
	All           gamebook.Tally
}

// Listing is a page of a list: From and To of Of, with Pages in all.
type Listing struct{ Page, Pages, From, To, Of int }

// listed is the page showing of a list of n with so many to a page.
func (t *Desk[O]) listed(n, each int) Listing {
	pages := max(1, (n+each-1)/each)
	at := min(t.S.List, pages-1)
	return Listing{Page: at, Pages: pages, From: at * each, To: min(n, (at+1)*each), Of: n}
}

// PlayersView is a page of the players. Title asks for one where a seat waits for it; Pool says which ratings
// are shown.
type PlayersView struct {
	Title, Pool string
	Of          []Someone
	Listing
}

// Everyone is a page of the players with so many on it.
func (t *Desk[O]) Everyone(each int) PlayersView {
	v := PlayersView{Title: "Players", Pool: t.set.PoolName}
	if t.picks != None {
		v.Title = "Who plays " + Lower(t.app.Side(t.picks)) + "?"
	}
	all := t.Book.Players()
	v.Listing = t.listed(len(all), each)
	for _, p := range all[v.From:v.To] {
		s := Someone{ID: p.ID, Name: p.Name, Played: "no games yet", All: t.Book.Tally(p.ID, nil)}
		if y := s.All; y.Games > 0 {
			s.Played = fmt.Sprintf("%s: %d won, %d drawn, %d lost", Many(y.Games, "game"), y.Won, y.Drawn, y.Lost)
		}
		r := t.Book.Ratings(p.ID, t.set.Pool)
		s.Rating, s.Rated = fmt.Sprint(r[len(r)-1]), fmt.Sprintf("%d rated", len(r)-1)
		if t.set.Someone != nil {
			t.set.Someone(&s)
		}
		v.Of = append(v.Of, s)
	}
	return v
}

// Figures is a table on a player's page: each row a name with a number under every head.
type Figures struct {
	Title string
	Heads []string
	Rows  []Figure
}

// Figure is a row of one.
type Figure struct {
	Name string
	Of   []int
}

// Ended are the heads of a table of how games ended and Counted a row of it.
var Ended = []string{"games", "won", "drawn", "lost"}

func Counted(name string, y gamebook.Tally) Figure {
	return Figure{name, []int{y.Games, y.Won, y.Drawn, y.Lost}}
}

// PlayerView is a player's page. Ratings begin with the one before the first game shown, which is number First;
// all of them but the first are Rated. Tables and Buttons are the app's.
type PlayerView struct {
	Name    ink.Words
	Tables  []Figures
	Title   string // of the ratings
	Each    string // what one of them came from, such as a match; empty for a game
	Ratings []int
	First   int
	Rated   int
	Says    string
	Buttons []Button
}

// shownRatings is how many of the last ratings a player's page has room for.
const shownRatings = 9

// PlayerView is the page of the player looked at, with the ratings of the games that wanted answers.
func (t *Desk[O]) PlayerView(wanted func(played.Game[O]) bool) PlayerView {
	p := t.Looked()
	v := PlayerView{Name: p.Name, Ratings: t.Book.Ratings(p.ID, wanted)}
	v.Rated = len(v.Ratings) - 1
	v.First = max(0, len(v.Ratings)-shownRatings)
	v.Ratings = v.Ratings[v.First:]
	v.Buttons = []Button{{Label: "Change name", Act: Rename}}
	if len(t.Book.Games(func(g played.Game[O]) bool { return g.Has(p.ID) })) > 0 {
		v.Buttons = append(v.Buttons, Button{Label: "Their games", Act: TheirGames})
	}
	return v
}
