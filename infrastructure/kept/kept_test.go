package kept

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"remarkablepro-common/infrastructure/picture"
)

const sample = "https://example.com/240.jpg"

var (
	errDown = errors.New("down")
	limits  = picture.Limits{Bytes: 1 << 16, Side: 100}
)

type logLines struct{ lines *[]string }

func (l logLines) Printf(format string, args ...any) {
	*l.lines = append(*l.lines, fmt.Sprintf(format, args...))
}

// fakeFetcher answers each address with its body; a missing one fails.
type fakeFetcher struct {
	bodies map[string][]byte
	asked  *[]string
}

func (f fakeFetcher) Bytes(_ context.Context, link string) ([]byte, error) {
	*f.asked = append(*f.asked, link)
	b, ok := f.bodies[link]
	if !ok {
		return nil, errDown
	}
	return b, nil
}

func encoded(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// A picture is fetched once, then read from the tablet; a kept one that no
// longer reads is fetched again. Pruning removes those not wanted.
func TestAPictureIsFetchedOnceThenKept(t *testing.T) {
	t.Parallel()
	dir := filepath.Join(t.TempDir(), "pictures")
	asked, lines := []string{}, []string{}
	const other = "https://example.com/other.jpg"
	p := New(dir, fakeFetcher{bodies: map[string][]byte{sample: encoded(t), other: encoded(t)}, asked: &asked}, limits, logLines{&lines})
	if p.Has(sample) {
		t.Error("a picture never fetched is said to be kept")
	}
	if err := Prune(dir, nil); err != nil {
		t.Errorf("pruning before any picture: %v", err)
	}
	for range 2 {
		if _, err := p.Picture(context.Background(), sample); err != nil {
			t.Fatal(err)
		}
	}
	if len(asked) != 1 || !p.Has(sample) {
		t.Fatalf("fetched %q, want once", asked)
	}
	if err := os.WriteFile(filepath.Join(dir, Name(sample)), []byte("damaged"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := p.Picture(context.Background(), sample); err != nil || len(asked) != 2 {
		t.Fatalf("a damaged kept picture: %v, fetched %q", err, asked)
	}
	if _, err := p.Picture(context.Background(), other); err != nil {
		t.Fatal(err)
	}
	if err := Prune(dir, map[string]bool{Name(sample): true}); err != nil {
		t.Fatal(err)
	}
	if !p.Has(sample) || p.Has(other) {
		t.Error("pruning kept the wrong picture")
	}
	if len(lines) != 0 {
		t.Fatalf("log %q", lines)
	}
}

// A picture that cannot be fetched, cannot be read or is over the limit is
// refused; one that cannot be kept is still drawn, the failure logged.
func TestAPictureThatCannotBeHadOrKept(t *testing.T) {
	t.Parallel()
	asked, lines := []string{}, []string{}
	f := fakeFetcher{asked: &asked, bodies: map[string][]byte{
		"https://example.com/bad": []byte("not a picture"),
		"https://example.com/big": append(encoded(t), bytes.Repeat([]byte{0}, limits.Bytes)...),
		sample:                    encoded(t),
	}}
	p := New(t.TempDir(), f, limits, logLines{&lines})
	for _, link := range []string{"https://example.com/none", "https://example.com/bad", "https://example.com/big"} {
		if _, err := p.Picture(context.Background(), link); err == nil {
			t.Errorf("%s gave a picture", link)
		}
	}
	if _, err := p.Picture(context.Background(), "https://example.com/big"); !errors.Is(err, picture.ErrTooLarge) {
		t.Errorf("an oversize picture: %v", err)
	}
	beneath := filepath.Join(t.TempDir(), "plain")
	if err := os.WriteFile(beneath, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	unkept := New(beneath, f, limits, logLines{&lines})
	if _, err := unkept.Picture(context.Background(), sample); err != nil {
		t.Fatalf("a picture that cannot be kept was not drawn: %v", err)
	}
	if len(lines) != 1 || !strings.Contains(lines[0], "keeping picture") {
		t.Fatalf("log %q", lines)
	}
}
