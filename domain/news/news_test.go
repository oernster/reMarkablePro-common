package news

import (
	"strings"
	"testing"
	"time"
)

func TestCheckFeedsHoldsTheLeastAndTheMost(t *testing.T) {
	t.Parallel()
	one := []Feed{{"A", "https://example.com/a"}}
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
	good := Feed{"A", "https://example.com/a"}
	cases := []struct {
		feeds []Feed
		says  string
	}{
		{[]Feed{{" ", good.URL}}, "no name"},
		{[]Feed{{strings.Repeat("x", MaxFeedNameLength+1), good.URL}}, "longer than"},
		{[]Feed{{"A", "http://example.com/a"}}, "https address"},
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
