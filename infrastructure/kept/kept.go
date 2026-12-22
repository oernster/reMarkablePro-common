// Package kept keeps fetched pictures on the tablet, each as its publisher
// sent it, in one folder, so an app is whole with the network off.
package kept

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"image"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/infrastructure/atomic"
	"remarkablepro-common/infrastructure/picture"
)

const pictureExt = ".pic"

// Name is the file a picture's address is kept under: the address hashed,
// since an address holds characters no file name may.
func Name(link string) string {
	sum := sha256.Sum256([]byte(link))
	return hex.EncodeToString(sum[:]) + pictureExt
}

// Fetcher is where a picture not yet kept comes from: the publisher's server.
type Fetcher interface {
	Bytes(ctx context.Context, link string) ([]byte, error)
}

// Pictures implements story.Pictures over the kept pictures: a kept one is
// read from the tablet, any other fetched, read and kept. A picture that
// cannot be kept is still drawn; the failure is logged.
type Pictures struct {
	dir    string
	fetch  Fetcher
	limits picture.Limits
	log    logging.Logger
}

// New keeps pictures in dir, which is made at the first one; none over limits
// is decoded.
func New(dir string, fetch Fetcher, limits picture.Limits, log logging.Logger) Pictures {
	return Pictures{dir: dir, fetch: fetch, limits: limits, log: log}
}

// Has reports whether the picture at link is kept.
func (p Pictures) Has(link string) bool {
	info, err := os.Stat(filepath.Join(p.dir, Name(link)))
	return err == nil && info.Mode().IsRegular()
}

// Picture is the picture at link, kept or fetched.
func (p Pictures) Picture(ctx context.Context, link string) (image.Image, error) {
	path := filepath.Join(p.dir, Name(link))
	if body, err := p.read(path); err == nil {
		if img, err := p.limits.Decode(body); err == nil {
			return img, nil
		}
	}
	body, err := p.fetch.Bytes(ctx, link)
	if err != nil {
		return nil, err
	}
	img, err := p.limits.Decode(body)
	if err != nil {
		return nil, err
	}
	if err := atomic.Write(path, body); err != nil {
		p.log.Printf("keeping picture %s: %v", link, err)
	}
	return img, nil
}

// read reads a kept picture, no more than the byte limit and one byte, so a
// file grown on disk is refused rather than read whole.
func (p Pictures) read(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return io.ReadAll(io.LimitReader(f, int64(p.limits.Bytes)+1))
}

// Prune removes each picture kept in dir whose Name is not wanted. No folder
// yet is nothing to remove.
func Prune(dir string, wanted map[string]bool) error {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	var failed []error
	for _, e := range entries {
		if !wanted[e.Name()] {
			failed = append(failed, os.Remove(filepath.Join(dir, e.Name())))
		}
	}
	return errors.Join(failed...)
}
