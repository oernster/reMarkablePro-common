// Package shots is what the pictures of an atlas's screens are drawn over: a desk
// that keeps nothing on a disk. An app's own shot package draws them; its goldens
// and its README have the same ones.
package shots

import (
	"image"
	"slices"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/domain/surface"
)

// Shot is one picture and the file name it is saved under.
type Shot struct {
	Name  string
	Image *image.RGBA
}

// File is the picture with its file name.
func (s Shot) File() (string, image.Image) { return s.Name, s.Image }

// Of is app's screen called name as it is in layout l.
func Of(app, name string, l surface.Layout, img *image.RGBA) Shot {
	return Shot{Name: app + "-" + name + "-" + string(l) + ".png", Image: img}
}

// Nowhere keeps no state.
type Nowhere[P any] struct{}

func (Nowhere[P]) Read() (atlas.State[P], error) { return atlas.State[P]{}, nil }
func (Nowhere[P]) Write(atlas.State[P]) error    { return nil }

// Notebooks keeps what is written for as long as the pictures are drawn.
type Notebooks struct {
	kept  map[string]ink.Book
	names []string
}

// Read is the notebook under key, empty for one nothing is written in.
func (n *Notebooks) Read(key string) (ink.Book, error) { return n.kept[key], nil }

func (n *Notebooks) Write(key string, b ink.Book) error {
	if n.kept == nil {
		n.kept = map[string]ink.Book{}
	}
	if _, known := n.kept[key]; !known {
		n.names = append(n.names, key)
	}
	n.kept[key] = b
	return nil
}

// Remove forgets the notebook under key.
func (n *Notebooks) Remove(key string) error {
	delete(n.kept, key)
	n.names = slices.DeleteFunc(n.names, func(name string) bool { return name == key })
	return nil
}

// Names are the notebooks in the order they were first written in.
func (n *Notebooks) Names() []string { return slices.Clone(n.names) }
