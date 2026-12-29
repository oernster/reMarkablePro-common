package atlas

import (
	"fmt"
	"image"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/application/reading"
	"remarkablepro-common/application/story"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/reader"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/spots"
	"remarkablepro-common/ui/theme"
	"remarkablepro-common/ui/writing"
)

// menuButtons are the menu's buttons in their places, all but Close, which names
// the app.
var menuButtons = [MenuButtons]string{
	MenuFigures: atlas.FiguresName, MenuAbout: screens.AboutLabel,
	MenuLicence: screens.LicenceLabel, MenuBack: screens.BackLabel,
}

// Firsts are the ways back to the first pages, by a subject's number: Control is the
// one that goes from a page of it to the one it opens on, Act the one that
// goes back from every figure of a thing to its first page. Onward are the ways on
// from the page a subject opens on to another subject, for those that have one.
type Firsts struct {
	Control map[int]Control
	Act     map[int]Act
	Onward  map[int]Control
}

// Painter draws the frames every atlas has in one layout's geometry.
type Painter struct {
	g       Geometry
	fonts   *canvas.Fonts
	screens *screens.Painter
	reader  *screens.Painter
	pad     *writing.Painter
	about   screens.About
	firsts  Firsts
	icon    image.Image // nil for none
}

// New is a painter drawing in g with fonts for the app about describes.
func New(g Geometry, fonts *canvas.Fonts, about screens.About, firsts Firsts) *Painter {
	p := &Painter{
		g: g, fonts: fonts, about: about, firsts: firsts, screens: screens.NewPainter(g.Geometry, fonts), reader: screens.NewPainter(g.Reader, fonts),
		pad: writing.New(writing.For(g.Geometry, g.MenuControl), fonts),
	}
	p.icon = p.Mark(g.Icon)
	return p
}

// Mark is the app's icon as large as r holds; nil for an app without one.
func (p *Painter) Mark(r image.Rectangle) image.Image {
	m := p.about.Mark
	if m == nil {
		return nil
	}
	return canvas.Fit(m, canvas.Inside(m.Bounds().Size(), r.Size()))
}

// Name is what the app is called.
func (p *Painter) Name() string { return p.about.Title }

// Has reports whether every style an article is drawn in has a letter for r.
func Has(fonts *canvas.Fonts) func(rune) bool {
	return func(r rune) bool { return fonts.Has(r, canvas.Sans, canvas.SansBold, canvas.SerifItalic) }
}

// Shell is where the parts every atlas has sit; Shared where the shared screens'
// do.
func (p *Painter) Shell() Geometry          { return p.g }
func (p *Painter) Shared() screens.Geometry { return p.g.Geometry }

// Menu draws the corner menu.
func (p *Painter) Menu(under *image.RGBA) *image.RGBA {
	labels := menuButtons
	labels[MenuClose] = screens.CloseLabel(p.about.Title)
	return p.screens.Menu(under, labels[:])
}

// About draws the About screen.
func (p *Painter) About(a screens.About) *image.RGBA { return p.screens.About(a) }

// Choices draws a list of choices.
func (p *Painter) Choices(title string, labels []string, marked int) *image.RGBA {
	return p.screens.Choices(title, labels, marked)
}

// Story and Licence draw a page of the licence or of the figures' sources, whose
// Back goes back to the menu.
func (p *Painter) Story(v story.View, page int) *image.RGBA {
	return p.screens.Story(v, page, screens.BackLabel)
}

func (p *Painter) Licence(v story.View, page int) *image.RGBA { return p.Story(v, page) }

// StoryPages is how many pages they take.
func (p *Painter) StoryPages(v story.View) int { return p.screens.StoryPages(v) }

// Message draws a screen that says something in words, with the menu's button.
func (p *Painter) Message(title, detail string) Drawn {
	return Drawn{Frame: p.screens.Fault(title, detail, p.g.MenuControl), Spots: []Spot{{Box: p.g.MenuControl, Act: Menu}}}
}

// Lay splits an article into this layout's pages.
func (p *Painter) Lay(v story.View) screens.StoryLayout { return p.reader.LayStory(v) }

// Article draws a page of an article laid out by Lay.
func (p *Painter) Article(r reading.Reading, l screens.StoryLayout, page int) Drawn {
	s := p.on(reader.Page(p.reader, p.g.Reader, p.fonts, r, l, page, ""))
	s.Turns(s.g.Reader, page, l.Pages(), Back, Turn)
	return s.MenuAlone()
}

// Sheet is a frame being drawn. An app's own embeds it.
type Sheet struct {
	spots.Sheet[Act]
	p *Painter
	g Geometry
}

func (p *Painter) on(c canvas.Canvas) *Sheet {
	return &Sheet{Sheet: spots.Sheet[Act]{Canvas: c}, p: p, g: p.g}
}

// Blank is a frame with nothing on it.
func (p *Painter) Blank() *Sheet { return p.on(canvas.NewWhite(p.fonts, p.g.Width, p.g.Height)) }

// Over is a sheet drawing on a frame there is already or on a part of it.
func (p *Painter) Over(img *image.RGBA) *Sheet { return p.on(canvas.Over(p.fonts, img)) }

// MenuAlone draws the corner menu's button alone along the foot and answers the
// frame.
func (s *Sheet) MenuAlone() Drawn {
	screens.MenuControl(s.Canvas, s.g.MenuControl)
	s.Spot(s.g.MenuControl, Menu, 0)
	return Drawn{Frame: s.Img, Spots: s.Spots, Cut: s.Cut}
}

