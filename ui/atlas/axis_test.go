package atlas_test

import (
	"image"
	"testing"

	"remarkablepro-common/ui/atlas"
)

// Each mark on the line stands in one place that answers. That is as wide as a finger
// and none lies over another; a mark alone has its own, a crowd leads to one of those in it.
func TestReachesOnTheLine(t *testing.T) {
	t.Parallel()
	const room = 2000
	a := atlas.Axis{X: 40, Room: room, Y: 500, From: 0, To: room} // a year is a pixel
	years := []int{0, 300, 340, 341, 420, 1000, 1000 + atlas.Finger, 1500, 1500 + atlas.Finger - 1, 2000}
	reaches := a.Reaches(years)
	var boxes []image.Rectangle
	for _, r := range reaches {
		boxes = append(boxes, r.Box)
		if r.Box.Dx() < atlas.Finger {
			t.Errorf("%v is less than a finger", r.Box)
		}
	}
	apart(t, boxes, image.Rect(0, 0, room+80, 1000))
	alone := map[int]bool{0: true, 4: true, 5: true, 6: true, 9: true}
	for i, year := range years {
		held := 0
		for _, r := range reaches {
			if x := a.At(year); r.Box.Min.X <= x && x < r.Box.Max.X {
				held++
				if r.Crowd == alone[i] || alone[i] && r.Of != i {
					t.Errorf("%d answers as %+v", year, r)
				}
			}
		}
		if held != 1 {
			t.Errorf("%d stands in %d places", year, held)
		}
	}
}

// apart checks that boxes lie in r, none over another.
func apart(t *testing.T, boxes []image.Rectangle, r image.Rectangle) {
	t.Helper()
	for i, b := range boxes {
		if !b.In(r) {
			t.Errorf("%v lies outside %v", b, r)
		}
		for _, o := range boxes[:i] {
			if b.Overlaps(o) {
				t.Errorf("%v lies over %v", b, o)
			}
		}
	}
}
