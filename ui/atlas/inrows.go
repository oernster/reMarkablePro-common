package atlas

import (
	"image"

	"remarkablepro-common/ui/album"
)

// InRows draws small photographs whole in the middle of r, side by side at one height and as large as
// fit, so far apart. Two or four of them stand in two rows where that shows them clearly larger. One
// that cannot be read leaves its room to the others. Where from is nil, none can be shown.
func (s *Sheet) InRows(from *Photographs, keys []string, r image.Rectangle, apart int) {
	if from == nil {
		return
	}
	page := make([]album.Want[string], len(keys))
	for i, k := range keys {
		page[i] = album.Want[string]{Key: k, Room: r.Size()}
	}
	var held []string
	var wide []float64 // of each to one of height
	for i, img := range from.small.All(page) {
		if img != nil {
			b := img.Bounds()
			held, wide = append(held, keys[i]), append(wide, float64(b.Dx())/float64(b.Dy()))
		}
	}
	var out []Shown
	for _, row := range rowsOf(wide, r, apart) {
		for _, box := range row {
			out = append(out, Shown{Key: held[len(out)], Held: true, Box: box})
		}
	}
	s.Photographs(from, true, false, out...)
}

// rowsOf are the places of pictures so wide to one of height, in one row or in two.
func rowsOf(wide []float64, r image.Rectangle, apart int) [][]image.Rectangle {
	const clearly = 1.1
	n := len(wide)
	if n == 2 || n == 4 {
		upper, lower := r, r
		upper.Max.Y = r.Min.Y + (r.Dy()-apart)/2
		lower.Min.Y = upper.Max.Y + apart
		if one := tallIn(wide, r, apart); min(tallIn(wide[:n/2], upper, apart), tallIn(wide[n/2:], lower, apart)) > one*clearly {
			return [][]image.Rectangle{rowOf(wide[:n/2], upper, apart), rowOf(wide[n/2:], lower, apart)}
		}
	}
	return [][]image.Rectangle{rowOf(wide, r, apart)}
}

// tallIn is how tall such pictures are in a row that r has room for.
func tallIn(wide []float64, r image.Rectangle, apart int) float64 {
	all := 0.
	for _, w := range wide {
		all += w
	}
	return min(float64(r.Dy()), float64(r.Dx()-apart*(len(wide)-1))/all)
}

func rowOf(wide []float64, r image.Rectangle, apart int) (out []image.Rectangle) {
	tall := tallIn(wide, r, apart)
	all := apart * (len(wide) - 1)
	for _, w := range wide {
		all += int(w * tall)
	}
	x, y := r.Min.X+(r.Dx()-all)/2, r.Min.Y+(r.Dy()-int(tall))/2
	for _, w := range wide {
		out = append(out, image.Rect(x, y, x+int(w*tall), y+int(tall)))
		x += int(w*tall) + apart
	}
	return out
}
