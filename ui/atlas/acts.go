package atlas

import (
	"image"

	"remarkablepro-common/ui/spots"
)

// Act is what a tap asks for. The comment beside one that needs it says what a
// Spot's At is.
type Act int

const (
	Go        Act = iota + 1 // the control along the foot
	Menu                     // the corner menu
	Back                     // to what was showing before
	Turn                     // the page to turn to
	Open                     // the subject's place among those with a tile
	Move                     // -1 for the one before, 1 for the one after
	Read                     // the article
	AllNotes                 // the list of notes
	OpenNotes                // the line of the list of notes
	Look                     // what a line of a search stands for
	Key                      // the key's place on the keyboard
	Keep                     // the page
	Bookmark                 // the bookmark
	Remove                   // the bookmark
	Behind                   // the page About these figures
	Ask                      // Wikipedia, for what the search found nothing for
)

// Each is how many numbers a block of acts has. Every subject of an app may have
// a block of its own; the first of them starts at Own.
const (
	Each     = 100
	Own  Act = Each
)

// Block is where the block a is in starts; 0 for one every atlas has.
func (a Act) Block() Act { return a / Each * Each }

// Spot is a place on a frame that answers a tap.
type Spot = spots.Spot[Act]

// Drawn is a frame with the places on it that answer. Cut are the words that had
// to be shortened to fit, of which there are none.
type Drawn struct {
	Frame *image.RGBA
	Spots []Spot
	Cut   []string
}
