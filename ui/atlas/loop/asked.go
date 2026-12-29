package loop

import (
	"context"

	words "remarkablepro-common/application/atlas"
)

// find is the search showing, with Wikipedia offered where the app asks it.
func (l *Loop) find() words.Search {
	s := l.a.Desk.Find(l.view.typed)
	if l.a.Asks {
		s = s.Asking(l.fetcher.Says)
	}
	return s
}

// ask opens Wikipedia's article on what the search found nothing for, having it fetched first unless it
// is kept.
func (l *Loop) ask(ctx context.Context) { l.have(ctx, l.find().Ask) }

// wanted is the title of the article that the page or the search showing has asked for.
func (l *Loop) wanted() string {
	switch l.view.kind {
	case onPage:
		return l.a.Desk.Article()
	case onFind:
		return l.find().Ask
	}
	return ""
}
