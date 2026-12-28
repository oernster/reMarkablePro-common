package leaf

import (
	"image"
	"math"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// SmallSide is the longest side of the small copy of a photograph: one drawn no larger is drawn from that.
const SmallSide = 480

// inBox is where a photograph stands, whole, in the middle of a box.
func inBox(p leaves.Picture, box image.Rectangle) image.Rectangle {
	size := canvas.Inside(image.Pt(p.W, p.H), box.Size())
	return screens.Rect(box.Min.X+(box.Dx()-size.X)/2, box.Min.Y+(box.Dy()-size.Y)/2, size.X, size.Y)
}

// photo has a photograph drawn where it stands once the page is laid out.
func (s *setter) photo(p leaves.Picture, at image.Rectangle) {
	of := atlas.Shown{Key: p.Key, Held: true, Box: at}
	if max(at.Dx(), at.Dy()) <= SmallSide {
		s.small = append(s.small, of)
	} else {
		s.later = append(s.later, of)
	}
}

// shot is a photograph with what it shows under it.
type shot struct {
	s *setter
	leaves.Shot
}

const (
	shotLow          = 300
	shotPx, shotBy   = 32, 40
	shotAir, shotTop = 8, 38
	shotEdge         = 3
)

func (b shot) weight() float64 { return b.Weight }

func (b shot) under(w float64) (rows []string, tall float64) {
	if b.Says == "" {
		return nil, 0
	}
	rows = b.s.broken(b.Says, shotPx, w, leaves.Plain)
	return rows, float64(shotBy*len(rows) + shotAir)
}

func (b shot) most(w float64, _ int) float64 {
	_, under := b.under(w)
	tall := w * float64(b.Picture.H) / float64(b.Picture.W)
	if b.Tall > 0 {
		tall = math.Min(tall, float64(b.Tall))
	}
	return tall + under
}

func (b shot) high(w float64, z int) float64 {
	low := shotLow
	if b.Low > 0 {
		low = b.Low
	}
	return math.Min(float64(low), b.most(w, z))
}

func (b shot) draw(x, y, w, h float64, _ int) {
	rows, under := b.under(w)
	at := inBox(b.Picture, rectOf(x, y, w, h-under))
	b.s.photo(b.Picture, at)
	if !b.Bare {
		b.s.edges = append(b.s.edges, at)
	}
	b.s.lines(rows, x+w/2, float64(at.Max.Y+shotTop), w, shotPx, shotBy, leaves.Plain, leaves.Middle)
}

// drawn is a drawing that takes what room there is.
type drawn struct {
	s *setter
	leaves.Draw
}

func (b drawn) weight() float64 { return b.Weight }
func (b drawn) high(float64, int) float64 {
	if b.Low > 0 {
		return float64(b.Low)
	}
	return shotLow
}
func (b drawn) most(w float64, z int) float64 {
	if b.Most > 0 {
		return math.Max(b.high(w, z), float64(b.Most))
	}
	return math.MaxInt32
}
func (b drawn) draw(x, y, w, h float64, _ int) { b.s.marks(b.What, x, y, w, h) }

// grid is cards of one size.
type grid struct {
	s *setter
	leaves.Grid
}

const (
	gridApart, gridLow   = 16, 230
	cardPx, cardUnder    = 40, 34
	cardLeast, cardLines = 30, 3
	cardBy, cardIn       = 42, 12
)

func (b grid) weight() float64 { return 1 }
func (b grid) down() int       { return (len(b.Cards) + b.Across - 1) / b.Across }
func (b grid) apart() float64 {
	if b.Gap > 0 {
		return float64(b.Gap)
	}
	return gridApart
}

func (b grid) high(float64, int) float64 {
	low := gridLow
	if b.Low > 0 {
		low = b.Low
	}
	return float64(low*b.down()) + b.apart()*float64(b.down()-1)
}

func (b grid) most(w float64, z int) float64 {
	if b.Most > 0 {
		return math.Max(b.high(w, z), float64(b.Most*b.down()))
	}
	return math.MaxInt32
}

func (b grid) draw(x, y, w, h float64, _ int) {
	apart := b.apart()
	each, deep := (w-apart*float64(b.Across-1))/float64(b.Across), (h-apart*float64(b.down()-1))/float64(b.down())
	for i, c := range b.Cards {
		b.card(c, x+(each+apart)*float64(i%b.Across), y+(deep+apart)*float64(i/b.Across), each, deep)
	}
}

// cardLine is a line of the words of a card.
type cardLine struct {
	words string
	px    int
	looks leaves.Looks
}

func (b grid) words(c leaves.Card, w float64) (out []cardLine) {
	px := b.Px
	if px == 0 {
		px = cardPx
	}
	z, rows := b.s.fitted(c.Name, px, w-cardIn-cardIn, cardLeast, cardLines, leaves.Bold)
	for _, r := range rows {
		out = append(out, cardLine{r, z, leaves.Bold})
	}
	for _, t := range c.Under {
		if t == "" {
			continue
		}
		for _, r := range b.s.broken(t, cardUnder, w-cardIn-cardIn, leaves.Plain) {
			out = append(out, cardLine{r, cardUnder, leaves.Plain})
		}
	}
	return out
}

func (b grid) card(c leaves.Card, x, y, w, h float64) {
	const air, first, over, edge = 18, 32, 16, 14 // under and over the words; round a drawing
	box := rectOf(x, y, w, h)
	b.s.Outline(box, screens.ButtonEdge, theme.Black)
	b.s.does(box, c.Act)
	words := b.words(c, w)
	low := float64(cardBy*len(words) + air)
	put := func(at, x float64, a leaves.Anchor) float64 {
		for _, l := range words {
			b.s.fit(l.words, x, at, w-over, l.px, atlas.LeastPx, l.looks, a, theme.Black)
			at += cardBy
		}
		return at
	}
	switch {
	case c.Picture.Has():
		b.s.photo(c.Picture, inBox(c.Picture, rectOf(x+10, y+10, w-20, h-low-over)))
		put(y+h-low+first, x+w/2, leaves.Middle)
	case c.Draw != nil:
		b.s.marks(c.Draw, x+edge, y+edge, w-edge-edge, h-low-24)
		put(y+h-low+first, x+w/2, leaves.Middle)
	case len(c.Says) == 0:
		put(y+h/2-cardBy/2*float64(len(words))+first, x+w/2, leaves.Middle)
	default:
		b.sentence(c.Says, x+air, put(y+48, x+air, leaves.Start)+8, y+h-air, w-air-air)
	}
}

// sentence draws the first of some sentences that the rest of a card holds.
func (b grid) sentence(of []string, x, y, foot, room float64) {
	const by = 1.25
	for _, t := range of {
		for _, px := range []int{36, 34, 32} {
			rows := b.s.broken(t, px, room, leaves.Plain)
			if y+float64((len(rows)-1)*step(px, by)) <= foot {
				b.s.lines(rows, x, y, room, px, step(px, by), leaves.Plain, leaves.Start)
				return
			}
		}
	}
	b.s.Cut = append(b.s.Cut, of...)
}
