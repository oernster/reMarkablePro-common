package text

import (
	"reflect"
	"strings"
	"testing"
)

// fitsChars fits any line of at most n characters.
func fitsChars(n int) func(string) bool {
	return func(s string) bool { return len([]rune(s)) <= n }
}

func TestFitWordsCutsAtAWordBoundary(t *testing.T) {
	t.Parallel()
	cases := []struct {
		text string
		max  int
		want string
	}{
		{"short", 10, "short"},
		{"one two three four", 10, "one two…"},
		{"one two three four", 4, "one…"},
		{"unbreakable", 4, "…"},
	}
	for _, c := range cases {
		if got := FitWords(c.text, fitsChars(c.max)); got != c.want {
			t.Errorf("FitWords(%q, %d) = %q, want %q", c.text, c.max, got, c.want)
		}
	}
}

func TestWrapWordsFillsLinesThenEllipsises(t *testing.T) {
	t.Parallel()
	cases := []struct {
		text  string
		lines int
		want  string
	}{
		{"", 2, ""},
		{"one two", 2, "one two"},
		{"one two three four five", 2, "one two|three…"},
		{"one two three", 3, "one two|three"},
		{"enormousword next", 2, "enormousword|next"},
		{"one two three", 1, "one two…"},
	}
	for _, c := range cases {
		if got := strings.Join(WrapWords(c.text, fitsChars(9), c.lines), "|"); got != c.want {
			t.Errorf("WrapWords(%q, %d) = %q, want %q", c.text, c.lines, got, c.want)
		}
	}
}

func TestPageLinesWrapsSeparatesAndSplits(t *testing.T) {
	t.Parallel()
	paragraphs := []string{"one two three four", "  ", "five six", "seven"}
	got := PageLines(paragraphs, fitsChars(9), 3)
	want := [][]string{
		{"one two", "three", "four"},
		// The separator would open this page, so it is dropped.
		{"five six", "", "seven"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pages = %q, want %q", got, want)
	}
}

func TestPageLinesKeepsAWordTooLongForALine(t *testing.T) {
	t.Parallel()
	got := PageLines([]string{"enormous a"}, fitsChars(3), 5)
	want := [][]string{{"enormous", "a"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("pages = %q, want %q", got, want)
	}
}

func TestPageLinesAlwaysGivesOnePage(t *testing.T) {
	t.Parallel()
	if got := PageLines(nil, fitsChars(9), 3); !reflect.DeepEqual(got, [][]string{{}}) {
		t.Fatalf("no paragraphs gave %q, want one empty page", got)
	}
	got := PageLines([]string{"a b"}, fitsChars(1), 0)
	if want := [][]string{{"a"}, {"b"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("perPage 0 gave %q, want %q", got, want)
	}
}
