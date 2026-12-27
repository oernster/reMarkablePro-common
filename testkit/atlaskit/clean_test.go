package atlaskit

import (
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/domain/cited"
)

// wiki is a source with all it needs; shot a photograph but for its sum and its copy.
var (
	wiki = cited.Source{Name: cited.FromWiki + "Pen", Address: "https://en.wikipedia.org/w/index.php?oldid=1", Licence: "CC BY-SA 4.0", Revision: 1}
	shot = cited.Picture{File: "A pen", Address: "https://example.com/a", Maker: "Somebody", Licence: "CC0", LicenceAddress: "https://creativecommons.org/publicdomain/zero/1.0/"}
)

// Each fault is found where it is planted.
func TestAScrapIsFound(t *testing.T) {
	t.Parallel()
	good := cited.Words{Sentences: []string{`It writes "well" (they say).`}, From: wiki}
	if wrong := Faults(good); len(wrong) > 0 {
		t.Fatalf("a good sentence has %q", wrong)
	}
	for bad, what := range map[string]string{
		"It is old\u2014very old.": "a long dash", "It is old.[4]": "a mark of a note", "It is <i>old</i>.": "markup", "See www.example.com.": "an address", "Write to a@example.com.": "an address",
		"It is old .": "a gap", "It is old,; dry.": "marks in a heap", "It is made of": "no end", "It is currently on display.": "a place on a wall",
		`It is "old.`: "half of a pair", "It is (old.": "half of a pair",
	} {
		if wrong := Faults(cited.Words{Sentences: []string{bad}, From: wiki}); !slices.Contains(wrong, what) {
			t.Errorf("%q has %q", bad, wrong)
		}
	}
	for what, w := range map[string]cited.Words{
		"no sentence": {From: wiki},
		"no source":   {Sentences: good.Sentences, From: cited.Source{Name: wiki.Name, Address: wiki.Address, Licence: wiki.Licence}},
	} {
		if wrong := Faults(w); !slices.Contains(wrong, what) {
			t.Errorf("words with %s have %q", what, wrong)
		}
	}
	whole := shot
	whole.Maker = "Somebody (www.example.net)"
	whole.Sum, whole.Copy = strings.Repeat("a", 64), "https://example.com/a.jpg"
	if wrong := Unfit(whole); len(wrong) > 0 {
		t.Fatalf("a good photograph lacks %q", wrong)
	}
	whole.Copy = "https://example.com/service?id=a"
	if wrong := Unfit(whole); len(wrong) > 0 {
		t.Fatalf("a museum's photograph lacks %q", wrong)
	}
	tracked := whole
	tracked.Copy = "https://upload.wikimedia.org/a.jpg?from=b"
	if wrong := Unfit(tracked); !slices.Contains(wrong, "where it is") {
		t.Errorf("a copy with more than its place lacks %q", wrong)
	}
	for what, plant := range map[string]func(*cited.Picture){
		"its maker":   func(p *cited.Picture) { p.Maker = "Somebody (talk) 10:00" },
		"its licence": func(p *cited.Picture) { p.Licence = "CC BY-NC 4.0" },
		"where it is": func(p *cited.Picture) { p.Sum = "" },
	} {
		bad := whole
		plant(&bad)
		if wrong := Unfit(bad); !slices.Contains(wrong, what) {
			t.Errorf("a photograph without %s lacks %q", what, wrong)
		}
	}
}

// A name or a date is held to what holds for a few words alone: it has no end to miss.
func TestAnUntidyNameIsFound(t *testing.T) {
	t.Parallel()
	for s, want := range map[string]bool{"Watch, about 1700": false, "Watch , about 1700": true, "Watch,; gold": true, "Watch &amp; key": true, " Watch": true} {
		if Untidy(s) != want {
			t.Errorf("%q is untidy: %v", s, !want)
		}
	}
}
