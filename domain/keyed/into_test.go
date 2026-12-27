package keyed

import (
	"slices"
	"testing"
)

// One goes into the place asked for, after the last or in the stead of the first; none is there
// twice and what was given stays as it was.
func TestInto(t *testing.T) {
	t.Parallel()
	const most = 3
	for _, c := range []struct {
		of    []string
		id    string
		place int
		want  []string
	}{
		{nil, "a", most, []string{"a"}}, {[]string{"a", "b"}, "c", 0, []string{"c", "b"}}, {[]string{"a", "b"}, "c", most, []string{"a", "b", "c"}},
		{[]string{"a", "b", "c"}, "d", most, []string{"b", "c", "d"}}, {[]string{"a", "b"}, "b", 0, []string{"a", "b"}},
	} {
		before := slices.Clone(c.of)
		if got := Into(c.of, c.id, c.place, most); !slices.Equal(got, c.want) || !slices.Equal(c.of, before) {
			t.Errorf("%s into %d of %v is %v", c.id, c.place, before, got)
		}
	}
}
