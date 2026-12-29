package gamepage

import (
	"image"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Plate is a player beside a board: who it is with a line under it, the clock where there is one and a tag such
// as "to move". Strong is the one that stands out.
type Plate struct {
	Name              ink.Words
	Under, Clock, Tag string
	Strong            bool
	// More is a second line under the name; the three then stand closer.
	More string
}

// Seat draws a plate in r; piece draws what the player plays with in a square of it. The name has the room its clock
// leaves. Where that is too little the piece is drawn smaller, then the clock; what is still too long for it ends in
// an ellipsis.
func (p *Page[A]) Seat(r image.Rectangle, s Plate, piece func(image.Rectangle)) {
	const (
		wide                = 600        // over so wide a plate the piece may be larger
		slim, broad, least  = 34, 62, 96 // how much lower than the plate the piece is
		gapLeft, gapWords   = 14, 28
		strong, plain       = 9, 3
		namePx              = 46
		clockPx, clockLeast = 50, 42
		tagW, tagH, tagPx   = 146, 46, 30
		tagBeside           = 18 // so that the words beside it stand clear
		tagAround           = 24
		tagRight, tagBottom = 16, 16
		clockRight, apart   = 22, 12 // of the clock from the edge and the name
	)
	width, less := float64(plain), broad
	if s.Strong {
		width = strong
	}
	if r.Dx() > wide {
		less = slim
	}
	p.Box(r, width)
	px := clockPx
	left := func() int { return r.Min.X + 2*gapLeft + r.Dy() - less }
	room := func() int { return r.Max.X - left() - corner - corner/2 }
	nameRoom := room
	if s.Clock != "" {
		nameRoom = func() int { return r.Max.X - clockRight - p.StyledWidth(s.Clock, px, canvas.SansBold) - apart - left() }
	}
	fits := func() bool { return p.StyledWidth(s.Name.Typed, Said, canvas.SansBold) <= nameRoom() }
	if !fits() {
		less = max(less, least)
	}
	for ; s.Clock != "" && px > clockLeast && !fits(); px-- {
	}
	for of := []rune(s.Name.Typed); !fits() && len(of) > 1; {
		of = of[:len(of)-1]
		s.Name.Typed = string(of) + "…"
	}
	k := r.Dy() - less
	piece(screens.Rect(r.Min.X+gapLeft, r.Min.Y+(r.Dy()-k)/2, k, k))
	p.Say(s.Clock, r.Max.X-clockRight, r.Min.Y+r.Dy()*46/100, r.Dx(), px, canvas.SansBold, canvas.End)
	underRoom := room()
	if s.Tag != "" {
		w := tagW
		if says := p.StyledWidth(s.Tag, tagPx, canvas.SansBold); says > tagW-corner/2 {
			w = says + tagAround
		}
		underRoom -= w + tagBeside
		tag := screens.Rect(r.Max.X-tagRight-w, r.Max.Y-tagBottom-tagH, w, tagH)
		p.Panel(tag, corner, 1, theme.Black, theme.Black)
		p.Fit(s.Tag, tag.Min.X+w/2, tag.Max.Y-18, w-corner/2, tagPx, Label, canvas.SansBold, theme.White, canvas.Middle)
	}
	line := func(hundredths int) int { return r.Min.Y + r.Dy()*hundredths/100 }
	if s.More == "" {
		p.Names([]ink.Words{s.Name}, left(), line(43), nameRoom(), namePx, Said, canvas.SansBold, theme.Black, canvas.Start)
		p.Fit(s.Under, left(), line(78), underRoom, Said, Label, canvas.Sans, theme.Black, canvas.Start)
		return
	}
	p.Names([]ink.Words{s.Name}, left(), line(33), nameRoom(), namePx, Said, canvas.SansBold, theme.Black, canvas.Start)
	p.Fit(s.Under, left(), line(60), nameRoom(), Said, Label, canvas.Sans, theme.Black, canvas.Start)
	p.Fit(s.More, left(), line(86), underRoom, Said, Label, canvas.Sans, theme.Black, canvas.Start)
}
