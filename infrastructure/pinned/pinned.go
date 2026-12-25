// Package pinned reads the published files an app's built-in data is made from,
// each only as the version named: one whose SHA-256 is another is refused. Only
// the commands that make the data use it, never an app.
package pinned

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// ErrChanged is a file that is not the version named.
var ErrChanged = errors.New("not the version this data is made from")

// largest is more than any source holds.
const largest = 1 << 28

const zipped = ".zip"

// Source is a file's name, where it is published and its SHA-256. One published
// in a zip archive is taken out of it, the sum being the file's own.
type Source struct{ Name, Address, Sum string }

// Sum is the SHA-256 of body.
func Sum(body []byte) string {
	sum := sha256.Sum256(body)
	return hex.EncodeToString(sum[:])
}

// Check refuses a body that is not the version sum names.
func Check(name, sum string, body []byte) error {
	if got := Sum(body); got != sum {
		return fmt.Errorf("%s: %w: its SHA-256 is %s, want %s", name, ErrChanged, got, sum)
	}
	return nil
}

// Read is the file, from folder when one is named, else downloaded. It is not
// checked: see Check.
func (s Source) Read(ctx context.Context, folder string) ([]byte, error) {
	body, err := s.read(ctx, folder)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", s.Name, err)
	}
	return body, nil
}

func (s Source) read(ctx context.Context, folder string) ([]byte, error) {
	if folder != "" {
		return os.ReadFile(filepath.Join(folder, s.Name))
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.Address, nil)
	if err != nil {
		return nil, err
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, errors.New(resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, largest))
	if err != nil || !strings.HasSuffix(s.Address, zipped) {
		return body, err
	}
	archive, err := zip.NewReader(bytes.NewReader(body), int64(len(body)))
	if err != nil {
		return nil, err
	}
	f, err := archive.Open(s.Name)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, largest))
}
