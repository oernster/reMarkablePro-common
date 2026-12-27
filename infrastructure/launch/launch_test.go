package launch

import (
	"image"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/domain/ink"
	"remarkablepro-common/infrastructure/qtfb"
	"remarkablepro-common/infrastructure/runtime"
)

// home points every way of finding the user's folders at a folder of the
// test's own.
func home(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "AppData", "LocalAppData"} {
		t.Setenv(name, dir)
	}
	return dir
}

// logged is everything written to logs under dir.
func logged(t *testing.T, dir string) string {
	t.Helper()
	var all strings.Builder
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		raw, err := os.ReadFile(path)
		all.Write(raw)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return all.String()
}

// Started any other way than from AppLoad, the log says so.
func TestWithoutAWindowTheLogSaysWhy(t *testing.T) {
	for key, want := range map[string]string{"": "start the app from AppLoad", "x": "start the app from AppLoad", "7": "opening the screen"} {
		dir := home(t)
		t.Setenv(keyVariable, key)
		if _, ok := Start("sample", "1.2.3\n", image.Pt(2, 3)); ok {
			t.Fatalf("with the key %q the app started", key)
		}
		if got := logged(t, dir); !strings.Contains(got, "sample 1.2.3 starting") || !strings.Contains(got, want) {
			t.Errorf("with the key %q the log says %q", key, got)
		}
	}
}

func TestWithoutFoldersNothingStarts(t *testing.T) {
	for _, name := range []string{"HOME", "XDG_CONFIG_HOME", "XDG_CACHE_HOME", "AppData", "LocalAppData"} {
		t.Setenv(name, "")
	}
	if _, ok := Start("sample", "1", image.Pt(2, 3)); ok {
		t.Error("started with no folders")
	}
}

// The notes are kept beside the settings under the names the apps have always had.
func TestNotebooksAreBesideTheSettings(t *testing.T) {
	dir := t.TempDir()
	log, err := runtime.OpenLog(filepath.Join(dir, "sample.log"))
	if err != nil {
		t.Fatal(err)
	}
	defer log.Close()
	s := Session{Config: dir, Log: log, Screen: &qtfb.Screen{}}
	if err := s.Notebooks().Write("clock/water", ink.NewBook()); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(dir, "notes", "clock", "water.json")); err != nil {
		t.Error(err)
	}
}
