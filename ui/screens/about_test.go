package screens

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

func TestAboutAnswersBackAndIgnoresOtherTaps(t *testing.T) {
	t.Parallel()
	ses, s, _ := rig(1)
	got := make(chan int)
	go func() { got <- ses.About(context.Background(), About{Title: "App"}) }()
	expect(t, s, "about:App")
	s.taps <- image.Pt(0, 0)
	s.turns <- struct{}{}
	expect(t, s, "about:App")
	s.taps <- centre(For(surface.Landscape, 2).AboutBack)
	if c := <-got; c != Back {
		t.Fatalf("answered %d, want Back", c)
	}
}

func TestAboutTimesOutAndEndsWithTheWindow(t *testing.T) {
	t.Parallel()
	ses, s, tick := rig(1)
	got := make(chan int)
	go func() { got <- ses.About(context.Background(), About{}) }()
	expect(t, s, "about:")
	tick <- time.Time{}
	if c := <-got; c != Timeout {
		t.Fatalf("answered %d, want Timeout", c)
	}
	go func() { got <- ses.About(context.Background(), About{}) }()
	expect(t, s, "about:")
	close(s.closed)
	if c := <-got; c != Gone {
		t.Fatalf("answered %d, want Gone", c)
	}
}

// menuWith runs MenuWith on ses with About as the menu's first button and
// Licence as its second, answering what it answered.
func menuWith(ses Session, due <-chan time.Time) chan int {
	info := Info{About: About{Title: "App"}, Licence: story.View{Title: "L"}}
	got := make(chan int)
	go func() {
		c, n := ses.MenuWith(context.Background(), info, 0, 1, due, nil)
		if n != due {
			c = -100
		}
		got <- c
	}()
	return got
}

func TestBackOnAboutOrLicenceGoesBackToTheMenu(t *testing.T) {
	t.Parallel()
	ses, s, tick := rig(1)
	menu := For(surface.Landscape, 2).Menu
	got := menuWith(ses, make(chan time.Time))
	expect(t, s, "menu")
	s.taps <- centre(menu[0])
	expect(t, s, "about:App")
	s.taps <- centre(For(surface.Landscape, 2).AboutBack)
	expect(t, s, "menu")
	s.taps <- centre(menu[1])
	expect(t, s, "licence:L:0")
	s.taps <- centre(For(surface.Landscape, 2).StoryBack)
	expect(t, s, "menu")
	tick <- time.Time{}
	if c := <-got; c != Timeout {
		t.Fatalf("answered %d, want the menu's Timeout", c)
	}
}

func TestAboutOrLicenceLeftAloneOrClosedLeavesTheMenu(t *testing.T) {
	t.Parallel()
	ses, s, tick := rig(1)
	menu := For(surface.Landscape, 2).Menu
	got := menuWith(ses, make(chan time.Time))
	expect(t, s, "menu")
	s.taps <- centre(menu[0])
	expect(t, s, "about:App")
	tick <- time.Time{}
	if c := <-got; c != Timeout {
		t.Fatalf("About left alone answered %d, want Timeout", c)
	}
	got = menuWith(ses, make(chan time.Time))
	expect(t, s, "menu")
	s.taps <- centre(menu[1])
	expect(t, s, "licence:L:0")
	close(s.closed)
	if c := <-got; c != Gone {
		t.Fatalf("Licence then the window closing answered %d, want Gone", c)
	}
}

func TestNewInfoReadsEveryFile(t *testing.T) {
	t.Parallel()
	info, err := NewInfo(Files{Manifest: []byte(`{"name":"Sample App"}`), Logo: logo(t, theme.Red), Subtitle: "Sub",
		Version: "1.2.3\r\n", Licence: "TITLE\n\nText.", Address: "https://example.com/l", Credits: []Credit{{"Sample", "terms"}}})
	if err != nil || info.About.Title != "Sample App" || info.About.Subtitle != "Sub" || info.About.Version != "1.2.3" || len(info.About.Credits) != 1 || info.Licence.Title != "TITLE" || info.Licence.Published != "https://example.com/l" {
		t.Fatalf("got %+v, %v", info, err)
	}
}

