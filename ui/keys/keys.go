// Package keys is a keyboard on the screen: where its keys sit, which one a
// tap is on and how they and the box they type in are drawn. An app may add
// keys of its own that do something else.
package keys

import (
	"image"
	"strings"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Doing is what a key does other than enter what it shows.
type Doing int

const (
	Typing Doing = iota
	Space
	Delete
	// Own is the first of an app's own.
	Own
)

// Key is one key: Types is what it enters, empty for one named by Does, which
// shows Label.
type Key struct {
	Box   image.Rectangle
	Types string
	Does  Doing
	Label string
}

// Rows of a board: its letters; those with the figures and signs a note needs,
// a row being left for the wide keys.
var (
	Letters = []string{"qwertyuiop", "asdfghjkl", "zxcvbnm"}
	Writing = []string{"1234567890", "qwertyuiop", "asdfghjkl'", "zxcvbnm,.-", ""}
)

// Sizes of a board's keys and of what is written on them.
const (
	Gap    = 14
	Height = 116
	Px     = 64

	columns = 10 // the longest row, whose keys are one unit wide
)

// Tall is how much height a board of rows takes.
func Tall(rows []string) int { return len(rows)*(Height+Gap) - Gap }

// Board places keys in rows, width wide with its top left corner at. A
// shorter row starts half a unit in for each two keys it lacks, except the last,
// which Space and Delete fill.
func Board(at image.Point, width int, rows []string) []Key {
	var out []Key
	unit := (width + Gap) / columns
	for r, letters := range rows {
		y := at.Y + r*(Height+Gap)
		x := at.X
		last := r == len(rows)-1
		if !last {
			x += (columns - len(letters)) * unit / 2
		}
		for _, l := range letters {
			out = append(out, Key{Box: screens.Rect(x, y, unit-Gap, Height), Types: string(l)})
			x += unit
		}
		if last {
			wide := []Key{{Does: Space, Label: "Space"}, {Does: Delete, Label: "Delete"}}
			each := (at.X + width + Gap - x) / len(wide)
			for i, k := range wide {
				k.Box = screens.Rect(x+i*each, y, each-Gap, Height)
				out = append(out, k)
			}
		}
	}
	return out
}

// Figures are the keys of a number in r, three to a row, with what takes the last
// one off. Signed adds the sign of a figure under nothing beside the point.
func Figures(r image.Rectangle, signed bool) (out []Key) {
	const across, down, apart = 3, 4, 20
	w, h := (r.Dx()-(across-1)*apart)/across, (r.Dy()-(down-1)*apart)/down
	at := func(i int) image.Rectangle {
		return screens.Rect(r.Min.X+i%across*(w+apart), r.Min.Y+i/across*(h+apart), w, h)
	}
	for i, types := range []string{"7", "8", "9", "4", "5", "6", "1", "2", "3", ".", "0"} {
		k := Key{Box: at(i), Types: types}
		if types == "." && signed {
			half := (w - apart) / 2
			k.Box.Max.X = k.Box.Min.X + half
			sign := k.Box.Add(image.Pt(half+apart, 0))
			out = append(out, Key{Box: sign, Types: "-"})
		}
		out = append(out, k)
	}
	return append(out, Key{Box: at(across*down - 1), Does: Delete, Label: "Delete"})
}

// Pressed is the key of keys at p.
func Pressed(keys []Key, p image.Point) (Key, bool) {
	for _, k := range keys {
		if p.In(k.Box) {
			return k, true
		}
	}
	return Key{}, false
}

// Draw draws keys.
func Draw(c canvas.Canvas, keys []Key) {
	for _, k := range keys {
		label, px := strings.ToUpper(k.Types), Px
		if k.Does != Typing {
			label, px = k.Label, screens.StoryPx
		}
		screens.Button(c, k.Box, label, px)
	}
}

// Typed draws what has been entered in r with a cursor after it.
func Typed(c canvas.Canvas, r image.Rectangle, s string, px int) {
	const inset, cursor, rise = 28, 5, 20
	screens.Boxed(c, r, screens.ButtonEdge)
	x := c.Text(s, r.Min.X+inset, r.Min.Y+r.Dy()/2+screens.LabelDrop(px), px, true, theme.Black, canvas.Start)
	if strings.HasSuffix(s, " ") {
		x = max(x, r.Min.X+inset+c.TextWidth(s, px, true))
	}
	c.Fill(image.Rect(x+cursor, r.Min.Y+rise, x+cursor+cursor, r.Max.Y-rise), theme.Black)
}
