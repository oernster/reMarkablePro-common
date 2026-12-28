package testkit

import (
	"image"
	"strings"
	"testing"
)

// Goldens compares each picture with the golden of its name, side by side.
func Goldens[P interface{ File() (string, image.Image) }](t *testing.T, of []P) {
	t.Helper()
	for _, one := range of {
		name, img := one.File()
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			Golden(t, strings.TrimSuffix(name, ".png"), img)
		})
	}
}
