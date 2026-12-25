package spots

import (
	"image"
	"slices"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
)

type act int

const (
	lead act = iota
	menu
	press
	back
	turn
)

func sheet(t *testing.T) (*Sheet[act], *canvas.Fonts) {
	t.Helper()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	return &Sheet[act]{Canvas: canvas.NewWhite(fonts, 1000, 800)}, fonts
}

// A tap finds the place drawn there; the few that answer beyond their edges do
// so only where nothing else is.
func TestATapFindsWhatIsDrawnThere(t *testing.T) {
	t.Parallel()
	s, _ := sheet(t)
	button, corner := screens.Rect(100, 100, 300, 100), screens.Rect(100, 210, 80, 80)
	s.Button(button, "Press", false, press, 7)
	s.Button(screens.Rect(500, 100, 300, 100), "On", true, press, 8)
	s.Arrow(screens.Rect(100, 400, 140, 104), 1, true, turn, 1)
	s.Arrow(screens.Rect(300, 400, 140, 104), 1, false, turn, 2)
	s.Spot(corner, menu, 0)
	wide := func(a act) bool { return a == menu }
	for _, c := range []struct {
		at   image.Point
		want Spot[act]
		ok   bool
	}{
		{image.Pt(110, 195), Spot[act]{button, press, 7}, true},
		{image.Pt(110, 205), Spot[act]{corner, menu, 0}, true},
		{image.Pt(310, 410), Spot[act]{}, false},
		{image.Pt(405, 150), Spot[act]{}, false},
	} {
		if got, ok := Hit(s.Spots, c.at, wide); got != c.want || ok != c.ok {
			t.Errorf("at %v: %v, %v", c.at, got, ok)
		}
	}
	if len(s.Cut) > 0 {
		t.Errorf("%q were cut", s.Cut)
	}
}

// Words that do not fit are cut and told, else drawn whole.
func TestWordsThatDoNotFitAreTold(t *testing.T) {
	t.Parallel()
	s, _ := sheet(t)
	const long = "Many more words than one short line can hold"
	s.Words("Short", image.Pt(10, 60), 900, screens.StoryPx, canvas.Sans)
	s.Block(long, image.Pt(10, 160), 400, 60, 9, screens.StoryPx, canvas.Sans)
	if len(s.Cut) > 0 {
		t.Errorf("%q were cut", s.Cut)
	}
	s.Words(long, image.Pt(10, 60), 300, screens.StoryPx, canvas.Sans)
	if end := s.Block(long, image.Pt(10, 160), 300, 60, 2, screens.StoryPx, canvas.Sans); end != 280 {
		t.Errorf("two lines end at %d", end)
	}
	if !slices.Equal(s.Cut, []string{long, long}) {
		t.Errorf("%q were cut", s.Cut)
	}
}

// The buttons that turn pages answer only where there is a page to go to; the
// foot answers with the menu.
func TestTurnsAndFoot(t *testing.T) {
	t.Parallel()
	s, fonts := sheet(t)
	g := screens.For(surface.Portrait, 1).Paged(40, 700, 0)
	for page, want := range [][]act{{back, turn}, {back, turn, turn}, {back, turn}} {
		s.Spots = nil
		s.Turns(g, page, 3, back, turn)
		var got []act
		for _, sp := range s.Spots {
			got = append(got, sp.Act)
		}
		if !slices.Equal(got, want) {
			t.Errorf("page %d answers %v", page, got)
		}
	}
	s.Spots = nil
	foot := screens.Foot{Labels: []string{"One", "Two"}, Sign: func(canvas.Canvas, int, bool) {}, Left: 40, Top: 600, Menu: screens.Rect(900, 600, 60, 60)}
	s.Foot(screens.NewPainter(g, fonts), foot, 0, lead, menu)
	if len(s.Spots) != 3 || s.Spots[1].At != 1 || s.Spots[2] != (Spot[act]{foot.Menu, menu, 0}) {
		t.Errorf("the foot answers %v", s.Spots)
	}
}
