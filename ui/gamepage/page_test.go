package gamepage

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"
	"remarkablepro-common/ui/theme"
)

type act int

const (
	menu act = iota
	press
	other
)

func page(t *testing.T, l surface.Layout) *Page[act] {
	t.Helper()
	f, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return New(f, l, menu)
}

// dark counts the pixels of a part that are not white.
func dark(img *image.RGBA, r image.Rectangle) (n int) {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if img.RGBAAt(x, y) != theme.White {
				n++
			}
		}
	}
	return n
}

func typed(s string) ink.Words { return ink.Words{Typed: s} }

func TestAPageHasTheShapeOfItsLayout(t *testing.T) {
	t.Parallel()
	for l, want := range map[surface.Layout]image.Point{
		surface.Landscape: {X: screens.LongSide, Y: screens.ShortSide}, surface.Portrait: {X: screens.ShortSide, Y: screens.LongSide},
	} {
		p := page(t, l)
		if got := p.Img.Bounds().Max; got != want || p.Wide != (l == surface.Landscape) {
			t.Errorf("%s is %v", l, got)
		}
		p.Titled("A title", "a line under it", image.NewRGBA(image.Rect(0, 0, 50, 100)))
		p.Along(Tool[act]{Home, "Home", press}, Tool[act]{Pencil, "Notes", other})
		if len(p.Cut) != 0 || len(p.Spots) != 3 {
			t.Errorf("%s cuts %q with %d places to tap", l, p.Cut, len(p.Spots))
		}
		for _, s := range p.Spots {
			if s.Box.Dx() < Target || s.Box.Dy() < Target || !s.Box.In(p.Img.Bounds()) {
				t.Errorf("%s: %v is too small or off the page", l, s.Box)
			}
		}
	}
}

// What has no room is told as cut, which the apps' own tests over every page then find.
func TestWhatHasNoRoomIsTold(t *testing.T) {
	t.Parallel()
	const narrow = 120
	long := strings.Repeat("far too long ", 9)
	many := make([]Tool[act], 12)
	for i := range many {
		many[i] = Tool[act]{Home, "A long label", press}
	}
	for name, draw := range map[string]func(*Page[act]){
		"a line":     func(p *Page[act]) { p.Say(long, 0, 100, narrow, Said, canvas.Sans, canvas.Start) },
		"a sentence": func(p *Page[act]) { p.Tell(long, 0, 100, narrow, Said, Said, 2, canvas.Sans, canvas.Start) },
		"a name": func(p *Page[act]) {
			p.Names([]ink.Words{typed(long)}, 0, 100, narrow, Said, Label, canvas.Sans, theme.Black, canvas.Start)
		},
		"the foot": func(p *Page[act]) { p.Along(many...) },
	} {
		p := page(t, surface.Portrait)
		if draw(p); len(p.Cut) != 1 {
			t.Errorf("%s: %d told as cut", name, len(p.Cut))
		}
	}
	p := page(t, surface.Portrait)
	if y := p.Tell("one two", 0, 100, 1000, Said, 50, 2, canvas.Sans, canvas.Start); y != 150 || len(p.Cut) != 0 {
		t.Errorf("one line ends at %d, cut %q", y, p.Cut)
	}
}

// A name by hand stands in the line beside typed words, white on a button that is on.
func TestANameByHand(t *testing.T) {
	t.Parallel()
	hand := ink.Words{Strokes: []ink.Stroke{ink.Drawn(ink.Pen(0), ink.Black, []ink.Point{{X: 0, Y: 0}, {X: 90, Y: 60}, {X: 200, Y: 10}})}}
	r := screens.Rect(100, 200, 400, 120)
	inner := r.Inset(r.Dy() / 4)
	off, on, bare := page(t, surface.Portrait), page(t, surface.Portrait), page(t, surface.Portrait)
	off.Push(r, Choice{Name: hand}, bold, canvas.SansBold, press, 1)
	on.Push(r, Choice{Name: hand, On: true}, bold, canvas.SansBold, press, 1)
	bare.Push(r, Choice{Name: ink.Words{Strokes: []ink.Stroke{}}}, bold, canvas.SansBold, press, 1)
	all := inner.Dx() * inner.Dy()
	if a, b := dark(off.Img, inner), dark(on.Img, inner); a == 0 || a > all/2 || b == all || b < all/2 {
		t.Errorf("of %d pixels %d are dark where it is off and %d where it is on", all, a, b)
	}
	if dark(bare.Img, inner) != 0 {
		t.Error("a name with nothing written shows something")
	}
	for _, a := range []canvas.Anchor{canvas.Start, canvas.Middle, canvas.End} {
		off.Names([]ink.Words{hand, typed(" won")}, 800, 900, 700, 50, Said, canvas.Sans, theme.Black, a)
	}
	if len(off.Cut) != 0 {
		t.Errorf("cut %q", off.Cut)
	}
}