// TestAboutNamesTheVersionFirst holds the version as About's first line under
// the logo, before the author; it is left out when there is none.
func TestAboutNamesTheVersionFirst(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	g := For(surface.Landscape, 2)
	c := canvas.NewWhite(fonts, g.Width, g.Height)
	if lines := aboutLines(c, g.StoryBody.Dx(), aboutCreditPx, "1.0.0", nil); lines[0].text != "Version 1.0.0" || lines[1].text != Author {
		t.Errorf("with a version: %q then %q", lines[0].text, lines[1].text)
	}
	if lines := aboutLines(c, g.StoryBody.Dx(), aboutCreditPx, "", []Credit{{"Sample", "its terms"}}); lines[0].text != Author || lines[len(lines)-1].text != "Sample: its terms" {
		t.Errorf("with none: %q first, %q last", lines[0].text, lines[len(lines)-1].text)
	}
}

func TestLicenceIsDrawnOnceThenReadLikeAStory(t *testing.T) {
	t.Parallel()
	ses, s, _ := rig(2)
	done := make(chan int)
	go func() {
		how, _ := ses.Licence(context.Background(), story.View{Title: "L"}, nil, nil)
		done <- how
	}()
	expect(t, s, "licence:L:0")
	s.taps <- centre(For(surface.Landscape, 2).StoryNext)
	expect(t, s, "licence:L:1")
	s.taps <- centre(For(surface.Landscape, 2).StoryBack)
	if how := <-done; how != Back {
		t.Fatalf("answered %d, want Back", how)
	}
	if len(s.shown) != 0 {
		t.Fatalf("%d frames more than one per page", len(s.shown))
	}
}

// logo is a PNG of one colour.
func logo(t *testing.T, c color.Color) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	r, g, b, a := c.RGBA()
	for p := 0; p < len(img.Pix); p += 4 {
		img.Pix[p], img.Pix[p+1], img.Pix[p+2], img.Pix[p+3] = uint8(r>>8), uint8(g>>8), uint8(b>>8), uint8(a>>8)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestNewAboutReadsTheNameAndTheLogo(t *testing.T) {
	t.Parallel()
	a, err := NewAbout([]byte(`{"id":"x","name":"Sample App"}`), logo(t, theme.Red))
	if err != nil || a.Title != "Sample App" || a.Logo == nil {
		t.Fatalf("got %+v, %v", a, err)
	}
	if a, err := NewAbout([]byte(`{`), logo(t, theme.Red)); err == nil || a.Logo == nil {
		t.Fatalf("a broken manifest: %+v, %v", a, err)
	}
	if a, err := NewAbout([]byte(`{"name":"Sample App"}`), []byte("not a picture")); err == nil || a.Title != "Sample App" || a.Logo != nil {
		t.Fatalf("a broken logo: %+v, %v", a, err)
	}
}

// An app with many sources has them in smaller words rather than over Back; one
// with none keeps the full size.
func TestAboutShrinksItsTextToEndAboveBack(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	many := []Credit{
		{"Sample places of the planets", "free to pass on"}, {"Sample planets of other stars, from an archive", "its acknowledgement is on a page of its own"},
		{"Sample stars from a database", "CC BY-SA 4.0"}, {"Sample pictures from a library", "each one's maker and licence are under it"}, {"Sample words", "CC BY-SA 4.0"},
	}
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l, 2)
		c := canvas.NewWhite(fonts, g.Width, g.Height)
		lines, base := g.aboutText(c, "10.10.10", many)
		last := len(lines) - 1
		if px := lines[last].px; px >= aboutCreditPx || px < aboutLeastPx {
			t.Errorf("layout %v: the credits are %d px", l, px)
		}
		if base[last]+aboutGap > g.AboutBack.Min.Y {
			t.Errorf("layout %v: the last line at %d is too near Back at %d", l, base[last], g.AboutBack.Min.Y)
		}
		if lines, _ := g.aboutText(c, "10.10.10", nil); lines[0].px != aboutPx || lines[len(lines)-1].px != aboutCreditPx {
			t.Errorf("layout %v: with room to spare the words are %d and %d px", l, lines[0].px, lines[len(lines)-1].px)
		}
	}
}

