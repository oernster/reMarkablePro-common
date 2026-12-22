package letters

import (
	"slices"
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
