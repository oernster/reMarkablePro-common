// Package writing is a notebook on the screen: where a page and its tools sit,
// how they are drawn and the loop that writes on them with the pen.
package writing

import (
	"image"

	"remarkablepro-common/ui/canvas"
	"remarkablepro-common/ui/spots"
)

// Act is what a tap on a notebook asks for. The comment beside one that needs it
// says what a Spot's At is.
type Act int

const (
	Finish        Act = iota + 1 // leave the notebook
	Menu                         // the corner menu
	Turn                         // the page to turn to
	Tool                         // the tool's place along the top
	Undo                         // the last change
	Redo                         // the last undone
	AddPage                      // after the one showing
	RemovePage                   // the one showing
	Half                         // the other half of the page
	PickPen                      // the pen
	PickThickness                // the thickness
	PickHue                      // the colour
	PickRubber                   // the eraser's size
	RubRound                     // erase what is circled
	EmptyPage                    // erase the page
	CopyInk                      // what is selected
	CutInk                       // what is selected
	DropInk                      // what is selected
	PasteInk                     // what was copied
	Forget                       // what was copied
	OnLayer                      // the layer to write on
	HideLayer                    // the layer to hide, else show
	DoLayer                      // what to do with the layer written on
	PickPaper                    // the paper

	// Own is the first of an app's own, which Pad.Own answers.
	Own Act = 100
)

// Spot is a place on a frame that answers a tap.
type Spot = spots.Spot[Act]

// Drawn is a frame with the places on it that answer. Cut are the words that
// had to be shortened to fit. Panel is where the open choices are, so that no
// ink is drawn through them.
type Drawn struct {
	Frame *image.RGBA
	Spots []Spot
	Cut   []string
	Panel image.Rectangle
}

// Painter draws notebooks in one layout.
type Painter struct {
	g     Geometry
	fonts *canvas.Fonts
}

// New is a painter drawing in g with fonts.
func New(g Geometry, fonts *canvas.Fonts) *Painter { return &Painter{g: g, fonts: fonts} }

// Geometry is where everything sits.
func (p *Painter) Geometry() Geometry { return p.g }

// sheet is a frame being drawn.
type sheet struct {
	spots.Sheet[Act]
	p *Painter
	g Geometry
}

func (p *Painter) on(c canvas.Canvas) *sheet {
	return &sheet{Sheet: spots.Sheet[Act]{Canvas: c}, p: p, g: p.g}
}

type (
	line   = [][2]float64
	choice = spots.Choice[Act]
)

const (
	// signSpan is the units across a sign; stroke the width of its lines.
	signSpan = 100
	stroke   = 5
	// buttonApart is from one button of a row to the next.
	buttonApart = 20
)

// pick is a choice in a row or a panel.
func pick(label string, on bool, act Act, at int) choice {
	return choice{Label: label, On: on, Act: act, At: at}
}
