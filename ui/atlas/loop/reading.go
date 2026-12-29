package loop

import (
	"context"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/ui/reader"
)

// read opens the article about what is showing, having it fetched first unless
// it is kept.
func (l *Loop) read(ctx context.Context) { l.have(ctx, l.a.Desk.Article()) }

// have opens the article titled title, having it fetched first unless it is kept.
func (l *Loop) have(ctx context.Context, title string) {
	if l.t.Stock.Library.Has(title) && l.openArticle(title) {
		return
	}
	l.fetcher.Ask(ctx, title)
}

// tookArticle opens an article fetched if what asked for it is still showing; one that
// could not be had is said there.
func (l *Loop) tookArticle(ctx context.Context, f reader.Fetched) {
	got := l.fetcher.Took(f)
	if got == reader.Faulted {
		l.fault(f.Fault)
		return
	}
	if got == reader.Stale || l.wanted() != f.Title {
		return
	}
	if got == reader.Ready {
		l.openArticle(f.Title)
	}
	l.draw(ctx)
}

// openArticle shows the kept article titled title; false when it cannot be read.
func (l *Loop) openArticle(title string) bool {
	kept, ok := l.t.Stock.Kept(title)
	if ok {
		l.open(onArticle)
		l.article = reader.Article{Title: title, Reading: reading.Word(kept, l.t.Has)}
	}
	return ok
}

// tookPictures keeps a batch's pictures and draws again when one is on the
// page showing.
func (l *Loop) tookPictures(ctx context.Context, b reader.Batch) {
	if !l.pictures.Took(b) {
		return
	}
	if b.Fault != "" {
		l.fault(b.Fault)
		return
	}
	if l.view.kind == onArticle && l.article.Shows(b, l.view.page) {
		l.draw(ctx)
	}
}
