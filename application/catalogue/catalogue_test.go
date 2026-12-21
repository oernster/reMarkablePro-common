package catalogue

import (
	"slices"
	"testing"

	"remarkablepro-common/domain/news"
)

var (
	ownFeed   = news.Feed{Name: "Sample News", URL: "https://example.com/news"}
	otherFeed = news.Feed{Name: "Sample Science", URL: "https://example.com/science"}
)

var sampleCatalogue = []news.Category{
	{Name: "Science", Feeds: []news.Feed{otherFeed}},
	{Name: "Sport", Feeds: []news.Feed{{Name: "Sample Sport", URL: "https://example.com/sport"}}},
}

func TestCategoriesPutTheOwnersFeedsFirst(t *testing.T) {
	t.Parallel()
	if got := CategoryNames(Categories(nil, sampleCatalogue)); !slices.Equal(got, []string{"Science", "Sport"}) {
		t.Errorf("no own feeds gave %v", got)
	}
	got := Categories([]news.Feed{ownFeed}, sampleCatalogue)
	if names := CategoryNames(got); !slices.Equal(names, []string{OwnFeeds, "Science", "Sport"}) {
		t.Errorf("own feeds gave %v", names)
	}
	if len(sampleCatalogue) != 2 || sampleCatalogue[0].Name != "Science" {
		t.Error("the catalogue was changed")
	}
	if !slices.Equal(FeedNames(got[0].Feeds), []string{"Sample News"}) {
		t.Errorf("My feeds holds %v", FeedNames(got[0].Feeds))
	}
}

func TestTheFeedInUseIsFoundWhereItIs(t *testing.T) {
	t.Parallel()
	if i := CategoryIndex(sampleCatalogue, otherFeed); i != 0 {
		t.Errorf("category %d", i)
	}
	if i := CategoryIndex(sampleCatalogue, ownFeed); i != -1 {
		t.Errorf("a feed in no category gave %d", i)
	}
	if i := FeedIndex(sampleCatalogue[1].Feeds, sampleCatalogue[1].Feeds[0]); i != 0 {
		t.Errorf("feed %d", i)
	}
	// A choice read back from settings carries no publisher; it is still the
	// catalogue's feed.
	published := []news.Feed{{Name: "Paper", URL: "https://example.com/paper", Publisher: "The Paper"}}
	if i := FeedIndex(published, news.Feed{Name: "Paper", URL: "https://example.com/paper"}); i != 0 {
		t.Errorf("a saved choice was not found: %d", i)
	}
	if i := FeedIndex(published, news.Feed{Name: "Other", URL: "https://example.com/paper"}); i != -1 {
		t.Errorf("a feed of another name was taken for it: %d", i)
	}
}
