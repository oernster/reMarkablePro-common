// Package photographs is how an atlas's built-in photographs stand in their folder: two files to
// each thing by its key, the whole one for its page and the small one for a list.
package photographs

import (
	"bytes"
	"image"
	"image/jpeg"
	"io/fs"
)

// What the names of the two files end in, after the key.
const (
	wholeEnds = ".jpg"
	smallEnds = "-small.jpg"
)

// Name is that of one of them.
func Name(key string, small bool) string {
	if small {
		return key + smallEnds
	}
	return key + wholeEnds
}

// Read reads one of them from their folder.
func Read(in fs.FS, key string, small bool) (image.Image, error) {
	raw, err := fs.ReadFile(in, Name(key, small))
	if err != nil {
		return nil, err
	}
	return jpeg.Decode(bytes.NewReader(raw))
}
