package sources

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"regexp"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/infrastructure/freepicture"
	"remarkablepro-common/infrastructure/photographs"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/pinned"
)

// The rooms the pictures are made for: a page of its own and a tile of a list.
var (
	WholeRoom = image.Pt(960, 960)
	SmallRoom = image.Pt(500, 500)
)

// pictureQuality is how closely the JPEGs keep to the originals, of 100.
const pictureQuality = 85

// aside is what Commons writes round a maker's name: a credit that holds it was copied, not read.
var aside = regexp.MustCompile(`^(User|File):|No machine-readable|Unknown author|original uploader|[Pp]lease credit|assumed$`)

// Bytes fetches what an address answers.
type Bytes interface {
	Bytes(ctx context.Context, link string) ([]byte, error)
}

// had is a picture that is fetched already.
type had struct{ image.Image }

// Picture answers freepicture.Images.
func (h had) Picture(context.Context, string) (image.Image, error) { return h.Image, nil }

// Shot is a photograph to be built in: what it is of by its key and what is taken of the copy
// that is named; an empty Part takes all of it. Room is that of its whole picture where
// it is looked at more closely than others; none is WholeRoom.
type Shot struct {
	Key string
	cited.Picture
	Part image.Rectangle
	Room image.Point
}

// Photograph makes the two pictures built in of the copy that p names. One smaller
// than its room is not enlarged; one that can be seen through stands on white. Its maker is a plain name.
func Photograph(ctx context.Context, from Bytes, may picture.Limits, within func(image.Image, image.Point) image.Image, p Shot) (whole, small []byte, err error) {
	if at, free := freepicture.Licence(p.Licence); !free || at != p.LicenceAddress {
		return nil, nil, fmt.Errorf("%w: %s is under %q at %q", ErrSource, p.File, p.Licence, p.LicenceAddress)
	}
	if aside.MatchString(p.Maker) {
		return nil, nil, fmt.Errorf("%w: %s has no plain name for its maker: %q", ErrSource, p.File, p.Maker)
	}
	body, err := from.Bytes(ctx, p.Copy)
	if err != nil {
		return nil, nil, err
	}
	if err := pinned.Check(p.File, p.Sum, body); err != nil {
		return nil, nil, err
	}
	img, err := may.Decode(body)
	if err != nil {
		return nil, nil, err
	}
	if !p.Part.Empty() {
		if !p.Part.In(img.Bounds()) {
			return nil, nil, fmt.Errorf("%w: %s is %v and has no part %v", ErrSource, p.File, img.Bounds(), p.Part)
		}
		img = cut(img, p.Part)
	}
	if p.Room == (image.Point{}) {
		p.Room = WholeRoom
	}
	size := img.Bounds().Size()
	shrunk := func(img image.Image, room image.Point) image.Image {
		if size.X <= room.X && size.Y <= room.Y {
			return onWhite(img)
		}
		return within(img, room)
	}
	for _, one := range []struct {
		room image.Point
		into *[]byte
	}{{p.Room, &whole}, {SmallRoom, &small}} {
		maker := freepicture.Maker{Images: had{img}, Room: one.room, Within: shrunk, Quality: pictureQuality}
		made, err := maker.Make(ctx, article.Picture{Name: p.File, Link: p.Copy, Author: p.Maker, Licence: p.Licence, Width: size.X, Height: size.Y})
		if err != nil {
			return nil, nil, err
		}
		*one.into = made.JPEG
	}
	return whole, small, nil
}

// cut is a part of a picture as one of its own.
func cut(img image.Image, part image.Rectangle) image.Image {
	out := image.NewRGBA(image.Rectangle{Max: part.Size()})
	draw.Draw(out, out.Rect, img, part.Min, draw.Src)
	return out
}

// onWhite is img where nothing shows through it, else img on white: a JPEG would have black there.
func onWhite(img image.Image) image.Image {
	if whole, tells := img.(interface{ Opaque() bool }); tells && whole.Opaque() {
		return img
	}
	b := img.Bounds()
	out := image.NewRGBA(image.Rectangle{Max: b.Size()})
	draw.Draw(out, out.Rect, image.White, image.Point{}, draw.Src)
	draw.Draw(out, out.Rect, img, b.Min, draw.Over)
	return out
}

// Shoot makes the two files of each photograph in folder and takes away those of nothing. It
// answers how many bytes they have.
func Shoot(ctx context.Context, from Bytes, may picture.Limits, within func(image.Image, image.Point) image.Image, folder string, of []Shot) (size int, faults error) {
	const readable, folders = 0o644, 0o755
	if err := os.MkdirAll(folder, folders); err != nil {
		return 0, err
	}
	made := map[string]bool{}
	for _, s := range of {
		whole, small, err := Photograph(ctx, from, may, within, s)
		if err != nil {
			faults = errors.Join(faults, fmt.Errorf("%s: %w", s.Key, err))
			continue
		}
		for is, body := range map[bool][]byte{false: whole, true: small} {
			name := photographs.Name(s.Key, is)
			made[name] = true
			size += len(body)
			faults = errors.Join(faults, os.WriteFile(filepath.Join(folder, name), body, readable))
		}
	}
	if faults != nil {
		return 0, faults
	}
	there, err := os.ReadDir(folder)
	for _, f := range there {
		if !made[f.Name()] {
			err = errors.Join(err, os.Remove(filepath.Join(folder, f.Name())))
		}
	}
	return size, err
}
