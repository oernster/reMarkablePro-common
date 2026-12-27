package atlas

import (
	"image"
	"image/color"
	"strconv"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// Times is where a page of what happened sits: a line of time in each of Rows, their names in
// Names, then the Cells of the list. First is how wide the date of a cell is, Down how many cells
// are in a column of the list.
type Times struct {
	Names       Column
	Line        Dated
	Rows, Cells []image.Rectangle
	First, Down int
}

// afterLine is left free at the end of a line of time, so that its last mark is whole.
const afterLine = 8

// Times are the places of a page with so many lines of time, each so high, with a list of so
// many cells down a column whose dates are so wide.
func (g Geometry) Times(lines, high, down, first int) Times {
	const stepY, top, wideNames, tallNames, toList, apart = 180, 236, 430, 372, 10, 40
	x, w := g.Across()
	names, across := wideNames, 2
	if !g.Wide() {
		names, across = tallNames, 1
	}
	foot := top + high*lines
	t := Times{
		Names: Column{X: x, Room: names, TitleY: stepY}, Line: Dated{StepY: stepY, Box: image.Rect(x+names, top, x+w-afterLine, foot)},
		Rows: Grid(image.Rect(x, top, x+w, foot), 1, lines, 0), First: first, Down: down,
	}
	for _, column := range Grid(image.Rect(x, foot+toList, x+w, g.End()), across, 1, apart) {
		t.Cells = append(t.Cells, Grid(column, 1, down, 0)...)
	}
	return t
}

// Times draws a page of what happened under the lines of time: a tap on a line asks for choose
// with its place, one on a cell for see with the place of what happened among all. It answers
// which page of the list it is.
func (s *Sheet) Times(at Times, of atlas.Times, page int, choose, see Act) Place {
	const (
		discX, discUp, round = 14, 10, 12
		toWords, down, toEnd = 36, 42, 22
	)
	n := at.Names
	y := n.TitleY + down
	s.Label("One step is", image.Pt(n.X, n.TitleY), n.Room, LeastPx, canvas.Sans, canvas.Start)
	s.disced(float64(n.X+discX), float64(y-discUp), round)
	s.Label("listed", image.Pt(n.X+toWords, y), n.Room/2, LeastPx, canvas.Sans, canvas.Start)
	s.Label("moments", image.Pt(n.X+n.Room-toEnd, y), n.Room/2, LeastPx, canvas.Sans, canvas.End)
	place := PlaceIn(len(of.Rows), len(at.Cells), page, of.Chosen)
	place.Onward = "Later"
	s.lines(at, of, of.Rows[place.From:place.To], choose)
	for i, row := range of.Rows[place.From:place.To] {
		c := at.Cells[i]
		s.Happened(c, row, at.First, see)
		if i%at.Down < at.Down-1 {
			s.Ruled(c.Min.X, c.Max.X, c.Max.Y)
		}
	}
	return place
}

// lines draws the lines of time, each with its name and how many it has; a disc marks those
// listed on the page.
func (s *Sheet) lines(at Times, of atlas.Times, listed []atlas.Happened, choose Act) {
	const (
		rule, over, wide, round = 2, 17, 7, 13 // over is from the edge of a row to its marks
		toEnd, countRoom        = 22, 76
	)
	s.Paced(at.Line, of.Pace)
	for i, l := range of.Lines {
		r := at.Rows[i]
		mid := r.Min.Y + r.Dy()/2
		ink := theme.Black
		s.Fill(image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+rule), theme.Black)
		if l.On { // white on black, as every choice that is on
			s.Fill(image.Rect(r.Min.X, r.Min.Y, r.Min.X+at.Names.Room-toEnd/2, r.Max.Y), theme.Black)
			ink = theme.White
		}
		s.lineName(l.Name, r, at.Names.Room-countRoom, ink)
		s.Say(strconv.Itoa(len(l.Years)), image.Pt(r.Min.X+at.Names.Room-toEnd, mid+screens.LabelDrop(AxisPx)), AxisPx, canvas.Sans, ink, canvas.End)
		s.Marked(at.Line, of.Pace, l.Years, mid, r.Dy()/2-over, wide)
		s.Spot(r, choose, i)
	}
	last := at.Rows[len(at.Rows)-1]
	s.Fill(image.Rect(last.Min.X, last.Max.Y, last.Max.X, last.Max.Y+rule), theme.Black)
	for _, row := range listed {
		r := at.Rows[row.Line]
		s.Disced(at.Line, of.Pace, row.Year, r.Min.Y+r.Dy()/2, round)
	}
}

