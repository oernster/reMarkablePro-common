// Package catalogue words the choice of a news feed: the categories to choose
// from, their names and where the feed in use stands. It depends on the
// shared domain only.
package catalogue

import "remarkablepro-common/domain/news"

// Wording of the feed choice: the title over the categories and the category
// holding the owner's own feeds.
const (
	Title    = "Choose a news feed"
	OwnFeeds = "My feeds"
)

// Categories are the categories to choose from: the owner's own feeds first
// when there are any, then the catalogue. The catalogue is not changed.
func Categories(own []news.Feed, catalogue []news.Category) []news.Category {
	if len(own) == 0 {
		return catalogue
	}
	return append([]news.Category{{Name: OwnFeeds, Feeds: own}}, catalogue...)
}

// CategoryNames are the categories' names, in order.
func CategoryNames(categories []news.Category) []string {
	out := make([]string, len(categories))
	for i, c := range categories {
		out[i] = c.Name
	}
	return out
}

// FeedNames are the feeds' names, in order.
func FeedNames(feeds []news.Feed) []string {
	out := make([]string, len(feeds))
	for i, f := range feeds {
		out[i] = f.Name
	}
	return out
}

// FeedIndex is where the feed in use stands in feeds; -1 when it is not
// there.
func FeedIndex(feeds []news.Feed, inUse news.Feed) int {
	for i, f := range feeds {
		if f.Same(inUse) {
			return i
		}
	}
	return -1
}

// CategoryIndex is the first category holding the feed in use; -1 when none
// does.
func CategoryIndex(categories []news.Category, inUse news.Feed) int {
	for i, c := range categories {
		if FeedIndex(c.Feeds, inUse) >= 0 {
			return i
		}
	}
	return -1
}
