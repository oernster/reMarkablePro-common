package screens

import (
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	_ "image/png" // the logo is a PNG
	"slices"
	"strings"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/text"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// Wording of the menu buttons that open the About and Licence screens.
const (
	AboutLabel   = "About"
	LicenceLabel = "Licence"
)

// What every app's About screen says under its logo: the author, the
// copyright and the open source projects each build ships.
const (
	Author       = "by Oliver Ernster"
	Copyright    = "© Oliver Ernster 2026"
	CreditsTitle = "Built with open source:"
	// versionWord starts the line naming the build's version.
	versionWord = "Version"
	// closeWord starts the menu button that closes the app.
	closeWord = "Close"
)

// Credit is one open source project a build ships and the terms it comes
// under.
type Credit struct{ Project, Terms string }

// Credits are the open source projects every build ships, each with the
// licence read from its own file: Go and the golang.org/x modules the shared
// code links (the Go Authors' LICENSE files) and the fonts it embeds
// (ui/canvas/fonts/LICENSE-DejaVu.txt). Only direct dependencies are named.
var Credits = []Credit{
	{"Go and golang.org/x image, net and sys", "BSD 3-Clause licence, the Go Authors"},
	{"DejaVu fonts", "Bitstream Vera licence; DejaVu's changes are public domain"},
}

// creditJoin joins a credit's project to its terms on one line.
const creditJoin = ": "

// Text sizes on the About screen. The credits shrink from aboutCreditPx, the
// lines above them in step, until all of it ends above Back; never below
// aboutLeastPx, the smallest a label may be.
const (
	aboutPx       = 56
	aboutCreditPx = 40
	aboutLeastPx  = 30
	// aboutGap parts the logo from the text and the copyright from the
	// credits.
	aboutGap = 40
)

// About is what an app's About screen shows besides the shared wording: the
// app's name, the line under it (empty for none), its version from its
// VERSION file (empty for none) and its logo, which is nil when it could not
// be read. Mark is the logo trimmed to its solid part, for
// a banner, where the logo's empty margin would make it look smaller than
// the text beside it; nil with the logo.
type About struct {
	Title    string
	Subtitle string
	Version  string
	Logo     image.Image
	Mark     image.Image
	// Notice is what the app says of itself under its author, a passage each; none for most.
	Notice []string
	// Credits are what this app alone ships from others, named after Credits.
	Credits []Credit
}

// NewAbout is the About of an app from its files: its AppLoad manifest (which
// names it) and its logo. Whatever cannot be read is left out, with the error.
func NewAbout(manifest, logo []byte) (About, error) {
	var a About
	var err error
	a.Title, err = AppName(manifest)
	img, _, logoErr := image.Decode(bytes.NewReader(logo))
	if logoErr != nil {
		return a, fmt.Errorf("the logo: %w", logoErr)
	}
	a.Logo, a.Mark = img, Solid(img)
	return a, err
}

// AppName is the app's name from its AppLoad manifest; empty, with the error,
// when the manifest cannot be read.
func AppName(manifest []byte) (string, error) {
	var m struct{ Name string }
	if err := json.Unmarshal(manifest, &m); err != nil {
		return "", fmt.Errorf("the manifest: %w", err)
	}
	return m.Name, nil
}

// CloseLabel is the menu button that closes the app named name: "Close"
// with the name; "Close" alone when there is none.
func CloseLabel(name string) string {
	if name == "" {
		return closeWord
	}
	return closeWord + " " + name
}

// Info is what an app's About and Licence screens show.
type Info struct {
	About   About
	Licence story.View
}

// Files are what an app builds into itself for its About and Licence
// screens: its AppLoad manifest, its logo, the line About shows under its
// name (empty for none), its VERSION file's text, its licence and the
// address the licence is published at.
type Files struct {
	Manifest, Logo                      []byte
	Subtitle, Version, Licence, Address string
	// Credits are what the app alone ships from others.
	Credits []Credit
}

// NewInfo is an app's Info from its files, the version trimmed of the
// VERSION file's line end. Whatever cannot be read is left out, with the
// error.
func NewInfo(f Files) (Info, error) {
	a, err := NewAbout(f.Manifest, f.Logo)
	a.Subtitle, a.Version, a.Credits = f.Subtitle, strings.TrimSpace(f.Version), f.Credits
	return Info{About: a, Licence: LicenceView(f.Licence, f.Address)}, err
}

// VersionLine is how About names version: "Version 1.0.0"; empty for none.
func VersionLine(version string) string {
	if version == "" {
		return ""
	}
	return versionWord + " " + version
}

// aboutLine is one line of the About screen's text; gap puts aboutGap above
// it.
type aboutLine struct {
	text string
	px   int
	bold bool
	gap  bool
}

// aboutMaxLines is the most lines one piece of the About text wraps to; past
// it the last line is cut with an ellipsis.
const aboutMaxLines = 2

// noticeMaxLines is that of a piece of an app's Notice, whose words must all be read.
const noticeMaxLines = 6

// aboutText is the About screen's lines with their baselines, in the largest
// size that leaves aboutGap above Back.
func (g Geometry) aboutText(c canvas.Canvas, version string, own []Credit, notice ...string) (lines []aboutLine, base []int) {
	for px := aboutCreditPx; px >= aboutLeastPx; px-- {
		lines = aboutLines(c, g.StoryBody.Dx(), px, version, own, notice...)
		base = g.aboutBaselines(lines)
		if base[len(base)-1]+aboutGap <= g.AboutBack.Min.Y {
			break
		}
	}
	return lines, base
}

// aboutLines are the About screen's lines at width with the credits in
// creditPx: the version, when there
// is one, then the author and the copyright, with a gap before the credits.
// A credit takes one line where it fits, else its project and its terms
// take a line each; any piece still too wide wraps.
func aboutLines(c canvas.Canvas, width, creditPx int, version string, own []Credit, notice ...string) []aboutLine {
	leadPx := aboutPx * creditPx / aboutCreditPx
	var pieces []aboutLine
	if line := VersionLine(version); line != "" {
		pieces = append(pieces, aboutLine{text: line, px: leadPx})
	}
	pieces = append(pieces, aboutLine{text: Author, px: leadPx}, aboutLine{text: Copyright, px: leadPx})
	for i, words := range notice {
		pieces = append(pieces, aboutLine{text: words, px: creditPx, bold: true, gap: i == 0})
	}
	pieces = append(pieces, aboutLine{text: CreditsTitle, px: creditPx, bold: true, gap: true})
	fits := c.Fits(width, creditPx, false)
	for _, credit := range slices.Concat(Credits, own) {
		if whole := credit.Project + creditJoin + credit.Terms; fits(whole) {
			pieces = append(pieces, aboutLine{text: whole, px: creditPx})
			continue
		}
		pieces = append(pieces, aboutLine{text: credit.Project, px: creditPx}, aboutLine{text: credit.Terms, px: creditPx})
	}
	var out []aboutLine
	for _, piece := range pieces {
		most := aboutMaxLines
		if slices.Contains(notice, piece.text) {
			most = noticeMaxLines
		}
		for i, line := range text.WrapWords(piece.text, c.Fits(width, piece.px, piece.bold), most) {
			l := piece
			l.text, l.gap = line, piece.gap && i == 0
			out = append(out, l)
		}
	}
	return out
}

// About draws the About screen: the app's name, its logo, its version and the
// shared wording under it, then Back.
func (p *Painter) About(a About) *image.RGBA {
	c := p.frame()
	c.Text(a.Title, p.g.Width/2, ChoiceTitleY, ChoiceTitlePx, true, theme.Black, canvas.Middle)
	if a.Subtitle != "" {
		c.Text(a.Subtitle, p.g.Width/2, AboutSubtitleY, aboutPx, false, theme.Black, canvas.Middle)
	}
	if a.Logo != nil {
		c.Picture(a.Logo, p.g.AboutLogo)
	}
	lines, base := p.g.aboutText(c, a.Version, a.Credits, a.Notice...)
	for i, l := range lines {
		c.Text(l.text, p.g.Width/2, base[i], l.px, l.bold, theme.Black, canvas.Middle)
	}
	storyButton(c, p.g.AboutBack, BackLabel)
	return c.Img
}

// aboutBaselines are the baselines of the About screen's lines, under the
// logo.
func (g Geometry) aboutBaselines(lines []aboutLine) []int {
	out := make([]int, len(lines))
	y := g.AboutLogo.Max.Y + aboutGap
	for i, l := range lines {
		if l.gap {
			y += aboutGap
		}
		y += lineH(float64(l.px))
		out[i] = y
	}
	return out
}

// LicenceView is a licence's text as a page read like a story: its first
// paragraph the title, the address it is published at under it and the rest
// its paragraphs, each with its lines joined. A line of nothing but spaces
// ends a paragraph as an empty one does.
func LicenceView(licence, address string) story.View {
	var paras, words []string
	end := func() {
		if len(words) > 0 {
			paras = append(paras, strings.Join(words, " "))
			words = nil
		}
	}
	for _, line := range strings.Split(licence, "\n") {
		f := strings.Fields(line)
		if len(f) == 0 {
			end()
		}
		words = append(words, f...)
	}
	end()
	v := story.View{Published: address}
	if len(paras) == 0 {
		return v
	}
	v.Title = paras[0]
	for _, p := range paras[1:] {
		v.Body = append(v.Body, story.Block{Text: p})
	}
	return v
}
