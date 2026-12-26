// Package news holds what every reMarkable Paper Pro news app shares about
// news: headlines, feeds and their catalogue categories; also which links
// can be fetched. It imports the standard library only and never reads the clock,
// files or the network.
package news

import (
	"slices"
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

// NewestFirst returns the headlines sorted newest first, each story once
// (Told), at most limit of them; the input is not changed.
func NewestFirst(items []Headline, limit int) []Headline {
	sorted := NewestFirstBy(items, func(h Headline) time.Time { return h.Published })
	var told Told
	out := slices.DeleteFunc(sorted, told.Repeats)
	return out[:min(len(out), limit)]
}

// NewestFirstBy returns items sorted newest first by the time at gives each,
// items with the same time keeping their order; the input is not changed.
func NewestFirstBy[T any](items []T, at func(T) time.Time) []T {
	out := append([]T(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return at(out[i]).After(at(out[j])) })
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
