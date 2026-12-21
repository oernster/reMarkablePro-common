package feeds

import (
	"testing"

	"remarkablepro-common/domain/news"
)

// "My feeds" takes one place on the category list ahead of the catalogue.
const ownCategory = 1

func TestCatalogueFitsTheScreensAndEveryFeedIsUsable(t *testing.T) {
	t.Parallel()
	if len(Catalogue)+ownCategory > news.MaxDenseChoices {
		t.Fatalf("%d categories and My feeds do not fit a list of %d", len(Catalogue), news.MaxDenseChoices)
	}
	names := map[string]bool{}
	for _, c := range Catalogue {
		if c.Name == "" || names[c.Name] {
			t.Errorf("category %q is unnamed or repeated", c.Name)
		}
		names[c.Name] = true
		if err := news.CheckFeeds(c.Feeds, 1); err != nil {
			t.Errorf("%s: %v", c.Name, err)
		}
	}
	if DefaultFeed.URL != BBCTopStoriesURL {
		t.Errorf("the default feed is %+v", DefaultFeed)
	}
}

// The newspaper's sources screen lists each publisher once, then My feeds, on
// one dense list screen; a publisher past it could not be turned on or off.
func TestThePublishersAndMyFeedsFitOneListScreen(t *testing.T) {
	t.Parallel()
	publishers := map[string]bool{}
	for _, c := range Catalogue {
		for _, f := range c.Feeds {
			if f.Publisher == "" {
				t.Errorf("feed %q names no publisher", f.Name)
			}
			publishers[f.Publisher] = true
		}
	}
	if len(publishers)+ownCategory > news.MaxDenseChoices {
		t.Fatalf("%d publishers and My feeds do not fit a list of %d", len(publishers), news.MaxDenseChoices)
	}
}
