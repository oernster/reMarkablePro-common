// Package freepicture makes the pictures built into an app from those on
// Wikimedia Commons: only ones that may be passed on, made smaller, each with
// the credit its licence asks for. Only the commands that make an app's data
// use it, never an app.
package freepicture

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"net/url"
	"regexp"
	"strings"

	"remarkablepro-common/domain/article"
)

// ErrPicture is a picture that may not be passed on or cannot be had.
var ErrPicture = errors.New("the picture cannot be used")

const (
	commons   = "https://commons.wikimedia.org"
	wikipedia = "https://en.wikipedia.org/w/index.php"
	deeds     = "https://creativecommons.org"
)

// attributed is a Creative Commons licence that asks for credit and allows the
// rest, with its version and the country it was written for, if any.
var attributed = regexp.MustCompile(`^CC (BY|BY-SA) (\d\.\d)(?: ([a-z]{2}))?$`)

// Licence is where a licence is published, empty for the public domain. It
// reports false for one a picture may not be passed on under.
func Licence(name string) (address string, free bool) {
	switch name {
	case "Public domain":
		return "", true
	case "CC0":
		return deeds + "/publicdomain/zero/1.0/", true
	}
	m := attributed.FindStringSubmatch(name)
	if m == nil {
		return "", false
	}
	at := deeds + "/licenses/" + strings.ToLower(m[1]) + "/" + m[2] + "/"
	if m[3] != "" {
		at += m[3] + "/"
	}
	return at, true
}

// Images fetches and decodes a picture.
type Images interface {
	Picture(ctx context.Context, link string) (image.Image, error)
}

// Maker makes pictures no larger than Room, whole.
type Maker struct {
	Images Images
	Room   image.Point
	// Within is a picture scaled whole to the largest size room lets it be.
	Within func(img image.Image, room image.Point) image.Image
	// Quality is how closely the JPEG keeps to the original, of 100.
	Quality int
}

// Made is a picture as it is built in with what its credit says; File is its
// name on Wikimedia Commons.
type Made struct {
	JPEG                 []byte
	Size                 image.Point
	Maker, Licence, File string
}

// Make fetches p and makes the one built in. Encoding it afresh leaves out
// whatever the camera wrote.
func (m Maker) Make(ctx context.Context, p article.Picture) (Made, error) {
	if _, free := Licence(p.Licence); !free || !p.Usable() || p.Author == "" {
		return Made{}, fmt.Errorf("%w: %q by %q under %q", ErrPicture, p.Name, p.Author, p.Licence)
	}
	img, err := m.Images.Picture(ctx, p.Link)
	if err != nil {
		return Made{}, fmt.Errorf("%w: %v", ErrPicture, err)
	}
	kept := m.Within(img, m.Room)
	var out bytes.Buffer
	if err := jpeg.Encode(&out, kept, &jpeg.Options{Quality: m.Quality}); err != nil {
		return Made{}, fmt.Errorf("%w: %v", ErrPicture, err)
	}
	return Made{JPEG: out.Bytes(), Size: kept.Bounds().Size(), Maker: p.Author, Licence: p.Licence, File: p.Name}, nil
}

// cell keeps words within a cell of a Markdown table.
var cell = strings.NewReplacer("|", `\|`, "\n", " ", "\u2013", "-", "\u2014", "-", "[", `\[`, "]", `\]`)

// Cell is words as a cell of a Markdown table says them.
func Cell(words string) string { return cell.Replace(words) }

// Head names the cells Credit writes, with the line under them.
const Head = `| %s | Article | Picture | Picture by | Picture's licence |
|---|---|---|---|---|
`

// Credit is a line of the table of credits: what is shown, in Markdown, then
// its article at the revision quoted and its picture's file, maker and licence.
func Credit(what, article string, revision int64, file, maker, licence string) string {
	page := commons + (&url.URL{Path: "/wiki/File:" + strings.ReplaceAll(file, " ", "_")}).String()
	return CreditAt(page, what, article, revision, file, maker, licence)
}

// CreditAt is Credit for a picture whose file has a page elsewhere, as a museum's does.
func CreditAt(page, what, article string, revision int64, file, maker, licence string) string {
	from := wikipedia + "?" + url.Values{"title": {article}, "oldid": {fmt.Sprint(revision)}}.Encode()
	if at, _ := Licence(licence); at != "" {
		licence = fmt.Sprintf("[%s](%s)", licence, at)
	}
	return fmt.Sprintf("| %s | [%s](%s) | [%s](%s) | %s | %s |\n", what, Cell(article), from, Cell(file), page, Cell(maker), licence)
}
