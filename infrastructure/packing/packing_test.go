package packing

import (
	"errors"
	"slices"
	"testing"
)

const magic = "a test 1\n"

// packed writes with write and packs it.
func packed(t *testing.T, write func(*Writer)) []byte {
	t.Helper()
	var w Writer
	write(&w)
	out, err := w.Packed(magic)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestWhatIsWrittenIsRead(t *testing.T) {
	t.Parallel()
	r, err := Open(packed(t, func(w *Writer) {
		w.Count(300)
		w.Signed(-7)
		w.Text("Đại Việt")
		w.Text("")
		w.List([]int{5, 2, 9})
	}), magic)
	if err != nil {
		t.Fatal(err)
	}
	if n, s, name, none, l := r.Count(300), r.Signed(), r.Text(), r.Text(), r.List(10); n != 300 || s != -7 || name != "Đại Việt" || none != "" || !slices.Equal(l, []int{5, 2, 9}) {
		t.Errorf("read %d, %d, %q, %q, %v", n, s, name, none, l)
	}
	if err := r.Done(); err != nil {
		t.Error(err)
	}
}

// A file cut short, one that counts more than it holds and one that is
// something else are refused; nothing past the first failure is believed.
func TestADamagedFileIsRefused(t *testing.T) {
	t.Parallel()
	for name, file := range map[string][]byte{"nothing": nil, "something else": []byte("PNG"), "not compressed": []byte(magic + "x")} {
		if _, err := Open(file, magic); !errors.Is(err, ErrFormat) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, c := range map[string]struct {
		write func(*Writer)
		read  func(*Reader)
	}{
		"a count too large":     {func(w *Writer) { w.Count(1 << 40) }, func(r *Reader) { r.Count(r.Left()) }},
		"a text cut short":      {func(w *Writer) { w.Count(1); w.Count(0) }, func(r *Reader) { r.Text(); r.Signed(); r.Text() }},
		"a reference too large": {func(w *Writer) { w.List([]int{4}) }, func(r *Reader) { r.List(4) }},
		"a reference below 0":   {func(w *Writer) { w.List([]int{-1}) }, func(r *Reader) { r.List(4) }},
		"a byte left over":      {func(w *Writer) { w.Count(1) }, func(*Reader) {}},
	} {
		r, err := Open(packed(t, c.write), magic)
		if err != nil {
			t.Fatal(err)
		}
		if c.read(r); !errors.Is(r.Done(), ErrFormat) {
			t.Errorf("%s: %v", name, r.Done())
		}
	}
}
