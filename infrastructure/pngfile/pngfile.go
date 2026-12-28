// Package pngfile writes the pictures a command draws.
package pngfile

import (
	"flag"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

// Named is a picture with the name of its file.
type Named interface {
	File() (name string, img image.Image)
}

// Command is a whole command that writes the pictures draw answers to the folder named by -out,
// which must exist.
func Command[P Named](draw func() ([]P, error)) {
	out := flag.String("out", ".", "the folder the pictures are written to")
	flag.Parse()
	of, err := draw()
	if err == nil {
		err = Write(*out, of)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// Write writes each picture in folder and prints where it is.
func Write[P Named](folder string, of []P) error {
	for _, one := range of {
		name, img := one.File()
		path := filepath.Join(folder, name)
		if err := Save(path, img); err != nil {
			return err
		}
		fmt.Println("wrote", path)
	}
	return nil
}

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
