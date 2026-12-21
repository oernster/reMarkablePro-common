package feeds

import "remarkablepro-common/domain/news"

// Entry is one feed as a settings file lists it, under the "feeds" key: the
// shape every app reading the owner's own feeds shares.
type Entry struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

// EntryOf is the entry a settings file keeps for a feed.
func EntryOf(f news.Feed) Entry { return Entry{Name: f.Name, URL: f.URL} }

// Feed is the feed an entry names.
func (e Entry) Feed() news.Feed { return news.Feed{Name: e.Name, URL: e.URL} }

// Listed is the feeds a settings file lists, in its order.
func Listed(entries []Entry) []news.Feed {
	out := make([]news.Feed, len(entries))
	for i, e := range entries {
		out[i] = e.Feed()
	}
	return out
}
