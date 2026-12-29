package gamedesk

import (
	"fmt"
	"slices"
	"time"

	"remarkablepro-common/domain/gameclock"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/played"
)

// Plate is a player beside the board. Tag is said on the one whose turn it is or who won; More is a second line.
type Plate struct {
	Name                    ink.Words
	Under, More, Clock, Tag string
}

// Button is one on a page besides the tools along its foot.
type Button struct {
	Label  string
	Act    Act
	At     int
	Strong bool
}

// Table is a game's page without its board: the game itself, moves being tried in it or an ended one played
// through.
type Table struct {
	Title, Info, Said, Key string
	Plates                 []Plate
	// Live is whether the board answers and Covered whether it is hidden.
	Live, Covered bool
	Buttons       []Button
	Beside        string
	Tools         []Act
	// Steps is how many steps there are to go through; Step how many show.
	Steps, Step int
	Trying      bool
}

// Table is a game's page with what is the same in every game; under are the lines beneath the names.
func (t *Desk[O]) Table(under func(g played.Game[O], seat int) string) Table {
	g := t.Sit.Game()
	v := Table{Title: t.set.Name, Info: t.app.About(g), Live: t.Live()}
	for i := range g.Seats {
		v.Plates = append(v.Plates, t.plate(g, i, under(g, i)))
	}
	return v
}

func (t *Desk[O]) plate(g played.Game[O], at int, under string) Plate {
	p := Plate{Name: t.Sitter(g, at), Under: under}
	switch s := g.Seats[at]; {
	case s.Who == played.Machine:
		p.Under = t.Level(g, at)
	case g.Rated && s.Who == played.Named:
		p.Under = fmt.Sprintf("rating %d", t.Rating(g, s.Player))
	}
	if g.Clock.Timed() {
		left, _ := g.Clock.Parts(t.Sit.Left(at))
		p.Clock = gameclock.Shown(left)
	}
	if !g.Over() && at == t.Sit.Turn() {
		p.Tag = "to move"
	}
	return p
}

// Rating is a player's own in the pool of a game.
func (t *Desk[O]) Rating(g played.Game[O], player int) int {
	r := t.Book.Ratings(player, func(o played.Game[O]) bool { return t.set.Kin(g, o) })
	return r[len(r)-1]
}

// Paused fills in a page whose board is covered; board is what is covered.
func (t *Desk[O]) Paused(v *Table, board string) {
	v.Covered, v.Key, v.Beside, v.Tools = true, "", t.Why, []Act{GoHome}
	v.Said = board + " is covered."
	if t.Sit.Game().Clock.Timed() {
		v.Said = "The clocks are stopped. " + v.Said
	}
	v.Buttons = []Button{{Label: "Go on", Act: Resume, Strong: true}}
}

// Question fills in what is asked with its answers, where it is one that every app asks.
func (t *Desk[O]) Question(v *Table) {
	yes, no := "", ""
	switch t.Ask {
	case AskResign:
		v.Said, yes, no = "Resign? "+t.Spoken(t.Sit.Game(), 1-t.Resigns())+" then wins.", "Yes, resign", "No, play on"
	case AskCasual:
		v.Said, yes, no = "Make this "+t.set.Noun+" casual?", "Yes, make it casual", "No, keep it rated"
		v.Beside = "It then changes no rating, which cannot be undone."
	case AskDelete:
		v.Said, yes, no = "Delete this "+t.set.Noun+"?", "Yes, delete it", "No, keep it"
		v.Beside = "Its moves and its notes go. No result is kept."
	default:
		return
	}
	v.Answers(yes, no)
}

// Answers gives a question its two buttons and takes away what does not belong beside one.
func (v *Table) Answers(yes, no string) {
	v.Key, v.Tools = "", []Act{GoHome}
	v.Buttons = []Button{{Label: yes, Act: Yes, Strong: true}, {Label: no, Act: No}}
}

// Fault fills in that the computer found no move.
func (v *Table) Fault() {
	v.Said, v.Buttons = "The computer could not find a move.", []Button{{Label: "Try again", Act: TryAgain, Strong: true}}
}

// SeatView is who plays a side: Levels are there where the computer does.
type SeatView struct {
	Side   string
	Who    []Choice
	Acts   []Act // of Who
	Levels []Choice
}

// SeatView is a seat of a new game, called side; one that may be empty offers nobody as well.
func (t *Desk[O]) SeatView(at int, side string, empty bool) SeatView {
	seat := t.app.Seats()[at]
	p, _ := t.Book.Player(seat.Player)
	v := SeatView{Side: side, Acts: []Act{SeatNamed, SeatAnother, SeatGuest, SeatMachine},
		Who: []Choice{{Name: p.Name}, {Name: Said("Another")}, {Name: Said("Guest")}, {Name: Said("Computer")}}}
	if empty {
		v.Who, v.Acts = append(v.Who, Choice{Name: Said("Nobody")}), append(v.Acts, SeatNobody)
	}
	v.Who[slices.Index(v.Acts, sits[seat.Who])].On = true
	if seat.Who == played.Machine {
		for i, l := range t.set.Levels {
			v.Levels = append(v.Levels, Choice{Name: Said(l.Name), Under: l.Does, On: i == seat.Level})
		}
	}
	return v
}

// Chosen is the name of who has the seat.
func (v SeatView) Chosen() ink.Words {
	return v.Who[slices.IndexFunc(v.Who, func(c Choice) bool { return c.On })].Name
}

// sits is the act that puts each kind of player in a seat.
var sits = map[played.Sitter]Act{played.Named: SeatNamed, played.Guest: SeatGuest, played.Machine: SeatMachine, played.Absent: SeatNobody}

// seats answers a tap on the seats of a new game.
func (t *Desk[O]) seats(a Act, at int) {
	of := t.app.Seats()
	switch a {
	case SeatAnother:
		t.picks, t.S.Page, t.S.List = at, Players, 0
	case SeatLevel:
		of[at/len(t.set.Levels)].Level = at % len(t.set.Levels)
	default:
		for who, act := range sits {
			if act == a {
				of[at].Who = who
			}
		}
	}
}

// SoundSeats reports whether seats read from a file are ones this app could have chosen, those from open on
// being ones that may be empty.
func (t *Desk[O]) SoundSeats(of []played.Seat, open int) bool {
	for i, s := range of {
		most := played.Sitters
		if i >= open {
			most = played.Absent + 1
		}
		if s.Who < 0 || s.Who >= most || s.Level < 0 || s.Level >= len(t.set.Levels) {
			return false
		}
	}
	return true
}

// Taken are the seats a game begins with: what a seat was before is no part of it and an empty one is left out.
func Taken(of []played.Seat) (out []played.Seat) {
	for _, s := range of {
		switch s.Who {
		case played.Named:
			s.Level = 0
		case played.Guest:
			s = played.Seat{Who: played.Guest}
		case played.Machine:
			s.Player = 0
		default:
			continue
		}
		out = append(out, s)
	}
	return out
}

// Dial is a time to choose with an arrow each way.
type Dial struct {
	Value    string
	Down, Up bool
}

// Dialled is a time of a ladder as it is chosen.
func Dialled(ladder []time.Duration, at time.Duration) Dial {
	return Dial{gameclock.Said(at), gameclock.Step(ladder, at, false) != at, gameclock.Step(ladder, at, true) != at}
}
