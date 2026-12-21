// Package genicon writes an app's AppLoad launcher icon. Each app's
// cmd/genicon hands Run the drawing, so the icon is drawn by the app's own
// painter (at screens.IconSize) and never drifts from it; build-app.ps1 runs
// it.
package genicon

import (
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
)

// Draw draws the icon.
type Draw func() (image.Image, error)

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
