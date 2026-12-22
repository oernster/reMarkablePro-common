package article

import (
	"testing"
	"unicode"
)

var (
	own   = Picture{Name: "Crab.jpg", Link: "https://example.com/crab.jpg", Licence: "Public domain"}
	other = Picture{Name: "Pulsar.png", Link: "https://example.com/pulsar.png", Licence: "CC BY 4.0"}
)

// The main picture leads the body when the body does not show it; one that
// states no licence is not shown at all.
func TestTheMainPictureLeadsABodyWithoutIt(t *testing.T) {
	t.Parallel()
	words := Part{Text: "The Crab Nebula is a supernova remnant."}
	a := Article{Main: own, Parts: []Part{{Text: "A heading", Heading: true}, words, {Picture: other}, {Picture: other}}}
	if body := a.Body(); len(body) != 5 || body[0].Picture != own {
		t.Errorf("body %+v", body)
	}
	if p := a.Pictures(); len(p) != 2 || p[0] != own || p[1] != other {
		t.Errorf("pictures %+v", p)
	}
	if a.Opening() != words.Text {
		t.Errorf("opening %q", a.Opening())
	}
	a.Parts = append(a.Parts, Part{Picture: own})
	if body := a.Body(); len(body) != len(a.Parts) {
		t.Error("the main picture shows twice")
	}
	a.Main.Licence = ""
	if body := a.Body(); body[0].Picture.Link != "" {
		t.Error("a picture with no licence leads the body")
	}
	if (Article{}).Opening() != "" {
		t.Error("an article with no words has an opening")
	}
	e := Article{Name: "Crab Nebula", Short: "Supernova remnant", Topic: Topic{Title: "Crab Nebula"}}.Entry()
	if e.Name != "Crab Nebula" || e.Short != "Supernova remnant" || e.Topic.Title != "Crab Nebula" {
		t.Errorf("entry %+v", e)
	}
}

// The first bracketed aside of the first sentence goes, inner
// brackets and all; one in a later sentence stays.
func TestTheFirstAsideIsLeftOut(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"The Crab Nebula (catalogue designations M1, NGC 1952, Taurus A) is a supernova remnant": "The Crab Nebula is a supernova remnant",
		"An astrolabe (Greek: ἀστρολάβος (astrolabos)), is a device.":                            "An astrolabe, is a device.",
		"A quadrant is a tool. It (the tool) measures.":                                          "A quadrant is a tool. It (the tool) measures.",
		"St. brendan (a saint) sailed.":                                                          "St. brendan sailed.",
		"No aside here.":                                                                         "No aside here.",
		"Never closed (as here":                                                                  "Never closed (as here",
		"Ends. ":                                                                                 "Ends. ",
	} {
		if got := WithoutAside(in); got != want {
			t.Errorf("%q gave %q, want %q", in, got, want)
		}
	}
	if got := WithoutAside("Ends. (a)"); got != "Ends." {
		t.Errorf("an aside after a stop alone: %q", got)
	}
}

// Letters the font lacks go in runs, with the brackets and the
// labels they leave empty.
func TestLettersTheFontLacksAreLeftOut(t *testing.T) {
	t.Parallel()
	has := func(r rune) bool { return !unicode.Is(unicode.Han, r) }
	for in, want := range map[string]string{
		"Plain words (kept).":                                "Plain words (kept).",
		"The Terracotta Army (Chinese: 兵马俑) is old.":         "The Terracotta Army is old.",
		"The Great Wall (長城, 万里 長城; lit. 'long wall') runs.": "The Great Wall (lit. 'long wall') runs.",
		"Al-Khwarizmi (الخوارزمي) wrote.":                    "Al-Khwarizmi wrote.",
		"Named 望遠鏡 here (a telescope).":                      "Named here (a telescope).",
		"An open bracket (望 stays":                           "An open bracket ( stays",
		"Two (one) and (望).":                                 "Two (one) and.",
		"A site (Chinese 三星堆 finds).":                        "A site (Chinese finds).",
		"A \uE000 mark":                                      "A mark",
	} {
		if got := Drawable(in, has); got != want {
			t.Errorf("%q gave %q, want %q", in, got, want)
		}
	}
}