func TestButtonsAnswerWhereTheyAre(t *testing.T) {
	t.Parallel()
	p := page(t, surface.Landscape)
	row := screens.Rect(100, 300, 900, 110)
	p.Choices(row, []Choice{{Name: typed("One"), Under: "a line"}, {Name: typed("Two"), On: true}}, bold, press, 5)
	p.Choices(row.Add(image.Pt(0, 200)), []Choice{{Name: typed("Three")}}, Said, other, 0)
	p.Button(row.Add(image.Pt(0, 400)), "Go", true, bold, other, 9)
	second := Across(row, 2, 1, apart)
	if s, ok := spots.Hit(p.Spots, second.Min.Add(image.Pt(5, 5)), nowhere); !ok || s.Act != press || s.At != 6 {
		t.Errorf("the second choice asks for %+v", s)
	}
	if second.Max.X != row.Max.X || len(p.Spots) != 4 || len(p.Cut) != 0 {
		t.Errorf("%v, %d places, cut %q", second, len(p.Spots), p.Cut)
	}
	n := len(p.Spots)
	p.Step(screens.Rect(100, 1000, 120, 100), 1, true, true, press, 1)
	p.Step(screens.Rect(300, 1000, 120, 100), -1, false, false, press, -1)
	if len(p.Spots) != n+1 {
		t.Error("an arrow that leads nowhere answers, else one that leads on does not")
	}
}

func nowhere(act) bool { return false }

func TestToolsAndPlates(t *testing.T) {
	t.Parallel()
	p := page(t, surface.Landscape)
	p.Down(100, 200, 400, Tool[act]{Try, "Try", press}, Tool[act]{Resign, "Resign", other})
	if d := p.Spots[1].Box.Min.Y - p.Spots[0].Box.Min.Y; d != ToolStep || p.Spots[0].Box.Dy() < Target {
		t.Errorf("tools are %d apart", d)
	}
	var pieces []image.Rectangle
	piece := func(r image.Rectangle) { pieces = append(pieces, r) }
	wide, narrow := screens.Rect(700, 200, 700, 150), screens.Rect(700, 500, 560, 150)
	p.Seat(wide, Plate{Name: typed("Player 1"), Under: "rating 1200", Clock: "4:35", Tag: "to move", Strong: true}, piece)
	p.Seat(narrow, Plate{Name: typed("Player 2")}, piece)
	if len(pieces) != 2 || pieces[0].Dx() <= pieces[1].Dx() || !pieces[0].In(wide) || !pieces[1].In(narrow) || len(p.Cut) != 0 {
		t.Errorf("pieces at %v, cut %q", pieces, p.Cut)
	}
}

// A long name beside a clock of five characters has the piece smaller, then ends early, never under the clock.
func TestANameKeepsClearOfItsClock(t *testing.T) {
	t.Parallel()
	narrow := screens.Rect(700, 500, 490, 158)
	piece := func(of *int) func(image.Rectangle) { return func(r image.Rectangle) { *of = r.Dx() } }
	short, long, alone := 0, 0, 0
	p := page(t, surface.Portrait)
	p.Seat(narrow, Plate{Name: typed("Ann"), Clock: "10:00"}, piece(&short))
	p.Seat(narrow, Plate{Name: typed("A very long name indeed"), Clock: "10:00"}, piece(&long))
	p.Seat(narrow, Plate{Name: typed("A name that is longer than its plate")}, piece(&alone))
	if long >= short || alone >= short || len(p.Cut) != 0 {
		t.Errorf("pieces of %d, %d and %d, cut %q", short, long, alone, p.Cut)
	}
}

func TestEverySignShows(t *testing.T) {
	t.Parallel()
	const half = 45
	for s := Home; s <= Person; s++ {
		p := page(t, surface.Portrait)
		p.Draw(s, 500, 500, theme.Black)
		at := image.Rect(500-half, 500-half, 500+half, 500+half)
		if in := dark(p.Img, at); in == 0 || in != dark(p.Img, p.Img.Bounds()) {
			t.Errorf("sign %d shows %d pixels in its place", s, in)
		}
	}
}

func TestTheMarkAndTheMenu(t *testing.T) {
	t.Parallel()
	p := page(t, surface.Portrait)
	if x := p.Mark(nil, 40, 10, 100); x != 40 {
		t.Errorf("no mark ends at %d", x)
	}
	if x := p.Mark(image.NewRGBA(image.Rect(0, 0, 20, 10)), 40, 10, 100); x != 240 {
		t.Errorf("one twice as wide as it is tall ends at %d", x)
	}
}
