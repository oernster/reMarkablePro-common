package news

import (
	"strings"
	"testing"
	"time"
)

func TestCheckFeedsHoldsTheLeastAndTheMost(t *testing.T) {
	t.Parallel()
	one := []Feed{{Name: "A", URL: "https://example.com/a"}}
	if err := CheckFeeds(one, 1); err != nil {
		t.Errorf("one feed with a least of one: %v", err)
	}
	if err := CheckFeeds(nil, 1); err == nil {
		t.Error("no feeds passed a least of one")
	}
	if err := CheckFeeds(nil, 0); err != nil {
		t.Errorf("no feeds with a least of none: %v", err)
	}
	many := make([]Feed, MaxChoices+1)
	if err := CheckFeeds(many, 0); err == nil {
		t.Error("more feeds than a list shows passed")
	}
}

func TestCheckFeedsNamesWhatIsWrong(t *testing.T) {
	t.Parallel()
	good := Feed{Name: "A", URL: "https://example.com/a"}
	cases := []struct {
		feeds []Feed
		says  string
	}{
		{[]Feed{{Name: " ", URL: good.URL}}, "no name"},
		{[]Feed{{Name: strings.Repeat("x", MaxFeedNameLength+1), URL: good.URL}}, "longer than"},
		{[]Feed{{Name: "A", URL: "http://example.com/a"}}, "https address"},
		{[]Feed{good, good}, "used twice"},
	}
	for _, c := range cases {
		err := CheckFeeds(c.feeds, 0)
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("CheckFeeds(%v) = %v, want it to say %q", c.feeds, err, c.says)
		}
	}
}

func TestNewestFirstSortsAndLimitsWithoutChangingInput(t *testing.T) {
	t.Parallel()
	base := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	in := []Headline{{Title: "old", Published: base}, {Title: "new", Published: base.Add(time.Hour)}, {Title: "mid", Published: base.Add(time.Minute)}}
	got := NewestFirst(in, 2)
	if len(got) != 2 || got[0].Title != "new" || got[1].Title != "mid" {
		t.Errorf("got %+v", got)
	}
	if in[0].Title != "old" {
		t.Error("input was reordered")
	}
	if len(NewestFirst(in, 5)) != 3 {
		t.Error("limit above length must keep everything")
	}
}

func TestIsWebLink(t *testing.T) {
	t.Parallel()
	cases := map[string]bool{
		"https://example.com/a":   true,
		" HTTPS://example.com/a ": true,
		"http://example.com/a":    false,
		"https://":                false,
		"":                        false,
		"ftp://example.com":       false,
	}
	for link, want := range cases {
		if got := IsWebLink(link); got != want {
			t.Errorf("IsWebLink(%q) = %v, want %v", link, got, want)
		}
	}
}

// A choice is saved by name and address; the publisher is not saved, so it
// never tells two choices apart.
func TestAFeedIsTheSameChoiceByNameAndAddress(t *testing.T) {
	t.Parallel()
	saved := Feed{Name: "A", URL: "https://example.com/a"}
	if !(Feed{Name: "A", URL: saved.URL, Publisher: "P"}).Same(saved) || (Feed{Name: "B", URL: saved.URL}).Same(saved) || (Feed{Name: "A", URL: "https://example.com/b"}).Same(saved) {
		t.Fatal("Same does not follow name and address")
	}
}
