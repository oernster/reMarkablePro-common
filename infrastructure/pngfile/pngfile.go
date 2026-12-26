// Package pngfile writes the pictures a command draws.
package pngfile

import (
	"image"
	"image/png"
	"os"
)

// Save writes img at path, whose folder must exist.
func Save(path string, img image.Image) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}
