// Package picture fetches a picture over HTTP and decodes it. It reads JPEG
// and PNG, the two formats every picture measured on BBC and New Scientist
// article pages came in, plus WebP, the only format NPR's pages offer
// (measured 2026-12-21).
package picture

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg" // registers the JPEG decoder
	_ "image/png"  // registers the PNG decoder
	"io"
	"net/http"

	_ "golang.org/x/image/webp" // registers the WebP decoder
)

// Limits on what a picture may ask for, checked before it is decoded. The
// largest measured was a 3840 by 2160 JPEG of 666,380 bytes; the reader
// fetches the 976 px wide copies, far smaller.
const (
	MaxBytes = 8 << 20
	// MaxSide bounds each side of a picture.
	MaxSide = 4096
)

// ErrTooLarge refuses a picture over MaxBytes or with a side over MaxSide.
var ErrTooLarge = errors.New("picture too large")

// Fetcher implements story.Pictures over HTTP.
type Fetcher struct{ client *http.Client }

// New builds the fetcher.
func New(client *http.Client) Fetcher { return Fetcher{client: client} }

// Picture fetches the picture at link and decodes it.
func (f Fetcher) Picture(ctx context.Context, link string) (image.Image, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, MaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > MaxBytes {
		return nil, fmt.Errorf("%w: over %d bytes", ErrTooLarge, MaxBytes)
	}
	return Decode(body)
}

// Decode reads a JPEG, PNG or WebP, refusing one whose stated size has a side
// over MaxSide before any pixel is set aside for it.
func Decode(body []byte) (image.Image, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if cfg.Width > MaxSide || cfg.Height > MaxSide {
		return nil, fmt.Errorf("%w: %d by %d", ErrTooLarge, cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(body))
	return img, err
}
