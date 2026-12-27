package sources

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

// Asked fetches documents and photographs. Most is the most bytes one may have.
type Asked struct {
	Client *http.Client
	Most   int
}

// Headers of a request: a document that is published in several forms and languages is
// wanted as a page of words in English.
const (
	accept   = "Accept"
	speak    = "Accept-Language"
	pages    = "application/xhtml+xml, text/html;q=0.9, */*;q=0.5"
	language = "eng"
)

// Bytes answers the interface of that name.
func (a Asked) Bytes(ctx context.Context, link string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, link, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set(accept, pages)
	req.Header.Set(speak, language)
	resp, err := a.Client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	// The register of the European Union sends its files with the second.
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusAccepted {
		return nil, fmt.Errorf("%s answered %s", link, resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, int64(a.Most)+1))
	if err == nil && len(body) > a.Most {
		err = fmt.Errorf("%w: %s is over %d bytes", ErrSource, link, a.Most)
	}
	return body, err
}
