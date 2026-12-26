package letters

import (
	"slices"
	"strings"
	"testing"
)

func TestFold(t *testing.T) {
	t.Parallel()
	for s, want := range map[string]string{
		"Đại Việt": "dai viet", "Slow-worm": "slow worm", " King  Alfred's cakes ": "king alfred s cakes", "7-spot": "7 spot", "Åland": "aland",
	} {
		if got := Fold(s); got != want {
			t.Errorf("%q folds to %q, want %q", s, got, want)
		}
	}
}

// Every marked letter, large or small, is found by plain ones.
func TestEveryMarkedLetterHasAPlainOne(t *testing.T) {
	t.Parallel()
	for s, want := range map[string]string{
		"š Š": "s s", "ž Ž": "z z", "č Č": "c c", "ř Ř": "r r", "ů Ů": "u u", "ğ Ğ": "g g", "ş Ş": "s s", "ı İ": "i i", "æ Æ": "ae ae",
		"œ Œ": "oe oe", "ß ẞ": "ss ss", "ł Ł": "l l", "đ Đ": "d d", "þ Þ": "th th", "ð Ð": "d d", "ħ Ħ": "h h", "ø Ø ǿ": "o o o", "ș ț": "s t",
		"Oštiepok": "ostiepok", "Kaşar": "kasar", "Queijo Serra da Estrela": "queijo serra da estrela", "Olomoucké tvarůžky": "olomoucke tvaruzky",
		"Крем": "крем", "3 Käse": "3 kase",
	} {
		if got := Fold(s); got != want {
			t.Errorf("%q folds to %q, want %q", s, got, want)
		}
	}
	for _, block := range [][2]rune{{0x0100, 0x017F}, {0x1E00, 0x1EFF}} {
		for r := block[0]; r <= block[1]; r++ {
			if got := Fold(string(r)); got == "" || strings.Trim(got, "abcdefghijklmnopqrstuvwxyz") != "" {
				t.Errorf("%q (%U) folds to %q", r, r, got)
			}
		}
	}
}

func TestFind(t *testing.T) {
	t.Parallel()
	names := []string{"red fox", "common frog", "fox moth", "arctic fox"}
	for typed, want := range map[string][]int{
		"fo": {2, 3, 0}, "FÖ": {2, 3, 0}, "ox": nil, "": nil, " ": nil, "common f": {1},
	} {
		if got := Find(names, typed); !slices.Equal(got, want) {
			t.Errorf("%q finds %v, want %v", typed, got, want)
		}
	}
}

func TestEntered(t *testing.T) {
	t.Parallel()
	const most = 3
	for _, c := range []struct {
		text, types string
		deletes     bool
		want        string
	}{
		{"", "a", false, "a"}, {"a", "", false, "a "}, {"ab", "", true, "a"}, {"é", "", true, ""},
		{"", "", true, ""}, {"abc", "d", false, "abc"}, {"abc", "", true, "ab"},
	} {
		if got := Entered(c.text, c.types, c.deletes, most); got != c.want {
			t.Errorf("%+v: got %q", c, got)
		}
	}
}
