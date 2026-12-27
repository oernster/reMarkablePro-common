package plot

import (
	"image"
	"math"
	"slices"
)

// crossed are where the sides of a shape cross the level at, in order: up and down the page
// when down, else across it.
func crossed(of Shape, at float32, down bool, into []float32) []float32 {
	for _, l := range of {
		p := l[len(l)-1]
		for _, q := range l {
			a, b := p, q
			p = q
			if down {
				a.X, a.Y, b.X, b.Y = a.Y, a.X, b.Y, b.X
			}
			if (a.Y > at) != (b.Y > at) {
				into = append(into, a.X+(at-a.Y)*(b.X-a.X)/(b.Y-a.Y))
			}
		}
	}
	slices.Sort(into)
	return into
}

// Middle is the stretch of a shape for a number to stand on: the one whose middle lies furthest
// from the shape's edges and from those of room; of those as far, the one with the most above
// and below it.
func (of Shape) Middle(room image.Rectangle) (best Run) {
	const tries, half = 24, 2 // how many rows are tried
	const deep = 0.25         // what the room above and below counts for besides
	west, north, east, south := float32(room.Min.X), float32(room.Min.Y), float32(room.Max.X), float32(room.Max.Y)
	top, foot := float32(math.Inf(1)), float32(math.Inf(-1))
	for _, l := range of {
		for _, d := range l {
			top, foot = min(top, d.Y), max(foot, d.Y)
		}
	}
	top, foot = max(top, north), min(foot, south)
	if top >= foot {
		return best
	}
	var far float32
	var across, down []float32
	for i := range tries {
		y := top + (foot-top)*(float32(i)+1.0/half)/tries
		across = crossed(of, y, false, across[:0])
		for j := 1; j < len(across); j += half {
			from, to := max(across[j-1], west), min(across[j], east)
			if to <= from {
				continue
			}
			x := (from + to) / half
			down = crossed(of, x, true, down[:0])
			for k := 1; k < len(down); k += half {
				above, below := max(down[k-1], north), min(down[k], south)
				rise := min(y-above, below-y)
				if near := min(rise, (to-from)/half) + deep*rise; rise > 0 && near > far {
					far, best = near, Run{From: int(from), To: int(to), Y: int(y)}
				}
			}
		}
	}
	return best
}
