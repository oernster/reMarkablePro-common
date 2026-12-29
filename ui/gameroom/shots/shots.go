// Package shots draws a sample of each page of a board game's app, for its tests and for the pictures of its README.
package shots

import (
	"image"

	"remarkablepro-common/domain/surface"
	"remarkablepro-common/ui/gameroom"
	"remarkablepro-common/ui/screens"
)

// Shot is a page: its name with a desk that shows it. Menu is one with the corner menu open.
type Shot[D any] struct {
	Name string
	Desk D
	Menu bool
}

// Painter draws an app's desk in one layout.
type Painter[D any] interface {
	Page(D) gameroom.Drawn
	Menu(labels []string) screens.Drawer
	Called() string
}

// Draw is the page as a painter draws it.
func (s Shot[D]) Draw(p Painter[D]) gameroom.Drawn {
	d := p.Page(s.Desk)
	if s.Menu {
		d.Frame = p.Menu([]string{screens.BackLabel, "About", "Licence", screens.CloseLabel(p.Called())}).Menu(d.Frame)
	}
	return d
}

// Each draws shots in both layouts, one after another, for keep to take under a name.
func Each[D any, P Painter[D]](of []Shot[D], by gameroom.Both[P], keep func(name string, img *image.RGBA) error) error {
	for _, l := range []surface.Layout{surface.Landscape, surface.Portrait} {
		for _, s := range of {
			if err := keep(s.Name+"-"+string(l), s.Draw(by.For(l)).Frame); err != nil {
				return err
			}
		}
	}
	return nil
}
