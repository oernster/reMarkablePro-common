// Package genicon writes an app's AppLoad launcher icon: its logo,
// assets/app-icon.png, scaled to screens.IconSize (FromLogo). Each app's
// cmd/genicon hands Run the drawing; build-app.ps1 runs it.
package genicon

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"

	"golang.org/x/image/draw"
)

// Draw draws the icon.
type Draw func() (image.Image, error)

// FromLogo draws the icon as the PNG logo scaled to a square of side size,
// its transparency kept. Scaling a logo up would blur it, so a logo
// smaller than the icon is refused.
func FromLogo(logo []byte, size int) Draw {
	return func() (image.Image, error) {
		src, err := png.Decode(bytes.NewReader(logo))
		if err != nil {
			return nil, fmt.Errorf("the logo: %w", err)
		}
		if b := src.Bounds(); b.Dx() < size || b.Dy() < size {
			return nil, fmt.Errorf("the logo is %dx%d, smaller than the %d px icon", b.Dx(), b.Dy(), size)
		}
		dst := image.NewNRGBA(image.Rect(0, 0, size, size))
		draw.CatmullRom.Scale(dst, dst.Bounds(), src, src.Bounds(), draw.Src, nil)
		return dst, nil
	}
}

// Exit codes: a wrong command line and a failure to draw or write.
const (
	exitUsage  = 2
	exitFailed = 1
)

// Run writes the icon to the one path in args, the program's arguments after
// its name, answering the exit code; what went wrong goes to errOut.
func Run(args []string, draw Draw, errOut io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(errOut, "usage: genicon <output.png>")
		return exitUsage
	}
	if err := write(args[0], draw); err != nil {
		fmt.Fprintln(errOut, err)
		return exitFailed
	}
	return 0
}

func write(path string, draw Draw) error {
	img, err := draw()
	if err != nil {
		return err
	}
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
