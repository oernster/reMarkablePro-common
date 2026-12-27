package atlas

import "slices"

// Option is something a list may be chosen by: Count is how many things it alone lists and At
// what a tap on it needs.
type Option struct {
	Name  string
	Count int
	On    bool
	At    int
}

// NoCount is the count of what is no choice of its own but the way to more.
const NoCount = -1

// Few are the first n of some options. One that is chosen has its place among them however far
// down it stands: the last that is not chosen gives way.
func Few(all []Option, n int) []Option {
	n = min(n, len(all))
	few := slices.Clone(all[:n])
	for _, o := range all[n:] {
		if !o.On {
			continue
		}
		for i := n - 1; i >= 0; i-- {
			if !few[i].On {
				few = append(slices.Delete(few, i, i+1), o)
				break
			}
		}
	}
	return few
}

// Compared is one thing told of each of those side by side. Differs says that what is known
// of them is not the same.
type Compared struct {
	Name    string
	Cells   []string
	Differs bool
}

// Unlike marks a row whose things differ.
const Unlike = "≠"

// Stepper is a figure between the arrows that change it; Less and More say whether each has
// somewhere to go. Under is a smaller line, such as the limit that was reached.
type Stepper struct {
	Label, Value, Under string
	Less, More          bool
}
