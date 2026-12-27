// Package answers keeps what a server answered in a folder, so that a command
// which makes an app's built-in data asks only for what is new when it runs
// again. Only such commands use it, never an app.
package answers

import (
	"bufio"
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"remarkablepro-common/infrastructure/atomic"
)

// sent starts the first line of what is kept of an answer that sends its reader elsewhere; no
// kind of answer starts so.
const sent = "Location: "

// Kept keeps every good answer to a request in Folder, with where one that is elsewhere now is.
// Deleting the folder asks for everything afresh.
type Kept struct {
	Folder string
	Next   http.RoundTripper
}

// RoundTrip answers req from the folder, else through Next.
func (k Kept) RoundTrip(req *http.Request) (*http.Response, error) {
	sum := sha256.Sum256([]byte(req.URL.String()))
	path := filepath.Join(k.Folder, hex.EncodeToString(sum[:]))
	if kept, err := os.ReadFile(path); err == nil {
		// The first line is the kind of answer, the rest its body.
		r := bufio.NewReader(bytes.NewReader(kept))
		kind, _ := r.ReadString('\n')
		kind = strings.TrimSpace(kind)
		if to, moved := strings.CutPrefix(kind, sent); moved {
			return elsewhere(req, to), nil
		}
		return answer(req, kind, r), nil
	}
	resp, err := k.Next.RoundTrip(req)
	if err != nil {
		return nil, err
	}
	if to := resp.Header.Get("Location"); to != "" && resp.StatusCode >= http.StatusMultipleChoices && resp.StatusCode < http.StatusBadRequest {
		resp.Body.Close()
		if err := atomic.Write(path, []byte(sent+to+"\n")); err != nil {
			return nil, err
		}
		return elsewhere(req, to), nil
	}
	if resp.StatusCode != http.StatusOK {
		return resp, nil
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	kind := resp.Header.Get("Content-Type")
	if err := atomic.Write(path, append([]byte(kind+"\n"), body...)); err != nil {
		return nil, err
	}
	return answer(req, kind, bytes.NewReader(body)), nil
}

func answer(req *http.Request, kind string, body io.Reader) *http.Response {
	return &http.Response{
		StatusCode: http.StatusOK, Status: http.StatusText(http.StatusOK),
		Header: http.Header{"Content-Type": {kind}}, Body: io.NopCloser(body), Request: req,
	}
}

// elsewhere is an answer that sends its reader to an address.
func elsewhere(req *http.Request, to string) *http.Response {
	return &http.Response{
		StatusCode: http.StatusFound, Status: http.StatusText(http.StatusFound),
		Header: http.Header{"Location": {to}}, Body: http.NoBody, Request: req,
	}
}
