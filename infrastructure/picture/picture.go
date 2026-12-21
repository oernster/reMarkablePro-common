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

// ErrTooLarge refuses a picture over its byte limit or with a side over its
// side limit.
var ErrTooLarge = errors.New("picture too large")

// Limits are what a picture may ask for: its bytes and each side in pixels.
type Limits struct {
	Bytes int
	Side  int
}

// Standard are the limits MaxBytes and MaxSide.
func Standard() Limits { return Limits{Bytes: MaxBytes, Side: MaxSide} }

// Fetcher implements story.Pictures over HTTP.
type Fetcher struct {
	client *http.Client
	limits Limits
}

// New builds the fetcher with the Standard limits.
func New(client *http.Client) Fetcher { return Within(client, Standard()) }

// Within builds the fetcher with limits of an app's own.
func Within(client *http.Client, limits Limits) Fetcher {
	return Fetcher{client: client, limits: limits}
}

// Picture fetches the picture at link and decodes it.
func (f Fetcher) Picture(ctx context.Context, link string) (image.Image, error) {
	body, err := f.Bytes(ctx, link)
	if err != nil {
		return nil, err
	}
	return f.limits.Decode(body)
}

// Bytes fetches the picture at link as sent, refusing one over the byte limit
// before more than the limit and one byte is read.
func (f Fetcher) Bytes(ctx context.Context, link string) ([]byte, error) {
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
	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(f.limits.Bytes)+1))
	if err != nil {
		return nil, err
	}
	if err := f.limits.fits(body); err != nil {
		return nil, err
	}
	return body, nil
}

// Decode reads a JPEG, PNG or WebP within the Standard limits.
func Decode(body []byte) (image.Image, error) { return Standard().Decode(body) }

// Decode reads a JPEG, PNG or WebP, refusing one over the byte limit and one
// whose stated size has a side over the side limit, before any pixel is set
// aside for it.
func (l Limits) Decode(body []byte) (image.Image, error) {
	if err := l.fits(body); err != nil {
		return nil, err
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	if cfg.Width > l.Side || cfg.Height > l.Side {
		return nil, fmt.Errorf("%w: %d by %d", ErrTooLarge, cfg.Width, cfg.Height)
	}
	img, _, err := image.Decode(bytes.NewReader(body))
	return img, err
}

func (l Limits) fits(body []byte) error {
	if len(body) > l.Bytes {
		return fmt.Errorf("%w: over %d bytes", ErrTooLarge, l.Bytes)
	}
	return nil
}
