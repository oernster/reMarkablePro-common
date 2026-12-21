package screens

import (
	"context"
	"image"
	"strings"
	"testing"
	"time"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/theme"
)

// fakeToggler names each frame in its pixels: the title, then the marks.
type fakeToggler struct{}

func (fakeToggler) Shared() Geometry { return For(surface.Landscape, 2) }
func (fakeToggler) Toggles(title string, _ []string, on []bool, note string) *image.RGBA {
	marks := ""
	for _, o := range on {
		marks += map[bool]string{true: "x", false: "o"}[o]
	}
	return drawn("toggles:" + title + ":" + marks + ":" + note)
}

func TestToggleAnswersTheChoiceTappedBackTimeoutOrGone(t *testing.T) {
	t.Parallel()
	labels := []string{"a", "b"}
	buttons := For(surface.Landscape, 2).ChoiceButtons(len(labels))
	for _, c := range []struct {
		name string
		end  func(s *fakeScreen, tick chan time.Time)
		want int
	}{
		{"choice", func(s *fakeScreen, _ chan time.Time) { s.taps <- centre(buttons[1]) }, 1},
		{"back", func(s *fakeScreen, _ chan time.Time) { s.taps <- centre(buttons[len(labels)]) }, Back},
		{"timeout", func(_ *fakeScreen, tick chan time.Time) { tick <- time.Time{} }, Timeout},
		{"closed", func(s *fakeScreen, _ chan time.Time) { close(s.closed) }, Gone},
	} {
		ses, s, tick := rig(1)
		got := make(chan int)
		go func() {
			got <- ses.Toggle(context.Background(), func() Toggler { return fakeToggler{} }, "T", labels, []bool{true, false}, "N")
		}()
		expect(t, s, "toggles:T:xo:N")
		s.taps <- image.Pt(0, 0)
		s.turns <- struct{}{}
		expect(t, s, "toggles:T:xo:N")
		c.end(s, tick)
		if i := <-got; i != c.want {
			t.Errorf("%s: answered %d, want %d", c.name, i, c.want)
		}
	}
}

// A list longer than the large grid holds takes the dense grid: its last
// choice and Back answer as their own.
func TestADenseToggleScreenAnswersItsLastChoiceAndBack(t *testing.T) {
	t.Parallel()
	labels := make([]string, ChoiceSlots+DenseSlots/2)
	on := make([]bool, len(labels))
	buttons := For(surface.Landscape, 2).ChoiceButtons(len(labels))
	for _, c := range []struct {
		tap  int
		want int
	}{{len(labels) - 1, len(labels) - 1}, {len(labels), Back}} {
		ses, s, _ := rig(1)
		got := make(chan int)
		go func() {
			got <- ses.Toggle(context.Background(), func() Toggler { return fakeToggler{} }, "T", labels, on, "")
		}()
		marks := ""
		for range labels {
			marks += "o"
		}
		expect(t, s, "toggles:T:"+marks+":")
		s.taps <- centre(buttons[c.tap])
		if i := <-got; i != c.want {
			t.Errorf("tap on button %d answered %d, want %d", c.tap, i, c.want)
		}
	}
}

// A box on is filled black with a white tick; a box off is an outline with
// white inside; the note is drawn in red beneath Back only when there is one.
func TestTheToggleScreenMarksEachChoiceAndTheNote(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		g := For(l, 2)
		p := NewPainter(g, fonts)
		img := p.Toggles("Title", []string{"On", strings.Repeat("Long label ", 9)}, []bool{true}, "A note")
		buttons := g.ChoiceButtons(2)
		boxOf := func(b image.Rectangle) image.Rectangle {
			return Rect(b.Min.X+Pad, b.Min.Y+(b.Dy()-toggleBox)/2, toggleBox, toggleBox)
		}
		on, off := boxOf(buttons[0]), boxOf(buttons[1])
		if got := img.At(on.Min.X+1, on.Min.Y+1); got != theme.Black {
			t.Errorf("%v: the box on is %v at its corner", l, got)
		}
		if got := img.At(off.Min.X+off.Dx()/2, off.Min.Y+off.Dy()/2); got != theme.White {
			t.Errorf("%v: the box off is %v inside", l, got)
		}
		back := buttons[2]
		if !redIn(img, image.Rect(0, back.Max.Y, g.Width, back.Max.Y+NoteDrop+NotePx/2)) {
			t.Errorf("%v: no red note beneath Back", l)
		}
		if back.Max.Y+NoteDrop >= g.Height {
			t.Errorf("%v: the note falls off the frame", l)
		}
		if quiet := p.Toggles("Title", []string{"On"}, nil, ""); redIn(quiet, quiet.Rect) {
			t.Errorf("%v: red drawn with no note", l)
		}
	}
}

func redIn(img *image.RGBA, r image.Rectangle) bool {
	for y := r.Min.Y; y < r.Max.Y; y++ {
		for x := r.Min.X; x < r.Max.X; x++ {
			if img.At(x, y) == theme.Red {
				return true
			}
		}
	}
	return false
}
