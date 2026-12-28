package plot

import (
	"image"
	"math"
	"testing"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/ui/theme"
)

func long(l Line) (sum float64) {
	for i := 1; i < len(l); i++ {
		sum += math.Hypot(float64(l[i].X-l[i-1].X), float64(l[i].Y-l[i-1].Y))
	}
	return sum
}

// Dashes run on round a corner with the same space between them; what is left
// at the end is a shorter one.
func TestDashesRunRoundCorners(t *testing.T) {
	t.Parallel()
	bent := Line{{0, 0}, {25, 0}, {25, 30}}
	dashes := bent.Dashes(10, 5)
	if len(dashes) != 4 {
		t.Fatalf("%d dashes: %v", len(dashes), dashes)
	}
	for i, want := range []float64{10, 10, 10, 10} {
		if got := long(dashes[i]); math.Abs(got-want) > 0.01 {
			t.Errorf("dash %d is %.2f long", i, got)
		}
	}
	if from := dashes[2][0]; from != (Dot{25, 5}) {
		t.Errorf("the third starts at %v", from)
	}
	if last := bent.Dashes(20, 20); len(last) != 2 || math.Abs(long(last[1])-15) > 0.01 {
		t.Errorf("the last dash is %v", last)
	}
	if around := bent.Dashes(30, 5); len(around[0]) != 3 {
		t.Errorf("a dash over the corner is %v", around[0])
	}
	if whole := bent.Dashes(10, 0); len(whole) != 1 || long(whole[0]) != long(bent) {
		t.Errorf("with no space between them they are %v", whole)
	}
	if none := (Line{}).Dashes(10, 5); len(none) != 1 || len(none[0]) != 0 {
		t.Errorf("a line of nothing has %v", none)
	}
}

// A line stays open: nothing is drawn from its end back to its start. Its
// corners closer than a pixel are left out but for the last.
func TestATrailIsOpen(t *testing.T) {
	t.Parallel()
	world := geography.Extent{West: -180, South: -60, East: 180, North: 85, Squeeze: 0.8, MostZoom: 5}
	f := world.On(world.Whole(), 360, 145)
	corners := []geography.Point{{X: -5000, Y: 0}, {X: -4999, Y: 0}, {X: 0, Y: 0}, {X: 0, Y: 2000}, {X: 1, Y: 2000}}
	origin := image.Pt(20, 10)
	line := Follow(corners, f, origin)
	if len(line) != 4 {
		t.Fatalf("the line has %d corners: %v", len(line), line)
	}
	x, y := f.Corner(corners[4])
	if last := line[3]; math.Abs(float64(last.X)-x-20) > 0.01 || math.Abs(float64(last.Y)-y-10) > 0.01 {
		t.Errorf("it ends at %v", last)
	}
	img := image.NewRGBA(image.Rect(0, 0, 400, 200))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	b := NewBand(img, img.Rect)
	b.Trail(line, 4)
	b.Paint(theme.Blue)
	at := func(p, q Dot) bool { return img.RGBAAt(int((p.X+q.X)/2), int((p.Y+q.Y)/2)) == theme.Blue }
	if !at(line[0], line[1]) || !at(line[1], line[2]) {
		t.Error("a side is not drawn")
	}
	if at(line[0], line[2]) {
		t.Error("the end is joined to the start")
	}
}
