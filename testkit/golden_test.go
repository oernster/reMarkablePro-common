package testkit

import (
	"fmt"
	"image"
	"image/color"
	"os"
	"path/filepath"
	"testing"
)

// recorder is a T that keeps what a check reported.
type recorder struct{ fatal, errs []string }

func (r *recorder) Helper() {}
func (r *recorder) Fatalf(format string, args ...any) {
	r.fatal = append(r.fatal, fmt.Sprintf(format, args...))
}
func (r *recorder) Errorf(format string, args ...any) {
	r.errs = append(r.errs, fmt.Sprintf(format, args...))
}

func frame(w, h int, c color.Color) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for i := range img.Pix {
		img.Pix[i] = 0xff
	}
	img.Set(1, 1, c)
	return img
}

// The test runs in a folder of its own, so testdata is a fresh one.
func inTemp(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
}

// A frame written with -update then checked passes; a pixel changed beyond
// the rounding, a frame of another size and a missing golden each fail, the
// first naming how many pixels differ.
func TestAGoldenCatchesAChangedFrame(t *testing.T) {
	inTemp(t)
	white := color.RGBA{0xff, 0xff, 0xff, 0xff}
	*Update = true
	Golden(t, "frame", frame(4, 3, white))
	*Update = false
	t.Cleanup(func() { *Update = false })

	var same recorder
	Golden(&same, "frame", frame(4, 3, color.RGBA{0xfe, 0xff, 0xff, 0xff}))
	if len(same.fatal)+len(same.errs) != 0 {
		t.Errorf("a pixel within the rounding failed: %v %v", same.fatal, same.errs)
	}
	var changed recorder
	Golden(&changed, "frame", frame(4, 3, color.RGBA{0, 0, 0, 0xff}))
	if len(changed.errs) != 1 {
		t.Errorf("a changed pixel was not reported: %v", changed.errs)
	}
	var resized recorder
	Golden(&resized, "frame", frame(5, 3, white))
	var missing recorder
	Golden(&missing, "absent", frame(4, 3, white))
	if len(resized.fatal) != 1 || len(missing.fatal) != 1 {
		t.Errorf("another size or a missing golden passed: %v %v", resized.fatal, missing.fatal)
	}
}

// A golden that is not a PNG fails; so does one that cannot be written.
func TestAGoldenThatCannotBeReadOrWrittenFails(t *testing.T) {
	inTemp(t)
	if err := os.MkdirAll(GoldenDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(GoldenDir, "bad.png"), []byte("not a picture"), 0o644); err != nil {
		t.Fatal(err)
	}
	var bad recorder
	Golden(&bad, "bad", frame(2, 2, color.Black))
	if err := os.WriteFile("blocker", nil, 0o644); err != nil {
		t.Fatal(err)
	}
	*Update = true
	t.Cleanup(func() { *Update = false })
	var unwritable recorder
	Golden(&unwritable, filepath.Join("..", "blocker", "x"), frame(2, 2, color.Black))
	if len(bad.fatal) != 1 || len(unwritable.fatal) != 1 {
		t.Errorf("a broken golden or an unwritable one passed: %v %v", bad.fatal, unwritable.fatal)
	}
}
