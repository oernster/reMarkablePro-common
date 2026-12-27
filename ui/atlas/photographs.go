package atlas

import (
	"image"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/ui/album"
	"remarkablepro-common/ui/canvas"
)

// Pictures reads an atlas's photographs by the keys of its things: the whole one or the small
// one for a list.
type Pictures struct {
	Read func(key string, small bool) (image.Image, error)
	Log  logging.Logger
}

// How many are held ready: some pages of small ones and few of the large.
const (
	smallHeld = 60
	wholeHeld = 3
)

// NoPicture is said in the place of a photograph that cannot be read.
const NoPicture = "This picture cannot be shown."

// Photographs are those last shown, at the sizes they were drawn; each is read when it is
// first shown.
type Photographs struct{ small, whole *album.Album[string] }

// NewPhotographs are those from reads.
func NewPhotographs(from Pictures) *Photographs {
	of := func(small bool, most int) *album.Album[string] {
		return album.New(func(key string) (image.Image, error) { return from.Read(key, small) }, most, from.Log)
	}
	return &Photographs{small: of(true, smallHeld), whole: of(false, wholeHeld)}
}

// Whole is one of them whole, as large as room lets it be and no more than so many times its own
// size, which it answers as well. It is nil where p has none or it cannot be read.
func (p *Photographs) Whole(key string, room image.Point, most int) (img image.Image, own image.Point) {
	if p == nil {
		return nil, own
	}
	img = p.whole.All([]album.Want[string]{{Key: key, Room: room, Most: most}})[0]
	return img, p.whole.Size(key)
}

// Shown is what shows a thing in its place: its photograph where one is Held under Key, else
// what Otherwise draws there, if anything.
type Shown struct {
	Key       string
	Held      bool
	Box       image.Rectangle
	Otherwise func(image.Rectangle)
}

// Photographs draws what shows each thing in its place, small or whole. fills cuts a
// photograph to the shape of its place. Where from is nil, none can be shown.
func (s *Sheet) Photographs(from *Photographs, small, fills bool, of ...Shown) {
	images := make([]image.Image, len(of))
	if from != nil {
		var page []album.Want[string]
		var place []int
		for i, o := range of {
			if o.Held {
				page, place = append(page, album.Want[string]{Key: o.Key, Room: o.Box.Size(), Fills: fills}), append(place, i)
			}
		}
		held := from.whole
		if small {
			held = from.small
		}
		for i, img := range held.All(page) {
			images[place[i]] = img
		}
	}
	for i, o := range of {
		switch {
		case images[i] != nil:
			s.Middled(images[i], o.Box)
		case o.Held:
			s.Word(NoPicture, o.Box)
		case o.Otherwise != nil:
			o.Otherwise(o.Box)
		}
	}
}

// Credited draws the box r with what shows a thing, whole, over the lines that credit it; of
// needs no Box.
func (s *Sheet) Credited(from *Photographs, of Shown, credit string, r image.Rectangle) {
	const inside, step, under, to = 14, 36, 10, 6 // to is from a picture to its credit
	s.Card(r)
	of.Box = r.Inset(inside)
	lines := s.Broken(credit, of.Box.Dx(), LeastPx, canvas.Sans)
	of.Box.Max.Y -= len(lines)*step + to
	for i, l := range lines {
		s.Label(l, image.Pt(of.Box.Min.X, of.Box.Max.Y+to+(i+1)*step-under), of.Box.Dx(), LeastPx, canvas.Sans, canvas.Start)
	}
	s.Photographs(from, false, false, of)
}
