package news

import (
	"errors"
	"fmt"
	"strings"
)

// Feed is one news feed: a name to choose it by and its RSS address.
// Publisher names who writes its stories, for credits; empty when not known
// (a feed the owner added), so the feed's own title stands in.
type Feed struct {
	Name      string
	URL       string
	Publisher string
}

// Same reports whether two feeds are the same choice: the same name and
// address, the two things a choice is saved by; the publisher is not saved.
func (f Feed) Same(o Feed) bool { return f.Name == o.Name && f.URL == o.URL }

// Category is a named group of feeds in the catalogue.
type Category struct {
	Name  string
	Feeds []Feed
}

// MaxChoices is how many choices one list screen on the tablet shows, Back
// aside: categories and the feeds of one category alike.
const MaxChoices = 8

// MaxDenseChoices is how many choices one list screen shows when it holds
// more than MaxChoices: smaller buttons, more to a row.
const MaxDenseChoices = 15

// MaxFeedNameLength is the longest name a feed may have, in characters, so it
// fits its button on a list screen.
const MaxFeedNameLength = 40

// Check reports what is wrong with a feed; nil when it can be used.
func (f Feed) Check() error {
	switch {
	case strings.TrimSpace(f.Name) == "":
		return errors.New("a feed has no name")
	case len([]rune(f.Name)) > MaxFeedNameLength:
		return fmt.Errorf("the name %q is longer than %d characters", f.Name, MaxFeedNameLength)
	case !IsWebLink(f.URL):
		return fmt.Errorf("%q must have an https address, got %q", f.Name, f.URL)
	}
	return nil
}

// CheckFeeds reports what is wrong with a list of feeds: fewer than least,
// more than MaxChoices, a feed Check refuses or a name used twice.
func CheckFeeds(feeds []Feed, least int) error {
	if len(feeds) < least || len(feeds) > MaxChoices {
		return fmt.Errorf("must list between %d and %d feeds, got %d", least, MaxChoices, len(feeds))
	}
	seen := map[string]bool{}
	for _, f := range feeds {
		if err := f.Check(); err != nil {
			return err
		}
		if seen[f.Name] {
			return fmt.Errorf("the name %q is used twice", f.Name)
		}
		seen[f.Name] = true
	}
	return nil
}
