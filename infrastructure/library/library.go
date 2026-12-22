// Package library keeps articles on the tablet, each in a JSON file of its
// own, with an index of their names so a list is shown without reading them
// all. Every file is written whole or not at all.
package library

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/infrastructure/atomic"

	"remarkablepro-common/domain/article"
)

const (
	// Format versions the article files; one of another version is fetched
	// again.
	Format     = 1
	indexFile  = "index.json"
	articleExt = ".article"
)

// ErrFormat refuses an article written in another format.
var ErrFormat = errors.New("article in another format")

// Library implements the application's Library in a folder of its own. It is
// safe for use by several goroutines.
type Library struct {
	dir string
	log logging.Logger

	mu    sync.Mutex
	index map[string]article.Entry
}

type articleFile struct {
	Format  int
	Article article.Article
}

type indexShape struct {
	Format  int
	Entries []article.Entry
}

// Open reads the index of dir, made at the first save. An index that cannot
// be read is made again from the articles.
func Open(dir string, log logging.Logger) *Library {
	l := &Library{dir: dir, log: log, index: map[string]article.Entry{}}
	var f indexShape
	raw, err := os.ReadFile(filepath.Join(dir, indexFile))
	if err == nil {
		err = json.Unmarshal(raw, &f)
	}
	if err == nil && f.Format == Format {
		for _, e := range f.Entries {
			l.index[e.Topic.Title] = e
		}
		return l
	}
	l.scan()
	return l
}

// scan fills the index from the articles themselves; one that cannot be read
// is logged and left out, to be fetched again.
func (l *Library) scan() {
	paths, _ := filepath.Glob(filepath.Join(l.dir, "*"+articleExt))
	for _, p := range paths {
		a, err := read(p)
		if err != nil {
			l.log.Printf("article file %s: %v", filepath.Base(p), err)
			continue
		}
		l.index[a.Topic.Title] = a.Entry()
	}
	if len(l.index) > 0 {
		if err := l.saveIndex(); err != nil {
			l.log.Printf("saving the index: %v", err)
		}
	}
}

func (l *Library) path(title string) string {
	sum := sha256.Sum256([]byte(title))
	return filepath.Join(l.dir, hex.EncodeToString(sum[:])+articleExt)
}

func read(path string) (article.Article, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return article.Article{}, err
	}
	var f articleFile
	if err := json.Unmarshal(raw, &f); err != nil {
		return article.Article{}, err
	}
	if f.Format != Format {
		return article.Article{}, fmt.Errorf("%w: %d, want %d", ErrFormat, f.Format, Format)
	}
	return f.Article, nil
}

// Has reports whether title is kept.
func (l *Library) Has(title string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	_, ok := l.index[title]
	return ok
}

// Load reads the article titled title. One that cannot be read leaves the
// index, so it is fetched again when it is next wanted.
func (l *Library) Load(title string) (article.Article, error) {
	a, err := read(l.path(title))
	if err != nil {
		l.mu.Lock()
		defer l.mu.Unlock()
		delete(l.index, title)
	}
	return a, err
}

// Save keeps a in place of any article of its title.
func (l *Library) Save(a article.Article) error {
	raw, err := json.Marshal(articleFile{Format: Format, Article: a})
	if err != nil {
		return err
	}
	if err := atomic.Write(l.path(a.Topic.Title), raw); err != nil {
		return err
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	l.index[a.Topic.Title] = a.Entry()
	return l.saveIndex()
}

func (l *Library) saveIndex() error {
	f := indexShape{Format: Format, Entries: make([]article.Entry, 0, len(l.index))}
	for _, e := range l.index {
		f.Entries = append(f.Entries, e)
	}
	raw, err := json.Marshal(f)
	if err != nil {
		return err
	}
	return atomic.Write(filepath.Join(l.dir, indexFile), raw)
}

// Entries are every kept article's line, in no order.
func (l *Library) Entries() []article.Entry {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]article.Entry, 0, len(l.index))
	for _, e := range l.index {
		out = append(out, e)
	}
	return out
}
