// Package webjson asks a web service for JSON and decodes its answer, the one
// way the apps' adapters do it: the body capped before it is parsed, the
// status checked, a missing resource told apart from a failure.
package webjson

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

// MaxBody caps an answer before it is parsed; the largest the apps ask for,
// a week's forecast, is about 5 KB.
const MaxBody = 1 << 20

var (
	// ErrNotFound is a 404: the service has no such thing, which a lookup
	// reports as its answer rather than as a fault.
	ErrNotFound = errors.New("not found")
	// ErrMalformed is an answer that is not the JSON asked for.
	ErrMalformed = errors.New("malformed response")
)

// Get asks address for JSON, sending header (which may be nil); it decodes
// the answer into into. Every error names service: a 404 wraps ErrNotFound,
// another status than 200 names it, an answer that does not decode wraps
// ErrMalformed. The answer is read up to MaxBody.
func Get(ctx context.Context, client *http.Client, service, address string, header http.Header, into any) error {
	return GetWithin(ctx, client, service, address, header, MaxBody, into)
}

// GetWithin is Get for a service whose answers run past MaxBody: at most most
// bytes are read.
func GetWithin(ctx context.Context, client *http.Client, service, address string, header http.Header, most int64, into any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, address, nil)
	if err != nil {
		return fmt.Errorf("%s: %w", service, err)
	}
	for k, vs := range header {
		for _, v := range vs {
			req.Header.Add(k, v)
		}
	}
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", service, err)
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusNotFound:
		return fmt.Errorf("%s: %w", service, ErrNotFound)
	default:
		return fmt.Errorf("%s: HTTP %d", service, resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, most)).Decode(into); err != nil {
		return fmt.Errorf("%s: %w: %v", service, ErrMalformed, err)
	}
	return nil
}
