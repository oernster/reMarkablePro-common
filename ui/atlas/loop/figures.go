package loop

import (
	"context"

	"remarkablepro-common/application/story"
	"remarkablepro-common/ui/screens"
)

// Figured is Pages with something of their own to do as About these figures is opened, such as a
// question over it. Figures shows v by s and answers as Session.Licence does.
type Figured interface {
	Figures(ctx context.Context, s screens.Session, v story.View) int
}

// figures shows About these figures; it answers screens.Back, Timeout or Gone.
func (l *Loop) figures(ctx context.Context) int {
	v := l.a.Desk.Figures()
	if of, own := l.a.Pages.(Figured); own {
		return of.Figures(ctx, l.session(), v)
	}
	chose, _ := l.session().Licence(ctx, v, nil, nil)
	return chose
}
