package testkit

// Golden compares a drawn frame with a reviewed PNG kept in the test's
// testdata folder, so a change to how a screen looks is seen rather than
// missed. Every app's painter tests call it.

import (
	"bytes"
	"flag"
	"image"
	"image/png"
	"os"
	"path/filepath"
)

// Update, set by running the tests with -update, rewrites the golden images
// after a deliberate change; look at them before keeping them.
var Update = flag.Bool("update", false, "rewrite the golden images")

// GoldenDir is the folder beside a test that holds its golden images.
const GoldenDir = "testdata"

// RoundTrip is the one-step rounding a partly transparent pixel picks up on
// its way through PNG's un-premultiplied storage (measured on the dashboard:
// its icon showed differences of exactly 1 of 255 and nothing more).
const RoundTrip = 1

// T is what Golden needs of a test: testing.TB satisfies it.
type T interface {
	Helper()
	Fatalf(format string, args ...any)
	Errorf(format string, args ...any)
}

// Golden compares img with GoldenDir/<name>.png pixel by pixel, at the 8 bits a
// channel holds in the file. With Update set it writes the file instead.
func Golden(t T, name string, img *image.RGBA) {
	t.Helper()
	path := filepath.Join(GoldenDir, name+".png")
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encoding %s: %v", name, err)
		return
	}
	if *Update {
		if err := write(path, buf.Bytes()); err != nil {
			t.Fatalf("writing %s: %v", path, err)
		}
		return
	}
	want, err := read(path)
	if err != nil {
		t.Fatalf("golden %s: %v; run with -update and inspect it", path, err)
		return
	}
	if want.Bounds() != img.Bounds() {
		t.Fatalf("%s: size %v, want %v", name, img.Bounds(), want.Bounds())
		return
	}
	if diff, worst := Differ(img, want); diff > 0 {
		t.Errorf("%s: %d pixels differ from the golden, by up to %d of 255; run with -update and inspect it", name, diff, worst)
	}
}

// Differ counts the pixels of got that differ from want by more than
// RoundTrip in any channel, with the largest difference seen; the two are
// the same size.
func Differ(got, want image.Image) (diff int, worst uint32) {
	b := got.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			r1, g1, b1, a1 := got.At(x, y).RGBA()
			r2, g2, b2, a2 := want.At(x, y).RGBA()
			d := max(absDiff(r1>>8, r2>>8), absDiff(g1>>8, g2>>8), absDiff(b1>>8, b2>>8), absDiff(a1>>8, a2>>8))
			if d > RoundTrip {
				diff++
				worst = max(worst, d)
			}
		}
	}
	return diff, worst
}

func write(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func read(path string) (image.Image, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return png.Decode(f)
}

func absDiff(a, b uint32) uint32 {
	if a > b {
		return a - b
	}
	return b - a
}
