package plot

import (
	"cmp"
	"image"
	"math"
	"slices"
	"strings"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// How a name fits its land: it may run past the widest part of the land by so
// much and no further, so a small land's name still reads as its own.
const (
	nameSpill   = 2.6
	nameOver    = 150
	nameLine    = 1.15 // from one line to the next, of the size
	nameRise    = 0.95 // from a line's top to its baseline
	nameSide    = 6    // kept clear either side
	nameHalo    = 4    // the white round a letter
	fewestWords = 1
)

// Names writes the names of lands on a map, the most important first.
type Names struct {
	Canvas canvas.Canvas
	// Room is where a name may lie; Sizes are those it may have, the first that
	// fits being taken.
	Room  image.Rectangle
	Sizes []int
	// Taken is what no name may touch; each name written is added to it.
	Taken []image.Rectangle
}

// Write writes name about the middle of span, where its land is widest: on one
// line, else the two that need least width; not at all where it would touch
// something taken.
func (n *Names) Write(name string, span Run) {
	if span.Width() == 0 {
		return
	}
	for _, px := range n.Sizes {
		if box, written, ok := n.fits(name, px, span); ok {
			n.Taken = append(n.Taken, box)
			for i, l := range written {
				halo(n.Canvas, l, image.Pt((span.From+span.To)/2, box.Min.Y+int(float64(px)*(nameRise+nameLine*float64(i)))), px)
			}
			return
		}
	}
}

// lines are the ways to write a name: on one line, then on two parted at any
// word.
func lines(name string) [][]string {
	out := [][]string{{name}}
	words := strings.Fields(name)
	for i := fewestWords; i < len(words); i++ {
		out = append(out, []string{strings.Join(words[:i], " "), strings.Join(words[i:], " ")})
	}
	return out
}

// fits is the first way to write name at px about the middle of span that lies
// within the room and off everything taken.
func (n *Names) fits(name string, px int, span Run) (image.Rectangle, []string, bool) {
	type way struct {
		lines []string
		width int
	}
	var ways []way
	for _, l := range lines(name) {
		w := 0
		for _, s := range l {
			w = max(w, n.Canvas.StyledWidth(s, px, canvas.SansBold))
		}
		ways = append(ways, way{l, w})
	}
	slices.SortStableFunc(ways, func(a, b way) int {
		return cmp.Or(cmp.Compare(len(a.lines), len(b.lines)), cmp.Compare(a.width, b.width))
	})
	mid := (span.From + span.To) / 2
	for _, w := range ways {
		if float64(w.width) > float64(span.Width())*nameSpill || w.width > span.Width()+nameOver {
			continue
		}
		tall := int(math.Ceil(float64(len(w.lines)*px) * nameLine))
		box := image.Rect(mid-w.width/2-nameSide, span.Y-tall/2, mid+(w.width+1)/2+nameSide, span.Y+(tall+1)/2)
		if box.In(n.Room) && !slices.ContainsFunc(n.Taken, box.Overlaps) {
			return box, w.lines, true
		}
	}
	return image.Rectangle{}, nil, false
}

// halo writes s about at in black with a white edge, so it reads on any
// colour.
func halo(c canvas.Canvas, s string, at image.Point, px int) {
	const around = 8
	for i := range around {
		dy, dx := math.Sincos(2 * math.Pi * float64(i) / around)
		c.StyledText(s, at.X+int(math.Round(nameHalo*dx)), at.Y+int(math.Round(nameHalo*dy)), px, canvas.SansBold, theme.White, canvas.Middle)
	}
	c.StyledText(s, at.X, at.Y, px, canvas.SansBold, theme.Black, canvas.Middle)
}
