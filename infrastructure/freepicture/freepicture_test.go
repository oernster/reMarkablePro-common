package freepicture

import (
	"bytes"
	"context"
	"errors"
	"image"
	"image/jpeg"
	"testing"

	"remarkablepro-common/domain/article"
)

// A licence that asks for credit is linked where it is published; one that
// forbids passing a picture on has no address.
func TestWhereALicenceIsPublished(t *testing.T) {
	t.Parallel()
	for licence, want := range map[string]string{
		"CC0":             "https://creativecommons.org/publicdomain/zero/1.0/",
		"CC BY 2.0":       "https://creativecommons.org/licenses/by/2.0/",
		"CC BY-SA 3.0 de": "https://creativecommons.org/licenses/by-sa/3.0/de/",
		"Public domain":   "",
	} {
		if got, free := Licence(licence); !free || got != want {
			t.Errorf("%s is at %q (%v), want %q", licence, got, free, want)
		}
	}
	for _, closed := range []string{"", "CC BY-NC 4.0", "CC BY-ND 4.0", "CC BY", "GFDL", "CC BY-SA 4.0 or later", "No restrictions"} {
		if got, free := Licence(closed); free {
			t.Errorf("%q passed, at %q", closed, got)
		}
	}
}

// The credits link a picture's file and its licence, whatever the file is
// called.
func TestAPictureIsCredited(t *testing.T) {
	t.Parallel()
	const want = `| Robin (*E. r.*) | [A robin](https://en.wikipedia.org/w/index.php?oldid=7&title=A+robin) | [A \[b\] (c).jpg](https://commons.wikimedia.org/wiki/File:A_%5Bb%5D_%28c%29.jpg) | Some\|one | [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/) |` + "\n"
	if got := Credit("Robin (*E. r.*)", "A robin", 7, "A [b] (c).jpg", "Some|one", "CC BY 4.0"); got != want {
		t.Errorf("%q", got)
	}
	if got := Credit("X", "X", 7, "x.jpg", "Y", "Public domain"); got[len(got)-len("| Public domain |\n"):] != "| Public domain |\n" {
		t.Errorf("the public domain is linked: %q", got)
	}
}

type images struct {
	img image.Image
	err error
}

func (i images) Picture(context.Context, string) (image.Image, error) { return i.img, i.err }

// wide is a picture as wide as its room, in its own shape.
func wide(img image.Image, room image.Point) image.Image {
	size := img.Bounds().Size()
	return image.NewRGBA(image.Rect(0, 0, room.X, room.X*size.Y/size.X))
}

func TestAPictureIsMade(t *testing.T) {
	t.Parallel()
	good := article.Picture{Name: "A.jpg", Link: "https://example.com/a.jpg", Author: "Someone", Licence: "CC BY 4.0", Width: 3000, Height: 1000}
	m := Maker{Images: images{img: image.NewRGBA(image.Rect(0, 0, 3000, 1000))}, Room: image.Pt(960, 600), Within: wide, Quality: 80}
	got, err := m.Make(t.Context(), good)
	if err != nil {
		t.Fatal(err)
	}
	pic, err := jpeg.Decode(bytes.NewReader(got.JPEG))
	if err != nil || pic.Bounds().Size() != image.Pt(960, 320) || got.Size != image.Pt(960, 320) || got.File != "A.jpg" || got.Maker != "Someone" || got.Licence != "CC BY 4.0" {
		t.Errorf("made %v by %q: %v", got.Size, got.Maker, err)
	}
	if bytes.Contains(got.JPEG, []byte("Exif")) {
		t.Error("the picture keeps what the camera wrote")
	}
	const tooWide = 1 << 16 // more than a JPEG can hold
	for name, change := range map[string]func(*Maker, *article.Picture){
		"no maker":         func(_ *Maker, p *article.Picture) { p.Author = "" },
		"a closed licence": func(_ *Maker, p *article.Picture) { p.Licence = "CC BY-NC 4.0" },
		"no address":       func(_ *Maker, p *article.Picture) { p.Link = "" },
		"gone":             func(m *Maker, _ *article.Picture) { m.Images = images{err: errors.New("gone")} },
		"too large": func(m *Maker, _ *article.Picture) {
			m.Within = func(image.Image, image.Point) image.Image { return image.NewGray(image.Rect(0, 0, tooWide, 1)) }
		},
	} {
		m, p := m, good
		change(&m, &p)
		if _, err := m.Make(t.Context(), p); !errors.Is(err, ErrPicture) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
