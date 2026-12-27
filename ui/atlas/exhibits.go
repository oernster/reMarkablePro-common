package atlas

import (
	"image"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// InLines is a bold name in no more lines than most, at the largest size from one to another that
// does so; at the last in as many as it takes.
func (s *Sheet) InLines(name string, room, from, to, most int) (lines []string, px int) {
	for px = from; ; px-- {
		lines = s.Broken(name, room, px, canvas.SansBold)
		wide := slices.ContainsFunc(lines, func(l string) bool { return s.WidthOf(l, px, canvas.SansBold) > room })
		if px <= to || len(lines) <= most && !wide {
			return lines, px
		}
	}
}

// The word for what is no original stands white on black.
const (
	noticePx, noticeTall, noticeUp = LeastPx, 38, 30
	noticeInside                   = 24
)

// NoticeWide is how wide the box of such a word is; nothing for none.
func (s *Sheet) NoticeWide(notice string) int {
	if notice == "" {
		return 0
	}
	return s.WidthOf(notice, noticePx, canvas.SansBold) + noticeInside
}

// Notice draws that box from at, which is on the baseline of its word.
func (s *Sheet) Notice(notice string, at image.Point) {
	wide := s.NoticeWide(notice)
	s.Fill(rect(at.X, at.Y-noticeUp, wide, noticeTall), theme.Black)
	s.Say(notice, image.Pt(at.X+wide/2, at.Y), noticePx, canvas.SansBold, theme.White, canvas.Middle)
}

// Exhibit draws the card of a museum's object: its name, its date and its museum along the foot,
// each on as many lines as it takes. It answers with the room they leave for its photograph.
func (s *Sheet) Exhibit(r image.Rectangle, of atlas.Exhibit) image.Rectangle {
	const (
		aside, inside            = 9, 10 // from the edge to the words; to the photograph
		nameAside                = 14    // from the edge to the bold name
		nameStep, step, wallStep = 38, 36, 34
		noticeStep, apart        = 40, 12
		lastUp, over             = 26, 34 // under the last line; from the photograph to the first
		largest, least, most     = 36, 32, 2
		datePx, besidePx         = AxisPx, AppNamePx // of a date alone and beside a notice
	)
	s.Card(r)
	mid, room := r.Min.X+r.Dx()/2, r.Dx()-aside-aside
	named := r.Dx() - nameAside - nameAside
	name, namePx := s.InLines(of.Name, named, largest, least, 1)
	for _, words := range []string{of.Name, of.Short} {
		if len(name) > 1 {
			name, namePx = s.InLines(words, named, largest, least, most)
		}
		if len(name) <= most {
			break
		}
	}
	if len(name) > most {
		name, namePx = s.InLines(of.Short, named, LeastPx, LeastPx, most)
	}
	wallPx := s.Fitting(of.Museum, room, canvas.Sans, AppNamePx, LeastPx)
	walls := s.Broken(of.Museum, room, wallPx, canvas.Sans)
	wide := s.NoticeWide(of.Notice)
	both := wide + apart + s.WidthOf(of.Date, besidePx, canvas.Sans)
	beside := wide > 0 && both <= room
	sized := s.Fitting(of.Date, room, canvas.Sans, datePx, LeastPx)
	dates := s.Broken(of.Date, room, sized, canvas.Sans)

	tall := len(name)*nameStep + len(dates)*step + (len(walls)-1)*wallStep
	if wide > 0 && !beside {
		tall += noticeStep
	}
	y := r.Max.Y - lastUp - tall
	photo := image.Rect(r.Min.X+inside, r.Min.Y+inside, r.Max.X-inside, y-over)
	each := func(lines []string, px, step int, st canvas.Style) {
		for _, l := range lines {
			s.Label(l, image.Pt(mid, y), room, px, st, canvas.Middle)
			y += step
		}
	}
	each(name, namePx, nameStep, canvas.SansBold)
	switch {
	case beside:
		at := image.Pt(mid-both/2, y)
		s.Notice(of.Notice, at)
		s.Label(of.Date, at.Add(image.Pt(wide+apart, 0)), room, besidePx, canvas.Sans, canvas.Start)
		y += step
	case wide > 0:
		s.Notice(of.Notice, image.Pt(mid-wide/2, y))
		y += noticeStep
		fallthrough
	default:
		each(dates, sized, step, canvas.Sans)
	}
	each(walls, wallPx, wallStep, canvas.Sans)
	return photo
}

const factPx, factStep = SmallPx, 48

// FactsTall is how much height Facts takes.
func (s *Sheet) FactsTall(of []atlas.Row, c Column, label, gap int) (tall int) {
	for _, f := range of {
		tall += len(s.Broken(f.Value, c.Room-label, factPx, canvas.Sans))*factStep + gap
	}
	return tall
}

// Facts draws what is told of a thing in a few words: each row's name in the first label of c,
// its value beside that on as many lines as it takes and a thin line under both, then gap to the
// next. It answers the line where the next would stand.
func (s *Sheet) Facts(of []atlas.Row, c Column, label, gap int) int {
	const rule = 18
	y := c.TitleY
	for _, f := range of {
		s.Label(f.Label, image.Pt(c.X, y), label, factPx, canvas.SansBold, canvas.Start)
		for i, l := range s.Broken(f.Value, c.Room-label, factPx, canvas.Sans) {
			if i > 0 {
				y += factStep
			}
			s.Label(l, image.Pt(c.X+label, y), c.Room-label, factPx, canvas.Sans, canvas.Start)
		}
		s.Ruled(c.X, c.X+c.Room, y+rule)
		y += factStep + gap
	}
	return y
}
