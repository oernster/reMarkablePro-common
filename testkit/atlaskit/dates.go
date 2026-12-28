package atlaskit

import (
	"fmt"

	"remarkablepro-common/ui/atlas"
)

// Retimed is a tap that changes the lines of time over a list: what the frame then says and whether it
// lists everything.
type Retimed struct {
	Act atlas.Act
	At  int
	All bool
	Say string
}

// DatesStay turns a timeline that says its page to a later one and changes its lines: a list of
// everything still shows the first that was there; one of some is no earlier. see is what a tap on
// something listed asks for, its At a place among all in order of time.
func (r *Rig) DatesStay(see atlas.Act, changes ...Retimed) {
	r.T.Helper()
	const turned = 4
	r.Sees()
	for page := 1; page <= turned; page++ {
		r.Does(atlas.Turn, page)
		r.Sees(fmt.Sprintf("page %d", page))
	}
	first, _ := r.Places.Page.First(see)
	for _, c := range changes {
		r.Does(c.Act, c.At)
		r.Sees(c.Say)
		if c.All {
			r.Box(see, first)
			continue
		}
		if last, _ := r.Places.Page.Last(see); last < first {
			r.T.Errorf("with %q the list goes back from %d to %d", c.Say, first, last)
		}
	}
}
