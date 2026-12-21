package text

import (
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
