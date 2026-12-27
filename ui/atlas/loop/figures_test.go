package loop_test

import (
	"context"
	"testing"

	"remarkablepro-common/application/story"
	"remarkablepro-common/domain/surface"
	"remarkablepro-common/testkit/atlaskit/small"
	"remarkablepro-common/ui/atlas"
	"remarkablepro-common/ui/atlas/loop"
	"remarkablepro-common/ui/screens"
)

// asking are pages that show something of their own over About these figures.
type asking struct{ *pages }

func (a asking) Figures(ctx context.Context, s screens.Session, v story.View) int {
	if chose, _ := s.Licence(ctx, story.View{Title: "Asked first"}, nil, nil); chose != screens.Back {
		return chose
	}
	chose, _ := s.Licence(ctx, v, nil, nil)
	return chose
}

// An app may show something of its own over About these figures, come to from the menu or from a
// page; Back goes to where they were asked for.
func TestAnAppsOwnFigures(t *testing.T) {
	t.Parallel()
	r := runs(t, small.Open(), func(p *pages) loop.Pages { return asking{p} })
	r.Does(planet, 2)
	r.Sees("page Planets 2")
	at := atlas.For(surface.Portrait)
	r.Menu(atlas.MenuFigures)
	r.Sees("licence Asked first")
	r.Screen.TapIn(at.StoryBack)
	r.Sees("licence About these figures")
	r.Screen.TapIn(at.StoryBack)
	r.Sees("menu")
	r.Screen.TapIn(at.Menu[atlas.MenuBack])
	r.Sees("page Planets 2")
	r.Does(atlas.Behind, 0)
	r.Sees("licence Asked first")
	r.Screen.TapIn(at.StoryBack)
	r.Sees("licence About these figures")
	r.Screen.TapIn(at.StoryBack)
	r.Sees("page Planets 2")
}
