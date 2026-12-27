package screens

import (
	"strings"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
)

// What an app says of itself stands between its author and the projects it is built with, whole.
func TestAboutSaysTheNotice(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	const first = "It is for learning and tells you nothing about your own health or anybody else's, which is why these words are long enough to need a line more than a credit may have, whatever their size, on a page of any width."
	const second = "Nobody has read it."
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l, 1)
		lines, base := g.aboutText(canvas.NewWhite(fonts, g.Width, g.Height), "1.0.0", nil, first, second)
		var said []string
		for _, line := range lines {
			said = append(said, line.text)
		}
		all := strings.Join(said, " ")
		if !strings.Contains(all, Copyright+" "+first+" "+second+" "+CreditsTitle) {
			t.Errorf("%s: it says %q", l, all)
		}
		if base[len(base)-1] >= g.AboutBack.Min.Y {
			t.Errorf("%s: it runs into Back", l)
		}
	}
}