// lineName is the name of a line of time in the middle of its row, on two lines where one has no
// room.
func (s *Sheet) lineName(name string, r image.Rectangle, room int, ink color.Color) {
	const most, wider = 2, 16
	x, mid, two, step := r.Min.X, r.Min.Y+r.Dy()/2, AppNamePx, 34
	if r.Dy() < step*most {
		two, step = LeastPx, LeastPx-1
	}
	if px := s.Fitting(name, room, canvas.SansBold, AxisPx, LeastPx); s.WidthOf(name, px, canvas.SansBold) <= room {
		s.Say(name, image.Pt(x, mid+screens.LabelDrop(px)), px, canvas.SansBold, ink, canvas.Start)
		return
	}
	rows := s.Broken(name, room+wider, two, canvas.SansBold)
	if len(rows) > most {
		s.Cut = append(s.Cut, name)
	}
	for i, row := range rows {
		s.Say(row, image.Pt(x, mid+screens.LabelDrop(two)+(i+i+1-len(rows))*step/2), two, canvas.SansBold, ink, canvas.Start)
	}
}

// Happened draws something that happened in its cell of a list: its date over the sort of event,
// what it was over where. first is how wide its date is; a longer one moves what is beside it
// along. A name with no room in bold is in plain letters and may start nearer to its date.
func (s *Sheet) Happened(r image.Rectangle, of atlas.Happened, first int, see Act) {
	const (
		upper, lower, all = 43, 82, 100 // how far down each baseline is, in hundredths
		low, over, under  = 90, 45, 87  // in a cell no higher than low, whose words are smaller
		air               = 16
	)
	top, foot := r.Min.Y+r.Dy()*upper/all, r.Min.Y+r.Dy()*lower/all
	labelPx, sortPx := LabelPx, AxisPx
	if r.Dy() <= low {
		labelPx, sortPx = AsidePx, LeastPx
		top, foot = r.Min.Y+r.Dy()*over/all, r.Min.Y+r.Dy()*under/all
	}
	hand, date := canvas.SansBold, s.WidthOf(of.Date, LeastPx, canvas.Sans)+air
	first = max(first, date)
	if s.WidthOf(of.Label, LeastPx, hand) > r.Dx()-first {
		hand = canvas.Sans
		first = max(date, min(first, r.Dx()-s.WidthOf(of.Label, LeastPx, hand)))
	}
	s.Shrunk(of.Date, image.Pt(r.Min.X, top), first-air, canvas.Sans, canvas.Start, KeyPx, LeastPx)
	s.Shrunk(of.Label, image.Pt(r.Min.X+first, top), r.Dx()-first, hand, canvas.Start, labelPx, LeastPx)
	sort := s.Fitting(of.Sort, first-air, canvas.SerifItalic, sortPx, LeastPx)
	end := s.Label(of.Sort, image.Pt(r.Min.X, foot), r.Dx(), sort, canvas.SerifItalic, canvas.Start)
	x := max(r.Min.X+first, end+air)
	s.Shrunk(of.Place, image.Pt(x, foot), r.Max.X-x, canvas.Sans, canvas.Start, sortPx, LeastPx)
	s.Spot(r, see, of.At)
}
