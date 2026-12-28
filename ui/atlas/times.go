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
// are in a column of the list. Where Two is set a name with no room on one line in bold stands on
// two in a cell with height for them. Where Plain is set a dot of several has no number, for a page
// whose numbers stand for something else.
type Times struct {
	Names       Column
	Line        Dated
	Rows, Cells []image.Rectangle
	First, Down int
	Two, Plain  bool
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

// place is the part of the list on a page.
func (at Times) place(of atlas.Times, page int) Place {
	return PlaceIn(len(of.Rows), len(at.Cells), page, of.Chosen)
}

// FirstOn is the place among all that happened of the first on a page of the list. The list stays there
// when its lines change.
func (at Times) FirstOn(of atlas.Times, page int) int { return of.Rows[at.place(of, page).From].At }

// Times draws a page of what happened under the lines of time: a tap on a line asks for choose
// with its place, one on a cell for see with the place of what happened among all. It answers
// which page of the list it is.
func (s *Sheet) Times(at Times, of atlas.Times, page int, choose, see Act) Place {
	const (
		oneX, someX, dotUp   = 17, 59, 10 // the dot of one, that of several and how far over the words
		toWords, down, toEnd = 38, 42, 22
		counted, several     = 50, 2
	)
	n := at.Names
	y := n.TitleY + down
	s.Label("One step is", image.Pt(n.X, n.TitleY), n.Room, LeastPx, canvas.Sans, canvas.Start)
	words := n.X + toWords
	s.disced(float64(n.X+oneX), float64(y-dotUp), dotRound)
	if !at.Plain {
		s.counted(float64(n.X+someX), float64(n.X+someX), y-dotUp, strconv.Itoa(several))
		words += counted
	}
	s.Label("listed", image.Pt(words, y), n.Room/2, LeastPx, canvas.Sans, canvas.Start)
	s.Label("moments", image.Pt(n.X+n.Room-toEnd, y), n.Room/2, LeastPx, canvas.Sans, canvas.End)
	place := at.place(of, page)
	place.Onward = "Later"
	s.lines(at, of, of.Rows[place.From:place.To], choose)
	for i, row := range of.Rows[place.From:place.To] {
		c := at.Cells[i]
		s.happened(c, row, at.First, see, at.Two)
		if i%at.Down < at.Down-1 {
			s.Ruled(c.Min.X, c.Max.X, c.Max.Y)
		}
	}
	return place
}

// lines draws the lines of time, each with its name and how many it has; a dot marks those
// listed on the page.
func (s *Sheet) lines(at Times, of atlas.Times, listed []atlas.Happened, choose Act) {
	const (
		rule, over, wide = 2, 17, 7 // over is from the edge of a row to its marks
		toEnd, countRoom = 22, 76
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
	where := make([][]float64, len(at.Rows))
	for _, row := range listed {
		for _, line := range append([]int{row.Line}, row.Others...) {
			where[line] = append(where[line], at.Line.at(of.Pace, row.Year))
		}
	}
	for i, r := range at.Rows {
		s.dotted(where[i], r.Min.Y+r.Dy()/2, at.Plain)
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

// Between a date and what is beside it; the lines of a name on two of them: how far apart, how many,
// how many with its place.
const dateAir, nameStep, namePair, nameLines = 16, 34, 2, 3

// Happened draws something that happened in its cell of a list: its date over the sort of event,
// what it was over where. first is how wide its date is; a longer one moves what is beside it
// along. A name with no room in bold is in plain letters and may start nearer to its date; one with no
// room in those stands on two lines in a cell with height for them. Where a date is so long that
// neither does, it stands under the name before the sort of event and the place.
func (s *Sheet) Happened(r image.Rectangle, of atlas.Happened, first int, see Act) {
	s.happened(r, of, first, see, false)
}

// happened is Happened; two says that a name with no room in bold goes on two bold lines first.
func (s *Sheet) happened(r image.Rectangle, of atlas.Happened, first int, see Act, two bool) {
	const (
		upper, lower, all = 43, 82, 100 // how far down each baseline is, in hundredths
		low, over, under  = 90, 45, 87  // in a cell no higher than low, whose words are smaller
	)
	top, foot := r.Min.Y+r.Dy()*upper/all, r.Min.Y+r.Dy()*lower/all
	labelPx, sortPx := LabelPx, AxisPx
	if r.Dy() <= low {
		labelPx, sortPx = AsidePx, LeastPx
		top, foot = r.Min.Y+r.Dy()*over/all, r.Min.Y+r.Dy()*under/all
	}
	hand, date, high := canvas.SansBold, s.WidthOf(of.Date, LeastPx, canvas.Sans)+dateAir, r.Dy() >= nameLines*nameStep
	if !s.fitsBeside(of, date, r.Dx(), high) {
		s.longDated(r, of, top, foot)
		s.Spot(r, see, of.At)
		return
	}
	first = max(first, date)
	if two = two && high && len(s.Broken(of.Label, r.Dx()-first, LeastPx, hand)) == namePair; !two && s.WidthOf(of.Label, LeastPx, hand) > r.Dx()-first {
		hand = canvas.Sans
		first = max(date, min(first, r.Dx()-s.WidthOf(of.Label, LeastPx, hand)))
	}
	s.Shrunk(of.Date, image.Pt(r.Min.X, top), first-dateAir, canvas.Sans, canvas.Start, KeyPx, LeastPx)
	if lines := s.Broken(of.Label, r.Dx()-first, LeastPx, hand); high && len(lines) == namePair {
		foot = r.Min.Y + r.Dy()/2 + nameStep + nameStep/nameLines
		for i, l := range lines {
			s.Label(l, image.Pt(r.Min.X+first, foot-(namePair-i)*nameStep), r.Dx()-first, LeastPx, hand, canvas.Start)
		}
	} else {
		s.Shrunk(of.Label, image.Pt(r.Min.X+first, top), r.Dx()-first, hand, canvas.Start, labelPx, LeastPx)
	}
	sort := s.Fitting(of.Sort, first-dateAir, canvas.SerifItalic, sortPx, LeastPx)
	end := s.Label(of.Sort, image.Pt(r.Min.X, foot), r.Dx(), sort, canvas.SerifItalic, canvas.Start)
	x := max(r.Min.X+first, end+dateAir)
	s.Shrunk(of.Place, image.Pt(x, foot), r.Max.X-x, canvas.Sans, canvas.Start, sortPx, LeastPx)
	s.Spot(r, see, of.At)
}

// fitsBeside tells whether what happened has room beside a date so wide: on one line; in a high cell
// on two, its place under them.
func (s *Sheet) fitsBeside(of atlas.Happened, date, room int, high bool) bool {
	if date+s.WidthOf(of.Label, LeastPx, canvas.Sans) <= room {
		return true
	}
	place := max(date, s.WidthOf(of.Sort, LeastPx, canvas.SerifItalic)+dateAir) + s.WidthOf(of.Place, LeastPx, canvas.Sans)
	return high && place <= room && len(s.Broken(of.Label, room-date, LeastPx, canvas.Sans)) <= namePair
}

// longDated draws a cell whose date has no room beside what happened. A place with none after the sort
// of event stands at the end of the line over it.
func (s *Sheet) longDated(r image.Rectangle, of atlas.Happened, top, foot int) {
	named := s.Shrunk(of.Label, image.Pt(r.Min.X, top), r.Dx(), canvas.SansBold, canvas.Start, LabelPx, LeastPx) + dateAir
	x := s.Label(of.Date, image.Pt(r.Min.X, foot), r.Dx(), LeastPx, canvas.Sans, canvas.Start) + dateAir
	x = s.Label(of.Sort, image.Pt(x, foot), r.Max.X-x, LeastPx, canvas.SerifItalic, canvas.Start) + dateAir
	if s.WidthOf(of.Place, LeastPx, canvas.Sans) > r.Max.X-x {
		s.Label(of.Place, image.Pt(r.Max.X, top), r.Max.X-named, LeastPx, canvas.Sans, canvas.End)
		return
	}
	s.Shrunk(of.Place, image.Pt(x, foot), r.Max.X-x, canvas.Sans, canvas.Start, AxisPx, LeastPx)
}
