package atlas_test

import (
	"fmt"
	"image"
	"slices"
	"strings"
	"testing"

	words "remarkablepro-common/application/atlas"
	"remarkablepro-common/testkit/atlaskit"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/theme"
)

const (
	addThing  = openThing + 1
	backThing = openThing + 2
)

// compared are so many rows of three things whose values are so long.
func compared(rows, long int) (out []words.Compared) {
	for i := range rows {
		cell := strings.Repeat("reed ", long)
		out = append(out, words.Compared{Name: fmt.Sprint("Row ", i), Cells: []string{cell, cell, cell}})
	}
	return out
}

func standing(names ...string) (of []atlas.Standing) {
	for _, n := range names {
		of = append(of, atlas.Standing{Shown: atlas.Shown{Otherwise: func(image.Rectangle) {}}, Name: n, Tag: "Model"})
	}
	return of
}

// Two or three things stand side by side, each answering with its place; where one is missing the
// button that adds it stands, unless a question is asked.
func TestThingsAbreast(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		g := p.Shell()
		at := atlas.For(g.Layout).Abreast(3, 350, 60)
		for _, c := range []struct {
			names []string
			asks  string
			add   string
			adds  int
		}{
			{[]string{"Pen", "Quill pen"}, "", "Add a thing", 1},
			{[]string{"Pen", "Quill pen"}, "Which one gives way? Tap it.", "", 0},
			{[]string{"Pen", "Quill pen", strings.Repeat("Penholder ", 9)}, "", "Add a thing", 0},
		} {
			s := p.Head(head)
			s.Abreast(nil, standing(c.names...), [][]words.Compared{compared(7, 2)}, at, openThing, c.asks, atlas.Button{Label: c.add, Act: addThing})
			d := s.Finish(head)
			f.Fits(fmt.Sprint(c.names), d)
			if len(acts(d, openThing)) != len(c.names) || len(acts(d, addThing)) != c.adds {
				f.Errorf("%q lead to %v and add %v", c.names, acts(d, openThing), acts(d, addThing))
			}
			if inkedIn(d.Frame, at.Side) != (c.asks != "") {
				f.Errorf("a question stands there: %t", c.asks == "")
			}
		}
	})
}

// Of rows that say less from one to the next the first with room are drawn; the last ones are
// told of where they have none either.
func TestShorterRowsWhereThereIsNoRoom(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		at := atlas.For(p.Shell().Layout).Abreast(3, 350, 0)
		draw := func(rows ...[]words.Compared) []string {
			s := p.Blank()
			s.Abreast(nil, standing("Pen"), rows, at, openThing, "", atlas.Button{})
			return s.Cut
		}
		if cut := draw(compared(7, 90), compared(7, 2)); len(cut) != 0 {
			f.Errorf("the shorter rows are cut: %q", cut)
		}
		if cut := draw(compared(7, 2), compared(7, 90)); len(cut) != 0 {
			f.Errorf("the first with room are not those drawn: %q", cut)
		}
		if cut := draw(compared(7, 90)); len(cut) != 1 {
			f.Errorf("rows with no room are told as %q", cut)
		}
	})
}

// Rows stand further apart where there is room to spare, never by more than was asked.
func TestAirBetweenRows(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		const air, wide = 90, 1500
		rules := func(tall, air int) (at []int) {
			r := image.Rect(atlas.Margin, atlas.PageTop, atlas.Margin+wide, atlas.PageTop+tall)
			table := atlas.Table{Names: r, Rows: r, Columns: atlas.Grid(image.Rect(r.Min.X+300, r.Min.Y, r.Max.X, r.Max.Y), 3, 1, 0), Air: air}
			s := p.Blank()
			s.Compared(compared(3, 1), table)
			for y := r.Min.Y; y < r.Max.Y; y++ { // left of any letter
				if s.Img.RGBAAt(r.Max.X-1, y) != theme.White && (len(at) == 0 || y > at[len(at)-1]+3) {
					at = append(at, y)
				}
			}
			return at
		}
		none, some, tight := rules(800, 0), rules(800, air), rules(threeRows(rules(800, 0)), air)
		if len(none) != 3 || len(some) != 3 {
			f.Fatalf("the rules stand at %v and %v", none, some)
		}
		if some[1]-some[0] <= none[1]-none[0] || some[1]-some[0] > none[1]-none[0]+air {
			f.Errorf("from rule to rule %v after %v", some, none)
		}
		if !slices.Equal(tight, none) {
			f.Errorf("with no room to spare they stand at %v, not %v", tight, none)
		}
	})
}

// threeRows is how tall three rows are by the rules over them.
func threeRows(rules []int) int { return 3 * (rules[1] - rules[0]) }

// picked are groups of so many things.
func picked(of ...int) (groups []atlas.PickGroup) {
	for i, n := range of {
		g := atlas.PickGroup{Name: fmt.Sprint("Group ", i)}
		for k := range n {
			c := atlas.Pickable{Shown: atlas.Shown{Otherwise: func(image.Rectangle) {}}, Name: fmt.Sprint("Pen ", k), Under: "date not known, Museum of Pens in a long street"}
			if k%2 == 0 {
				c.Tag = "Model"
			}
			g.Of = append(g.Of, c)
		}
		groups = append(groups, g)
	}
	return groups
}

// Each thing to pick is on one page with its place among all of them; the groups lead to their
// first pages; with no page chosen it is that of the group near.
func TestPicking(t *testing.T) {
	over(t, func(f atlaskit.Fit, p *atlas.Painter) {
		groups := picked(5, 13, 1)
		at := atlas.For(p.Shell().Layout).Picking(14)
		draw := func(page int) atlas.Drawn {
			s := p.Head(head)
			s.Picking(nil, "Which one stands beside the pen?", groups, at, 1, page, openThing, atlas.Button{Label: "Back", Act: backThing})
			return s.Finish(head)
		}
		var seen []int
		for page := range 4 {
			d := draw(page)
			f.Fits(fmt.Sprint("page ", page), d)
			seen = append(seen, acts(d, openThing)...)
			if len(acts(d, backThing)) != 1 {
				f.Error("there is no way back")
			}
		}
		if len(seen) != 19 || !slices.IsSorted(seen) || slices.Compact(seen)[18] != 18 {
			f.Errorf("the pages have %v", seen)
		}
		if got := acts(draw(-1), openThing); got[0] != 5 {
			f.Errorf("it opens at %v", got)
		}
		if got := acts(draw(99), openThing); !slices.Equal(got, []int{18}) {
			f.Errorf("past the last page it shows %v", got)
		}
		groups = picked(1)
		dark := func() (n int) { // points of ink where the photograph of the first card stands
			d := draw(0)
			for y := at.Cards[0].Min.Y + 8; y < at.Cards[0].Max.Y-8; y++ {
				for x := at.Cards[0].Min.X + 8; x < at.Cards[0].Min.X+80; x++ {
					if d.Frame.RGBAAt(x, y).R < 128 {
						n++
					}
				}
			}
			return n
		}
		groups[0].Of[0].Shown = atlas.Shown{Otherwise: func(image.Rectangle) {}}
		if n := dark(); n != 0 {
			f.Errorf("%d points of words stand where the thing is drawn", n)
		}
		groups[0].Of[0].Shown = atlas.Shown{}
		if dark() == 0 {
			f.Error("the words of a thing with nothing to show leave its place empty")
		}
		groups[0].Of[0].Under = strings.Repeat("Museum of Pens ", 9)
		if d := draw(0); len(d.Cut) != 1 {
			f.Errorf("words with no room are told as %q", d.Cut)
		}
	})
}
