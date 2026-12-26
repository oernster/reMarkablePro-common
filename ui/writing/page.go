package writing

import (
	"image"
	"image/color"
	"math"

	"remarkablepro-common/application/notebook"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Look is how a notebook is being looked at: the half of the page shown on its
// side and the tool whose choices are open.
type Look struct {
	Lower bool
	Open  Panel
}

// Panel is the choices of a tool.
type Panel int

const (
	Shut Panel = iota
	Pens
	Highlighters
	Erasers
	Selecting
	Layers
	Papers
)

// toolNames are the words beneath the tools.
var toolNames = [BarTools]string{
	BarDone: "Done", BarPen: "Pen", BarHighlighter: "Highlighter", BarEraser: "Eraser",
	BarSelect: "Select", BarUndo: "Undo", BarRedo: "Redo", BarLayers: "Layers", BarPaper: "Paper",
}

// The lines of the tools' signs.
var (
	loopSign = screens.Curve([2]float64{0, -26}, [6]float64{34, -26, 38, 20, 2, 22}, [6]float64{-36, 24, -36, -26, 0, -26})
	undoSign = append(append(line{{-26, -8}}, screens.Curve([2]float64{8, -8}, [6]float64{32, -8, 32, 24, 8, 24})...), [2]float64{-10, 24})
	undoHead = line{{-10, -24}, {-26, -8}, {-10, 8}}

	toolSigns = [BarTools][]line{
		BarDone:        {{{-26, 2}, {-8, 20}, {28, -20}}},
		BarPen:         {{{-26, 26}, {-20, 6}, {14, -28}, {28, -14}, {-6, 20}, {-26, 26}}},
		BarHighlighter: {{{-20, 26}, {20, 26}}, {{-12, 14}, {-12, -4}, {-6, -26}, {6, -26}, {12, -4}, {12, 14}, {-12, 14}}},
		BarEraser:      {{{-28, 8}, {2, -22}, {26, 2}, {4, 24}, {-12, 24}, {-28, 8}}, {{-14, -6}, {10, 18}}},
		BarUndo:        {undoSign, undoHead},
		BarRedo:        {screens.Mirrored(undoSign), screens.Mirrored(undoHead)},
		BarLayers:      {{{0, -26}, {30, -10}, {0, 6}, {-30, -10}, {0, -26}}, {{-30, 4}, {0, 20}, {30, 4}}, {{-30, 16}, {0, 32}, {30, 16}}},
		BarPaper:       {{{-22, -28}, {22, -28}, {22, 28}, {-22, 28}, {-22, -28}}, {{-12, -12}, {12, -12}}, {{-12, 2}, {12, 2}}, {{-12, 16}, {12, 16}}},
	}
)

// Page draws a page of a notebook.
func (p *Painter) Page(n *notebook.Notebook, l Look) Drawn {
	return p.Part(image.NewRGBA(image.Rect(0, 0, p.g.Width, p.g.Height)), n, l, image.Rect(0, 0, p.g.Width, p.g.Height))
}

// Part draws part of it again on a frame drawn before.
func (p *Painter) Part(frame *image.RGBA, n *notebook.Notebook, l Look, part image.Rectangle) Drawn {
	s := p.on(canvas.Over(p.fonts, frame.SubImage(part).(*image.RGBA)))
	s.Fill(part, theme.White)
	s.page(n, l)
	s.bar(n, l)
	s.bookFoot(n, l)
	if note := n.Note(); note != "" && s.shows(p.g.Note) {
		const inside, base = 24, 62
		r := p.g.Note
		screens.Boxed(s.Canvas, r, screens.ButtonEdge)
		room := r.Dx() - inside - inside
		s.Fit(note, room, 1, readPx, canvas.SansBold)
		screens.Note(s.Canvas, note, r.Min.X+inside, r.Min.Y+base, room, canvas.Start)
	}
	if Pastes(n, l) {
		s.Button(p.g.Paste, "Paste", false, PasteInk, 0)
	}
	d := Drawn{Frame: frame}
	d.Panel = s.panel(n, l)
	d.Spots, d.Cut = s.Spots, s.Cut
	return d
}

// shows reports whether any of r is on the part being drawn.
func (s *sheet) shows(r image.Rectangle) bool { return r.Overlaps(s.Img.Bounds()) }

// page draws the paper, the ink that shows and what is selected.
func (s *sheet) page(n *notebook.Notebook, l Look) {
	g := s.g
	area := s.Img.Bounds().Intersect(g.Area)
	if !area.Empty() {
		on := *s
		on.Canvas = canvas.Over(s.p.fonts, s.Img.SubImage(area).(*image.RGBA))
		on.paper(n.Page().Paper, n.Title, l)
		on.written(n, l)
		s.Cut = on.Cut
	}
	s.selected(n, l)
}

// written draws the ink over the paper; the stroke being drawn lies over the
// layer written on.
func (s *sheet) written(n *notebook.Notebook, l Look) {
	g := s.g
	to := func(p ink.Point) ink.Point { return g.OnScreen(p, l.Lower) }
	draw := func(st ink.Stroke) {
		if s.shows(g.Pixels(st.Box(), l.Lower)) {
			Ink(s.Img, st, to)
		}
	}
	if st, drawing := n.Drawing(); drawing {
		n.Page().Seen(draw, st)
	} else {
		n.Page().Seen(draw)
	}
	if loop := n.Loop(); loop != nil {
		const thin = 4
		pt := func(p ink.Point) ink.Point { p = to(p); p.W = thin; return p }
		trace(loop, pt, s.Img.Bounds(), func(y, x0, x1 int) { solid(s.Img, theme.Black, y, x0, x1) })
	}
}

// Of the paper, in the page's units.
const (
	titleY   = 84
	titlePx  = 56
	firstRow = 190
	rowStep  = 92
	square   = 46
	dotSide  = 4
)

// Lines are where a lined page's lines are from one height of it to another.
func Lines(from, to float64) []float64 { return rows(firstRow, rowStep, from, to) }

// rows are the heights a page is ruled at from its first line on, step apart.
func rows(first, step, from, to float64) (at []float64) {
	for y := first; y < to; y += step {
		if y >= from {
			at = append(at, y)
		}
	}
	return at
}

// paper rules the page and heads it.
func (s *sheet) paper(p ink.Paper, title string, l Look) {
	g, clip := s.g, s.Img.Bounds()
	at := func(x, y float64) (int, int) {
		q := g.OnScreen(ink.Point{X: x, Y: y}, l.Lower)
		return int(q.X), int(q.Y)
	}
	left, right := float64(margin), float64(ink.Width-margin)
	step := float64(rowStep)
	if p == ink.Squared || p == ink.Dotted {
		step = square
	}
	for _, y := range rows(g.First, step, 0, g.Tall) {
		if p == ink.Plain {
			break
		}
		x0, row := at(left, y)
		if x1, _ := at(right, y); p != ink.Dotted {
			s.Fill(image.Rect(x0, row, x1, row+1).Intersect(clip), theme.Black)
			continue
		}
		for x := left; x <= right; x += step {
			dot, _ := at(x, y)
			s.Fill(screens.Rect(dot, row, dotSide, dotSide).Intersect(clip), theme.Black)
		}
	}
	for x := left; x <= right && p == ink.Squared; x += step {
		col, y0 := at(x, g.First)
		_, y1 := at(x, g.Tall)
		s.Fill(image.Rect(col, y0, col+1, y1).Intersect(clip), theme.Black)
	}
	if !g.Strip.Empty() {
		return
	}
	x, y := at(left, titleY)
	px := int(titlePx * g.Scale)
	if s.shows(image.Rect(x, y-px, s.g.right(), y+px/2)) {
		s.Words(title, image.Pt(x, y), s.g.room(), px, canvas.SerifBold)
	}
}

// barActs are what the tools ask for, in their places.
var barActs = [BarTools]Act{
	BarDone: Finish, BarPen: Tool, BarHighlighter: Tool, BarEraser: Tool, BarSelect: Tool,
	BarUndo: Undo, BarRedo: Redo, BarLayers: Tool, BarPaper: Tool,
}

// InHand is the tool that is black: the one whose choices are open, else the
// one the pen has.
func InHand(t notebook.Tools, l Look) int {
	switch l.Open {
	case Layers:
		return BarLayers
	case Papers:
		return BarPaper
	}
	switch t.Tool {
	case notebook.Highlights:
		return BarHighlighter
	case notebook.Rubs, notebook.RubsRound:
		return BarEraser
	case notebook.Selects:
		return BarSelect
	}
	return BarPen
}

// bar draws the tools.
func (s *sheet) bar(n *notebook.Notebook, l Look) {
	const side, edge, signY, wordY, span, ruleWidth = 2, 6, 56, 128, 100, 3
	cells := s.g.Bar
	on := InHand(n.Tools(), l)
	for i, r := range cells {
		leads := (i != BarUndo || n.CanUndo()) && (i != BarRedo || n.CanRedo())
		if leads {
			s.Spot(r, barActs[i], i)
		}
		if !s.shows(r) {
			continue
		}
		col, box := screens.InkOf(leads), image.Rect(r.Min.X+side, r.Min.Y+edge, r.Max.X-side, r.Max.Y-edge)
		if i == on {
			s.Fill(box, theme.Black)
			col = theme.White
		}
		middle := (r.Min.X + r.Max.X) / 2
		s.tool(i, screens.Rect(middle-span/2, r.Min.Y+signY-span/2, span, span), col)
		s.caption(toolNames[i], image.Pt(middle, r.Min.Y+wordY), box.Dx(), canvas.Sans, col)
	}
	s.Fill(screens.Rect(0, cells[0].Max.Y-ruleWidth, s.g.Width, ruleWidth), theme.Black)
}

// caption draws a word in the middle of room.
func (s *sheet) caption(word string, at image.Point, room int, st canvas.Style, col color.Color) {
	s.Fit(word, room, 1, captionPx, st)
	s.StyledText(word, at.X, at.Y, captionPx, st, col, canvas.Middle)
}

// tool draws the sign of a tool in r.
func (s *sheet) tool(i int, r image.Rectangle, col color.Color) {
	c := s.Centred(r, signSpan)
	if i != BarSelect {
		screens.Strokes(c, col, stroke, toolSigns[i]...)
		return
	}
	for n := 0; n+1 < len(loopSign); n += 3 { // dashes
		screens.Strokes(c, col, stroke, loopSign[n:n+2])
	}
}

// bookFoot draws what turns, adds and removes pages.
func (s *sheet) bookFoot(n *notebook.Notebook, l Look) {
	const ruleWidth, inside = 3, 20
	g := s.g
	r := g.Buttons
	x := r.Min.X
	at, pages := n.At(), n.Pages()
	s.Fill(screens.Rect(0, g.Foot.Min.Y, s.g.Width, ruleWidth), theme.Black)
	next := func(w int) image.Rectangle {
		b := screens.Rect(x, r.Min.Y, w, r.Dy())
		x += w + buttonApart
		return b
	}
	wide := func(words string) int { return s.StyledWidth(words, readPx, canvas.Sans) }
	s.Arrow(next(r.Dy()), -1, at > 0, Turn, at-1)
	label := next(wide(n.Where()))
	s.Words(n.Where(), image.Pt(label.Min.X, r.Min.Y+r.Dy()/2+screens.LabelDrop(readPx)), label.Dx()+1, readPx, canvas.Sans)
	s.Arrow(next(r.Dy()), 1, at < pages-1, Turn, at+1)
	offered := []choice{pick("Add page", false, AddPage, 0), pick("Remove page", false, RemovePage, 0)}
	if g.Lower > 0 {
		half := "Lower half"
		if l.Lower {
			half = "Upper half"
		}
		offered = append(offered, pick(half, false, Half, 0))
	}
	for _, c := range offered {
		s.Button(next(s.StyledWidth(c.Label, readPx, canvas.SansBold)+inside+inside), c.Label, c.On, c.Act, c.At)
	}
	if x-buttonApart > r.Max.X {
		s.Cut = append(s.Cut, n.Where())
	}
	screens.MenuControl(s.Canvas, s.g.Menu)
	s.Spot(s.g.Menu, Menu, 0)
}

// sampled is a wave of a pen through the middle of r, for its choice.
func (s *sheet) sampled(p ink.Pen, t ink.Thickness, h ink.Hue, r image.Rectangle) {
	const steps, swing = 40, 0.25
	var points []ink.Point
	last := ink.Point{X: float64(r.Min.X), Y: float64(r.Min.Y+r.Max.Y) / 2}
	for i := range steps + 1 {
		way := float64(i) / steps
		at := ink.Point{X: float64(r.Min.X) + way*float64(r.Dx()), Y: float64(r.Min.Y+r.Max.Y)/2 - swing*float64(r.Dy())*math.Sin(2*math.Pi*way)}
		at.W = p.Width(t, way, way/2, last, at)
		points, last = append(points, at), at
	}
	Ink(s.Img, ink.Drawn(p, h, points), func(p ink.Point) ink.Point { return p })
}
