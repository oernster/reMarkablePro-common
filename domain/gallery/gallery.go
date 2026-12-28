// Package gallery is the photographs, each kept by its own ID with what it shows and who made it.
package gallery

import (
	"slices"

	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/keyed"
)

// Photograph is one of them. Shows is its caption: what is on it, which is not always the thing on
// whose page it stands. Part is what is taken of the copy, by its left, top, right and foot in its own
// pixels; empty for all of it.
type Photograph struct {
	ID, Shows string
	Picture   cited.Picture
	Part      []int
	// Wide and High are the size of the copy an app holds, where its pages need it before it is read.
	Wide, High int `json:",omitempty"`
}

// List is all of them.
type List struct{ *keyed.List[Photograph] }

// New is a list of photographs.
func New(all []Photograph) *List {
	return &List{keyed.New(all, func(p *Photograph) string { return p.ID })}
}

// Held are those of ids that there are, in their order.
func (l *List) Held(ids []string) (out []*Photograph) {
	for _, id := range slices.Compact(slices.Clone(ids)) {
		if p := l.One(id); p != nil {
			out = append(out, p)
		}
	}
	return out
}
