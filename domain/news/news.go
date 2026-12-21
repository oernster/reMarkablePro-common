// Package news holds what every reMarkable Paper Pro news app shares about
// news: headlines, feeds and their catalogue categories, and which links can
// be fetched. It imports the standard library only and never reads the clock,
// files or the network.
package news

import (
	"sort"
	"strings"
	"time"
)

// Headline is one news item.
type Headline struct {
	Title       string
	Description string
	Published   time.Time
	// Link is the story's web page; empty when the feed gave none.
	Link string
}

// NewestFirst returns the headlines sorted newest first, at most limit of
// them; the input is not changed.
func NewestFirst(items []Headline, limit int) []Headline {
	out := append([]Headline(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Published.After(out[j].Published) })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

// webScheme is the only kind of link a story is fetched from.
const webScheme = "https://"

// IsWebLink reports whether a headline's link can be fetched: an https
// address with something after the scheme.
func IsWebLink(link string) bool {
	l := strings.ToLower(strings.TrimSpace(link))
	return strings.HasPrefix(l, webScheme) && len(l) > len(webScheme)
}
