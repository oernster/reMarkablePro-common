package atlas

import (
	"errors"
	"image"
	"testing"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/screens"
	"remarkablepro-common/ui/theme"
)

// The photographs of a row are of one height, apart, within their room and in the middle of it; two
// or four stand in two rows where they are clearly larger so.
func TestPhotographsStandInRows(t *testing.T) {
	t.Parallel()
	const apart = 12
	for what, c := range map[string]struct {
		wide []float64
		r    image.Rectangle
		rows int
	}{
		"two wide ones in a square":  {[]float64{1.5, 1.4}, image.Rect(100, 100, 400, 400), 2},
		"four in a square":           {[]float64{1, 1, 1, 1}, image.Rect(100, 100, 400, 400), 2},
		"four in a long room":        {[]float64{1, 1, 1, 1}, image.Rect(0, 0, 900, 150), 1},
		"two tall ones":              {[]float64{.6, .7}, image.Rect(0, 0, 300, 260), 1},
		"three have a row of theirs": {[]float64{1, .7, .9}, image.Rect(0, 0, 300, 300), 1},
		"one":                        {[]float64{2}, image.Rect(0, 0, 300, 300), 1},
	} {
		rows := rowsOf(c.wide, c.r, apart)
		if len(rows) != c.rows {
			t.Errorf("%s: %d rows", what, len(rows))
		}
		for _, row := range rows {
			for i, b := range row {
				if !b.In(c.r) || b.Dy() != row[0].Dy() || i > 0 && b.Min.X-row[i-1].Max.X != apart {
					t.Errorf("%s: %v of %v", what, b, row)
				}
			}
			if left, right := row[0].Min.X-c.r.Min.X, c.r.Max.X-row[len(row)-1].Max.X; left-right > 1 || right-left > 1 {
				t.Errorf("%s: %d on the left and %d on the right", what, left, right)
			}
		}
	}
}

// One that cannot be read leaves its room to the others; with none to read nothing is drawn.
func TestAPhotographThatIsNotThere(t *testing.T) {
	t.Parallel()
	fonts, err := canvas.NewFonts()
	if err != nil {
		t.Fatal(err)
	}
	from := NewPhotographs(Pictures{Log: &testkit.Log{}, Read: func(key string, small bool) (image.Image, error) {
		if key == "gone" {
			return nil, errors.New("not there")
		}
		return testkit.Picture(key, small)
	}})
	s, r := New(For(surface.Landscape), fonts, screens.About{}, Firsts{}).Blank(), image.Rect(400, 300, 800, 600)
	s.InRows(nil, []string{"a"}, r, 10)
	s.InRows(from, []string{"gone"}, r, 10)
	middle := func() bool { return s.Img.RGBAAt(600, 450) != theme.White }
	if middle() {
		t.Error("something is drawn")
	}
	if s.InRows(from, []string{"gone", "a"}, r, 10); !middle() || s.Img.RGBAAt(405, 305) == theme.White {
		t.Error("the one that is there has not all the room")
	}
}
