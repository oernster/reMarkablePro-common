// Package packing is the one format an app's built-in data is written and read
// in: numbers and words one after another, compressed, behind a first line that
// names what they are. Whatever is read is taken as foreign: a count past what
// the file could hold is refused before room is set aside for it.
package packing

import (
	"bytes"
	"compress/flate"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
)

// ErrFormat is a file that does not hold what its reader expects.
var ErrFormat = errors.New("not in the format this app reads")

// Writer writes numbers and words one after another.
type Writer struct{ body bytes.Buffer }

// Count writes a number that is never negative.
func (w *Writer) Count(n int) { w.body.Write(binary.AppendUvarint(nil, uint64(n))) }

// Signed writes any number.
func (w *Writer) Signed(n int) { w.body.Write(binary.AppendVarint(nil, int64(n))) }

// Text writes words.
func (w *Writer) Text(s string) {
	w.Count(len(s))
	w.body.WriteString(s)
}

// List writes numbers as how far each is from the one before, which packs
// small when they lie near each other.
func (w *Writer) List(ns []int) {
	w.Count(len(ns))
	last := 0
	for _, n := range ns {
		w.Signed(n - last)
		last = n
	}
}

// Packed is all that was written, compressed, behind magic, which names what it
// is and its version.
func (w *Writer) Packed(magic string) ([]byte, error) {
	out := bytes.NewBufferString(magic)
	z, err := flate.NewWriter(out, flate.BestCompression)
	if err != nil {
		return nil, err
	}
	if _, err := z.Write(w.body.Bytes()); err != nil {
		return nil, err
	}
	if err := z.Close(); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}

// Reader reads what a Writer wrote. The first failure stays; everything read
// after it is empty.
type Reader struct {
	rest *bytes.Reader
	err  error
}

// Open reads a file packed behind magic.
func Open(file []byte, magic string) (*Reader, error) {
	rest, ok := bytes.CutPrefix(file, []byte(magic))
	if !ok {
		return nil, ErrFormat
	}
	raw, err := io.ReadAll(flate.NewReader(bytes.NewReader(rest)))
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrFormat, err)
	}
	return &Reader{rest: bytes.NewReader(raw)}, nil
}

// Fail makes err the failure, unless there is one already.
func (r *Reader) Fail(err error) {
	if r.err == nil {
		r.err = fmt.Errorf("%w: %w", ErrFormat, err)
	}
}

// Left is how many bytes are still to be read: more than how many of anything
// can follow.
func (r *Reader) Left() int { return r.rest.Len() }

// Count reads a number of at most limit.
func (r *Reader) Count(limit int) int {
	n, err := binary.ReadUvarint(r.rest)
	if err == nil && n > uint64(limit) {
		err = fmt.Errorf("a count of %d", n)
	}
	if err != nil {
		r.Fail(err)
		return 0
	}
	return int(n)
}

// Signed reads any number.
func (r *Reader) Signed() int {
	n, err := binary.ReadVarint(r.rest)
	if err != nil {
		r.Fail(err)
	}
	return int(n)
}

// Text reads words.
func (r *Reader) Text() string {
	b := make([]byte, r.Count(r.Left()))
	if _, err := io.ReadFull(r.rest, b); err != nil && len(b) > 0 {
		r.Fail(err)
	}
	return string(b)
}

// List reads numbers from 0, each below limit.
func (r *Reader) List(limit int) []int {
	out := make([]int, r.Count(r.Left()))
	last := 0
	for i := range out {
		last += r.Signed()
		if last < 0 || last >= limit {
			r.Fail(fmt.Errorf("a reference to %d of %d", last, limit))
			return nil
		}
		out[i] = last
	}
	return out
}

// Done is the first failure; bytes left over are one too.
func (r *Reader) Done() error {
	if r.err == nil && r.Left() > 0 {
		r.Fail(fmt.Errorf("%d bytes left over", r.Left()))
	}
	return r.err
}
