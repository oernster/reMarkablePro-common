package atlaskit

import (
	"image"
	"testing"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// An empty frame is found, as is one with only a line of words; one with a picture in it, a button
// and a rule are not.
func TestEmptyBoxes(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	const line = 4
	box := image.Rect(100, 100, 700, 500)
	for what, c := range map[string]struct {
		draw func(canvas.Canvas)
		want int
	}{
		"an empty frame": {func(c canvas.Canvas) { c.Panel(box, 0, line, theme.White, theme.Black) }, 1},
		"a frame with words alone": {func(c canvas.Canvas) {
			c.Panel(box, 0, line, theme.White, theme.Black)
			c.Text("no photograph", 400, 300, 40, false, theme.Black, canvas.Middle)
		}, 1},
		"a frame with a picture": {func(c canvas.Canvas) {
			c.Panel(box, 0, line, theme.White, theme.Black)
			c.Fill(box.Inset(40), theme.Grey)
		}, 0},
		"a button": {func(c canvas.Canvas) { c.Panel(image.Rect(100, 100, 700, 200), 0, line, theme.White, theme.Black) }, 0},
		"a rule":   {func(c canvas.Canvas) { c.Fill(image.Rect(0, 100, 800, 103), theme.Black) }, 0},
		"a page":   {func(canvas.Canvas) {}, 0},
	} {
		c0 := canvas.NewWhite(fonts, 800, 600)
		c.draw(c0)
		if got := EmptyBoxes(c0.Img); len(got) != c.want {
			t.Errorf("%s: found %v", what, got)
		}
	}
}
