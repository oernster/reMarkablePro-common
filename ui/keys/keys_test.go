package keys

import (
	"image"
	"strings"
	"testing"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

const margin = 40

var widths = []int{screens.LongSide - 2*margin, screens.ShortSide - 2*margin}

// Every key is inside the board, touches no other, answers a tap in its middle
// and holds its label.
func TestABoard(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	c := canvas.New(fonts, 1, 1)
	for _, width := range widths {
		for _, rows := range [][]string{Letters, Writing} {
			area := screens.Rect(margin, margin, width, Tall(rows))
			board := Board(area.Min, width, rows)
			if want := len(strings.Join(rows, "")) + 2; len(board) != want {
				t.Fatalf("%d keys, want %d", len(board), want)
			}
			for i, k := range board {
				if !k.Box.In(area) {
					t.Errorf("%+v is outside %v", k, area)
				}
				for _, o := range board[:i] {
					if k.Box.Overlaps(o.Box) {
						t.Errorf("%+v and %+v overlap", k, o)
					}
				}
				if got, ok := Pressed(board, k.Box.Min.Add(k.Box.Size().Div(2))); !ok || got != k {
					t.Errorf("a tap on %+v is on %+v", k, got)
				}
				if w := c.TextWidth(k.Label, screens.StoryPx, true); w > k.Box.Dx()-Gap {
					t.Errorf("%q is %d wide in %d", k.Label, w, k.Box.Dx())
				}
			}
		}
	}
	if _, ok := Pressed(Board(image.Pt(margin, margin), widths[0], Letters), image.Point{}); ok {
		t.Error("a tap beside the board is on a key")
	}
}

// The keys of a number are each figure once with the point and Delete, apart from each
// other within their place; one that may be under nothing has its sign as well.
func TestTheFiguresOfANumber(t *testing.T) {
	t.Parallel()
	const width, height = 1000, 580
	area := screens.Rect(margin, margin, width, height)
	for signed, want := range map[bool]string{false: "7894561230.", true: "7894561230.-"} {
		board, typed := Figures(area, signed), ""
		for i, k := range board {
			typed += k.Types
			if !k.Box.In(area) || k.Box.Empty() || k.Types == "" && (k.Does != Delete || k.Label == "") {
				t.Errorf("%+v is out of its place", k)
			}
			for _, o := range board[:i] {
				if k.Box.Overlaps(o.Box) {
					t.Errorf("%+v and %+v overlap", k, o)
				}
			}
		}
		if len(typed) != len(want) || len(board) != len(want)+1 || strings.Trim(typed, want) != "" {
			t.Errorf("the keys type %q, want %q in some order", typed, want)
		}
	}
}

// A cursor follows what is typed, a space at its end counted.
func TestTheCursorFollows(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	const width, height = 600, 110
	cursor := func(s string) int {
		c := canvas.NewWhite(fonts, width, height)
		Typed(c, c.Img.Bounds(), s, Px)
		for x := width - margin; x > 0; x-- {
			if c.Img.RGBAAt(x, height/2) == theme.Black {
				return x
			}
		}
		return 0
	}
	if none, one, spaced := cursor(""), cursor("i"), cursor("i "); none >= one || one >= spaced {
		t.Errorf("cursors at %d, %d and %d", none, one, spaced)
	}
	c := canvas.NewWhite(fonts, widths[0], Tall(Letters))
	Draw(c, Board(image.Point{}, widths[0], Letters))
	if c.Img.RGBAAt(1, 1) != theme.Black {
		t.Error("no key is drawn")
	}
}
