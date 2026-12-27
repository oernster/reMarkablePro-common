// Package notebooks keeps handwritten pages, those of each thing written about
// in a file of their own under a name the app gives.
package notebooks

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/domain/ink"
	"remarkablepro-common/infrastructure/statefile"
	"remarkablepro-common/infrastructure/strokes"
)

const (
	extension = ".json"
	// format versions the files.
	format = 1
)

// ErrDamaged refuses a file that holds no notebook there could be.
var ErrDamaged = errors.New("not a notebook")

// Folder keeps notebooks in a folder, made with the first of them.
type Folder struct {
	path string
	log  logging.Logger
}

// In keeps them at path.
func In(path string, log logging.Logger) Folder { return Folder{path, log} }

func (f Folder) at(name string) string { return filepath.Join(f.path, name+extension) }

func (f Folder) file(name string) statefile.File[book] {
	return statefile.New[book](f.at(name), format)
}

// Read answers the notebook kept, one of no pages when there is none. A file
// that cannot be read is moved aside.
func (f Folder) Read(name string) (ink.Book, error) {
	b, err := f.file(name).Read()
	return ink.Book(b), err
}

// Write keeps b.
func (f Folder) Write(name string, b ink.Book) error { return f.file(name).Write(book(b)) }

// Remove deletes a notebook if there is one.
func (f Folder) Remove(name string) error {
	if err := os.Remove(f.at(name)); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// Names are those files are kept under, one set aside included. A name may have the sort of
// its thing before a slash, which is a folder of its own.
func (f Folder) Names() []string { return f.under("") }

func (f Folder) under(sort string) (names []string) {
	files, err := os.ReadDir(filepath.Join(f.path, sort))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		f.log.Printf("the notebooks: %v", err)
	}
	for _, file := range files {
		if file.IsDir() {
			names = append(names, f.under(sort+file.Name()+"/")...)
			continue
		}
		name, _, _ := strings.Cut(file.Name(), ".")
		names = append(names, sort+name)
	}
	return names
}

// The notebook as its file has it.
type (
	book ink.Book

	wireBook struct {
		At    int
		Pages []wirePage
	}
	wirePage struct {
		Paper  ink.Paper
		On     int
		Layers []wireLayer
	}
	wireLayer struct {
		Hidden  bool `json:",omitempty"`
		Strokes strokes.Strokes
	}
)

// MarshalJSON writes a notebook.
func (b book) MarshalJSON() ([]byte, error) {
	w := wireBook{At: b.At}
	for _, p := range b.Pages {
		page := wirePage{Paper: p.Paper, On: p.On}
		for _, l := range p.Layers {
			page.Layers = append(page.Layers, wireLayer{l.Hidden, l.Strokes})
		}
		w.Pages = append(w.Pages, page)
	}
	return json.Marshal(w)
}

// UnmarshalJSON reads a notebook, refusing one that could not have been
// written.
func (b *book) UnmarshalJSON(raw []byte) error {
	var w wireBook
	if err := json.Unmarshal(raw, &w); err != nil {
		return err
	}
	if !strokes.Within(w.At, len(w.Pages)) {
		return ErrDamaged
	}
	*b = book{At: w.At}
	for _, p := range w.Pages {
		if !strokes.Within(p.Paper, ink.Papers) || !strokes.Within(p.On, len(p.Layers)) || len(p.Layers) > ink.MostLayers {
			return ErrDamaged
		}
		page := ink.Page{Paper: p.Paper, On: p.On}
		for _, l := range p.Layers {
			page.Layers = append(page.Layers, ink.Layer{Hidden: l.Hidden, Strokes: l.Strokes})
		}
		b.Pages = append(b.Pages, page)
	}
	return nil
}
