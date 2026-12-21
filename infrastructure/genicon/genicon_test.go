package genicon

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// side is the sample drawing's side.
const side = 8

func square() (image.Image, error) { return image.NewRGBA(image.Rect(0, 0, side, side)), nil }

// The icon is written as drawn, a PNG, to the path given.
func TestTheIconIsWrittenAtItsSize(t *testing.T) {
	t.Parallel()
	path := filepath.Join(t.TempDir(), "icon.png")
	var errOut strings.Builder
	if code := Run([]string{path}, square, &errOut); code != 0 {
		t.Fatalf("exit %d: %s", code, errOut.String())
	}
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil || img.Bounds().Dx() != side || img.Bounds().Dy() != side {
		t.Fatalf("read back %v, %v", img.Bounds(), err)
	}
}

// A wrong command line, a drawing that fails, a path that cannot be written
// and a picture PNG cannot hold each give a failing exit code and a message.
func TestAFailureIsAnExitCodeAndAMessage(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	failing := func() (image.Image, error) { return nil, errors.New("no fonts") }
	empty := func() (image.Image, error) { return image.NewRGBA(image.Rectangle{}), nil }
	cases := map[string]struct {
		args []string
		draw Draw
		code int
	}{
		"no path":        {nil, square, exitUsage},
		"two paths":      {[]string{"a", "b"}, square, exitUsage},
		"drawing fails":  {[]string{filepath.Join(dir, "a.png")}, failing, exitFailed},
		"folder missing": {[]string{filepath.Join(dir, "none", "a.png")}, square, exitFailed},
		"empty picture":  {[]string{filepath.Join(dir, "b.png")}, empty, exitFailed},
	}
	for name, c := range cases {
		var errOut strings.Builder
		if code := Run(c.args, c.draw, &errOut); code != c.code || errOut.Len() == 0 {
			t.Errorf("%s: exit %d, message %q", name, code, errOut.String())
		}
	}
}

// pngOf is a PNG of side n, transparent but for an opaque red middle.
func pngOf(t *testing.T, n int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	for y := n / 4; y < n*3/4; y++ {
		for x := n / 4; x < n*3/4; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 0xff, A: 0xff})
		}
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestFromLogoScalesTheLogoDownKeepingItsTransparency(t *testing.T) {
	t.Parallel()
	const size = 64
	img, err := FromLogo(pngOf(t, size*4), size)()
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != size || b.Dy() != size {
		t.Fatalf("icon is %v, want %d square", b, size)
	}
	if _, _, _, a := img.At(0, 0).RGBA(); a != 0 {
		t.Errorf("corner alpha %d, want transparent", a)
	}
	if r, _, _, a := img.At(size/2, size/2).RGBA(); r != 0xffff || a != 0xffff {
		t.Errorf("middle %d,%d, want opaque red", r, a)
	}
}

func TestFromLogoRefusesASmallLogoOrNotAPNG(t *testing.T) {
	t.Parallel()
	if _, err := FromLogo(pngOf(t, 32), 64)(); err == nil {
		t.Error("a logo smaller than the icon was scaled up")
	}
	if _, err := FromLogo([]byte("not a png"), 64)(); err == nil {
		t.Error("no error for a logo that is not a PNG")
	}
}