const ruleWidth = 3

// Headed is a page with its icon and its title over the app's name.
func (p *Painter) Headed(title string) *Sheet { return p.HeadedOver(title, p.about.Title) }

// HeadedOver is Headed with words of its own under the title.
func (p *Painter) HeadedOver(title, under string) *Sheet { return p.headed(title, under, "") }

// headed is HeadedOver with room left beside the title for the word for the page's kind of figure.
func (p *Painter) headed(title, under, kind string) *Sheet {
	const air = 20 // between the title and that word
	s := p.Blank()
	beside := KindLeft + s.WidthOf(kind, KindPx, canvas.Sans) + air
	if !s.g.Wide() {
		beside = KindRight + s.WidthOf(kind, SmallPx, canvas.Sans) + air
	}
	px := TitlePx
	if kind != "" {
		px = s.Fitting(title, s.g.Width-beside-beside, canvas.SerifBold, TitlePx, SmallPx)
	}
	mid := s.g.Width / 2
	s.Middled(p.icon, s.g.Icon)
	s.StyledText(title, mid, TitleY, px, canvas.SerifBold, theme.Black, canvas.Middle)
	s.StyledText(under, mid, AppNameY, AppNamePx, canvas.SerifItalic, theme.Black, canvas.Middle)
	s.Fill(image.Rect(0, HeadRule, s.g.Width, HeadRule+ruleWidth), theme.Black)
	return s
}

// Head is Headed with the word for the page's kind of figure.
func (p *Painter) Head(of atlas.Head) *Sheet {
	s := p.headed(of.Title, p.about.Title, of.Kind)
	if s.g.Wide() {
		s.StyledText(of.Kind, KindLeft, KindY, KindPx, canvas.Sans, theme.Black, canvas.Start)
	} else {
		s.StyledText(of.Kind, s.g.Width-KindRight, KindY, SmallPx, canvas.Sans, theme.Black, canvas.End)
	}
	return s
}

// Finish draws the credit over a page's controls and answers the frame.
func (s *Sheet) Finish(of atlas.Head) Drawn {
	if of.Inner {
		return s.Controls(of, Contents, s.p.firsts.Control[of.Subject])
	}
	if on, ok := s.p.firsts.Onward[of.Subject]; ok {
		return s.Controls(of, Contents, on)
	}
	return s.Controls(of, Contents)
}

// Controls draws the credit with some controls and those of every page.
func (s *Sheet) Controls(of atlas.Head, first ...Control) Drawn {
	if lowest := s.lowest(); lowest > s.g.Foot() {
		s.Cut = append(s.Cut, fmt.Sprintf("the foot of %s by %d px", of.Title, lowest-s.g.Foot()))
	}
	s.credit(of.Credit)
	first = append(first, Find)
	if of.Notes != "" { // only where there is something to write in
		written := notes
		written.Label = of.Notes
		first = append(first, written)
	}
	return s.Along(append(first, Bookmarks)...)
}

// credit draws a page's credit in one line, in two where that has no room.
func (s *Sheet) credit(words string) {
	const most, up, step = 2, 14, 30 // up is what the first of two stands over the place of one
	lines, y := s.Broken(words, s.g.Room(), LeastPx, canvas.Sans), s.g.CreditY
	if len(lines) > most {
		s.Cut = append(s.Cut, words)
		lines = lines[:most]
	}
	if len(lines) == most {
		y -= up
	}
	for i, l := range lines {
		s.Label(l, image.Pt(s.g.Width/2, y+i*step), s.g.Room(), LeastPx, canvas.Sans, canvas.Middle)
	}
}

// Along draws controls along the foot, spread before the menu's button. It
// answers the frame.
func (s *Sheet) Along(of ...Control) Drawn {
	const least = 14 // between the end of one's words and the next one's sign
	s.Fill(image.Rect(0, s.g.NavRule, s.g.Width, s.g.NavRule+ruleWidth), theme.Black)
	labels, before := make([]string, len(of)), len(s.Spots)
	for i, c := range of {
		labels[i] = c.Label
	}
	draw := func(c canvas.Canvas, i int, _ bool) {
		if of[i].Sign != nil {
			of[i].Sign(c)
		}
	}
	s.Foot(s.p.screens, screens.Foot{Labels: labels, Sign: draw, Left: Margin, Top: s.g.NavY, Menu: s.g.MenuControl}, screens.NoControl, Go, Menu)
	for i, c := range of { // what each is among the layout's, not its place
		if s.Spots[before+i].At = c.Nav; c.Act != 0 {
			s.Spots[before+i].Act, s.Spots[before+i].At = c.Act, c.At
		}
		if i > 0 && s.Spots[before+i].Box.Min.X-s.Spots[before+i-1].Box.Max.X < least {
			s.Cut = append(s.Cut, "the foot at "+c.Label)
		}
	}
	return Drawn{Frame: s.Img, Spots: s.Spots, Cut: s.Cut}
}

// lowest is how far down what answers a tap reaches.
func (s *Sheet) lowest() (y int) {
	for _, p := range s.Spots {
		y = max(y, p.Box.Max.Y)
	}
	return y
}

// Middled draws img in the middle of r, if there is one.
func (s *Sheet) Middled(img image.Image, r image.Rectangle) {
	if img != nil {
		size := img.Bounds().Size()
		s.Picture(img, screens.Rect(r.Min.X+(r.Dx()-size.X)/2, r.Min.Y+(r.Dy()-size.Y)/2, size.X, size.Y))
	}
}
