// Package rings writes and reads the rings of a map built into an app, as part
// of a file of the app's own. For the commands that make such a file it also
// puts the lands and coasts of published GeoJSON files, Natural Earth's among
// them, on the map's grid.
package rings

import (
	"errors"

	"remarkablepro-common/domain/geography"
	"remarkablepro-common/infrastructure/packing"
)

// Pack writes all. Each corner is written as its distance from the one before
// it, which packs small.
func Pack(w *packing.Writer, all geography.Rings) {
	w.Count(len(all))
	for _, r := range all {
		w.Count(len(r.Corners))
		var last geography.Point
		for _, p := range r.Corners {
			w.Signed(int(p.X) - int(last.X))
			w.Signed(int(p.Y) - int(last.Y))
			last = p
		}
	}
}

var errNoCorners = errors.New("a ring with no corners")

// Unpack reads what Pack wrote. What is damaged is told of by r.Done.
func Unpack(r *packing.Reader) geography.Rings {
	all := make(geography.Rings, r.Count(r.Left()))
	for i := range all {
		corners := make([]geography.Point, r.Count(r.Left()))
		if len(corners) == 0 {
			r.Fail(errNoCorners)
			return nil
		}
		var x, y int
		for j := range corners {
			x, y = x+r.Signed(), y+r.Signed()
			corners[j] = geography.Point{X: int16(x), Y: int16(y)}
		}
		all[i] = geography.NewRing(corners)
	}
	return all
}
