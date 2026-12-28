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

// A word longer than a line is cut into pieces; everything else is as it was.
func TestAWordTooLongForALineIsCut(t *testing.T) {
	t.Parallel()
	fits := func(s string) bool { return len([]rune(s)) <= 4 }
	for in, want := range map[string]string{"a  word": "a  word", "see abcdefghij now": "see abcd efgh ij now", "": ""} {
		if got := BreakWords(in, fits); got != want {
			t.Errorf("%q gave %q, want %q", in, got, want)
		}
	}
	if got := BreakWords("ab", func(string) bool { return false }); got != "a b" {
		t.Errorf("letters too wide gave %q", got)
	}
}

// Words get a capital at their head, whatever their first letter; none stay none.
func TestCapital(t *testing.T) {
	t.Parallel()
	for words, want := range map[string]string{"quill pen": "Quill pen", "écritoire": "Écritoire", "Ink": "Ink", "": ""} {
		if got := Capital(words); got != want {
			t.Errorf("%q is %q, not %q", words, got, want)
		}
	}
}
