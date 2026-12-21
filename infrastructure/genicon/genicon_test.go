package genicon

import (
	"errors"
	"image"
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