func TestAboutDrawsTheLogoAndKeepsItsTextAboveBack(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	pic, err := NewAbout([]byte(`{"name":"Sample App"}`), logo(t, theme.Red))
	if err != nil {
		t.Fatal(err)
	}
	// A version wider than any likely one, so the fit holds with room.
	pic.Version = "10.10.10"
	pic.Credits = []Credit{{"Sample maps of the world", "CC BY 4.0, simplified"}, {"Sample coasts of the world", "public domain"}}
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l, 2)
		c := canvas.NewWhite(fonts, g.Width, g.Height)
		lines, base := g.aboutText(c, pic.Version, pic.Credits)
		for _, line := range lines {
			if strings.HasSuffix(line.text, text.Ellipsis) || c.TextWidth(line.text, line.px, line.bold) > g.StoryBody.Dx() {
				t.Errorf("layout %v: %q is cut or too wide", l, line.text)
			}
		}
		if last := base[len(base)-1]; last >= g.AboutBack.Min.Y {
			t.Errorf("layout %v: the last line at %d reaches Back at %d", l, last, g.AboutBack.Min.Y)
		}
		img := NewPainter(g, fonts).About(pic)
		mid := g.AboutLogo.Min.Add(g.AboutLogo.Size().Div(2))
		if got := img.RGBAAt(mid.X, mid.Y); got != theme.Red {
			t.Errorf("layout %v: the logo's middle is %v", l, got)
		}
		edge := image.Pt(g.AboutBack.Min.X+g.AboutBack.Dx()/2, g.AboutBack.Min.Y+1)
		if got := img.RGBAAt(edge.X, edge.Y); got != theme.Black {
			t.Errorf("layout %v: Back's edge is %v", l, got)
		}
		if blank := NewPainter(g, fonts).About(About{}); blank.RGBAAt(mid.X, mid.Y) != theme.White {
			t.Errorf("layout %v: no logo still drew one", l)
		}
	}
}

func TestLicenceViewParagraphs(t *testing.T) {
	t.Parallel()
	v := LicenceView("  SAMPLE LICENCE\r\n Version 1\r\n\r\nFirst line\nwrapped.\n   \nSecond.\n", "https://example.com/l")
	want := story.View{Title: "SAMPLE LICENCE Version 1", Published: "https://example.com/l",
		Body: []story.Block{{Text: "First line wrapped."}, {Text: "Second."}}}
	if v.Title != want.Title || v.Published != want.Published || len(v.Body) != len(want.Body) {
		t.Fatalf("got %+v", v)
	}
	for i := range want.Body {
		if v.Body[i].Text != want.Body[i].Text {
			t.Errorf("paragraph %d %q, want %q", i, v.Body[i].Text, want.Body[i].Text)
		}
	}
	if e := LicenceView(" \n", "a"); e.Title != "" || len(e.Body) != 0 || e.Published != "a" {
		t.Errorf("an empty licence: %+v", e)
	}
}

func TestAboutDrawsTheSubtitleBetweenTheNameAndTheLogo(t *testing.T) {
	t.Parallel()
	const subtitle = "Your world at a glance"
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l, 2)
		c := canvas.NewWhite(fonts, g.Width, g.Height)
		if w := c.TextWidth(subtitle, aboutPx, false); w > g.StoryBody.Dx() {
			t.Errorf("layout %v: the subtitle is %d px, wider than %d", l, w, g.StoryBody.Dx())
		}
		band := image.Rect(g.StoryBody.Min.X, AboutSubtitleY-aboutPx/2, g.StoryBody.Max.X, g.AboutLogo.Min.Y)
		inked := func(img *image.RGBA) bool {
			for y := band.Min.Y; y < band.Max.Y; y++ {
				for x := band.Min.X; x < band.Max.X; x++ {
					if img.RGBAAt(x, y) == theme.Black {
						return true
					}
				}
			}
			return false
		}
		p := NewPainter(g, fonts)
		if !inked(p.About(About{Title: "App", Subtitle: subtitle})) {
			t.Errorf("layout %v: no subtitle between the name and the logo", l)
		}
		if inked(p.About(About{Title: "App"})) {
			t.Errorf("layout %v: ink between the name and the logo with no subtitle", l)
		}
	}
}

func TestCloseLabelNamesTheApp(t *testing.T) {
	t.Parallel()
	if got := CloseLabel("Sample App"); got != "Close Sample App" {
		t.Errorf("named: %q", got)
	}
	if got := CloseLabel(""); got != "Close" {
		t.Errorf("unnamed: %q", got)
	}
}

func TestAppNameReadsTheManifest(t *testing.T) {
	t.Parallel()
	if name, err := AppName([]byte(`{"name":"Sample App"}`)); err != nil || name != "Sample App" {
		t.Errorf("got %q, %v", name, err)
	}
	if name, err := AppName([]byte("not json")); err == nil || name != "" {
		t.Errorf("bad manifest: %q, %v", name, err)
	}
}
