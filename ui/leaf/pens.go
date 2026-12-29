package leaf

import (
	"image"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
	"remarkablepro-common/ui/writing"
)

// Penned is a box of a page to write in, with what the app knows it by and what is in it.
type Penned struct {
	writing.Box
	Slot  string
	Words ink.Words
}

// pen is a box to write in under its name and the buttons to type in it and to clear it.
type pen struct {
	plain
	leaves.Pen
}

const (
	penLow, penMost       = 190, 330
	penHead, penLabelDown = 74, 50
	penKeyTall, penKeyPx  = 64, 38
	penType, penClear     = 140, 146
	penApart              = 14
	penLine               = 118 // from one line to write on to the next, at the least
	penPx, penStep        = 48, 58
	penInside, penLabelPx = 24, 40
)

func (pen) weight() float64 { return 1 }

func (b pen) high(float64, int) float64 {
	if b.Low > 0 {
		return float64(b.Low)
	}
	return penLow
}

func (b pen) most(w float64, z int) float64 {
	if b.Most > 0 {
		return max(b.high(w, z), float64(b.Most))
	}
	return penMost
}

func (b pen) draw(x, y, w, h float64, _ int) {
	if b.Label != "" {
		room := w
		if b.Type.Does() {
			clear := x + w - penClear
			b.s.key(rectOf(clear-penApart-penType, y, penType, penKeyTall), "Type", b.Type)
			b.s.key(rectOf(clear, y, penClear, penKeyTall), "Clear", b.Clear)
			room -= penClear + penType + penApart + penApart
		}
		b.s.fit(b.Label, x, y+penLabelDown, room, penLabelPx, atlas.LeastPx, leaves.Bold, leaves.Start, theme.Black)
		y, h = y+penHead, h-penHead
	}
	area := rectOf(x, y, w, h)
	b.s.Outline(area, screens.ButtonEdge, theme.Black)
	of := Penned{Slot: b.Slot, Words: b.Words, Box: writing.Box{
		Sheet: writing.Sheet{Area: area, Scale: writing.Fitted(b.Words.Strokes, area)},
		Look:  writing.BoxLook{Px: penPx, Step: penStep, Most: max(1, area.Dy()/penStep), Inside: penInside, Lines: max(1, area.Dy()/penLine)},
	}}
	of.Fill(b.s.Img, b.s.p.fonts, b.Words, area)
	b.s.pens = append(b.s.pens, of)
}

// key is a small button.
func (s *setter) key(r image.Rectangle, label string, act leaves.Act) {
	screens.Button(s.Canvas, r, label, penKeyPx)
	s.does(r, act)
}

// hand draws words written by hand in a place, whole and no larger than most pixels to a unit; it answers
// where they end.
func (s *setter) hand(strokes []ink.Stroke, x, y, w, h, most float64, middled bool) int {
	return writing.Small(s.Img, strokes, ink.Covered(strokes), rectOf(x, y, w, h), most, middled)
}

// penned are the boxes of the page showing, as the run loop writes in them.
type penned struct {
	*pages
	draw func() Drawn
	pens []Penned
}

// Boxes draws the page, once what was written on the one before is kept; Page then shows that frame.
func (p *penned) Boxes() (out []writing.Box) {
	d := p.draw()
	p.ready, p.pens = &d, d.Pens
	for _, of := range p.pens {
		out = append(out, of.Box)
	}
	return out
}

func (p *penned) Words(i int) ink.Words { return p.pens[i].Words }

func (p *penned) Put(i int, w ink.Words) {
	p.pens[i].Words = w
	p.desk.Writes(p.pens[i].Slot, w)
}

func (p *penned) Jot(i int) *notebook.Notebook { return p.desk.Kit().Jot(p.pens[i].Words.Strokes) }

func (p *penned) Draw(frame *image.RGBA, i int, w ink.Words, part image.Rectangle) {
	p.pens[i].Fill(frame, p.painters.Landscape.fonts, w, part)
}

func (p *penned) Keep() (says bool) { return p.desk.KeepWords() }
