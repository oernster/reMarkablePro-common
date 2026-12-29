// Package atomic writes a file whole or not at all: through a temporary file
// in the same directory, synced, then renamed into place, so a power loss
// never leaves half a file. The directory is synced after that: without it a
// power loss soon afterwards could bring the file before it back.
package atomic

import (
	"os"
	"path/filepath"
	"runtime"
)

const (
	dirMode  = 0o755
	fileMode = 0o644
)

// Write puts data at path, making its directory when there is none.
func Write(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, dirMode); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), fileMode); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return err
	}
	return settle(dir)
}

// settle has a directory's names written out. Windows has no such thing for a
// directory; no app keeps anything there but in tests.
func settle(dir string) error {
	if runtime.GOOS == "windows" {
		return nil
	}
	d, err := os.Open(dir)
	if err != nil {
		return err
	}
	defer d.Close()
	return d.Sync()
}
