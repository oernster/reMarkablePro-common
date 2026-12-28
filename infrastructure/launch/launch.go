// Package launch is how an app started by AppLoad gets ready: its folders, its
// log and its window.
package launch

import (
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"remarkablepro-common/infrastructure/marker"
	"remarkablepro-common/infrastructure/notebooks"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/infrastructure/runtime"
)

const (
	// keyVariable names the window AppLoad opened for the app.
	keyVariable = "QTFB_KEY"
	keyBits     = 32
	logExt      = ".log"
	// notesDir is the folder of the handwritten notes, beside the settings.
	notesDir = "notes"
)

// Session is an app ready to run: its folders for settings and for what can be
// fetched again, its log and its window.
type Session struct {
	Config, Cache string
	Log           *runtime.Log
	Screen        *qtfb.Screen
}

// Start readies the app called name, whose window is of size for the whole
// run; qtfb turns each frame to the way the tablet is held. A failure is told
// on standard error or in the log, the only places it can be read while there
// is no window; ok is then false.
func Start(name, version string, size image.Point) (s Session, ok bool) {
	var err error
	if s.Config, s.Cache, err = dirs(name); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return s, false
	}
	if s.Log, err = runtime.OpenLog(filepath.Join(s.Cache, name+logExt)); err != nil {
		fmt.Fprintln(os.Stderr, err)
		return s, false
	}
	if err := s.Log.KeepStderr(); err != nil {
		s.Log.Printf("keeping stderr: %v", err)
	}
	s.Log.Printf("%s %s starting", name, strings.TrimSpace(version))
	if s.Screen, err = window(size, s.Log); err != nil {
		s.Log.Printf("%v", err)
		s.Log.Close()
		return s, false
	}
	return s, true
}

func window(size image.Point, log *runtime.Log) (*qtfb.Screen, error) {
	key, err := strconv.ParseInt(os.Getenv(keyVariable), 10, keyBits)
	if err != nil {
		return nil, fmt.Errorf("%s is missing or not a number (%w); start the app from AppLoad", keyVariable, err)
	}
	screen, err := qtfb.Open(int32(key), size, log)
	if err != nil {
		return nil, fmt.Errorf("opening the screen: %w", err)
	}
	return screen, nil
}

// Notebooks are the app's handwritten notes. An app that keeps them is written in, so the
// pen's own device is connected here: how hard it is pressed and whether its rubber is down.
func (s Session) Notebooks() notebooks.Folder {
	of, _ := s.Written()
	return of
}

// Written are the same with that device, for an app that measures what is written.
func (s Session) Written() (notebooks.Folder, *marker.Marker) {
	m := marker.Open(s.Log)
	s.Screen.Held(m.Nib)
	return notebooks.In(filepath.Join(s.Config, notesDir), s.Log), m
}

// End closes the window and the log.
func (s Session) End() {
	s.Screen.Close()
	s.Log.Printf("stopping")
	s.Log.Close()
}

// dirs are the app's folders under the user's own config and cache homes, so
// no path is fixed in the code.
func dirs(name string) (config, cache string, err error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", "", fmt.Errorf("config folder: %w", err)
	}
	cacheBase, err := os.UserCacheDir()
	if err != nil {
		return "", "", fmt.Errorf("cache folder: %w", err)
	}
	return filepath.Join(base, name), filepath.Join(cacheBase, name), nil
}
