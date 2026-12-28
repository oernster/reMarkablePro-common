package keyed

import "testing"

type thing struct{ id string }

func idOf(t *thing) string { return t.id }

// Each is found by its ID and knows its place; one that is not there is none.
func TestFinding(t *testing.T) {
	t.Parallel()
	l := New([]thing{{"a"}, {"b"}, {"c"}}, idOf)
	if got := l.One("b"); got == nil || got != &l.All()[1] || l.Place("b") != 1 {
		t.Errorf("found %v at %d", got, l.Place("b"))
	}
	if got := l.ID(&l.All()[2]); got != "c" {
		t.Errorf("the third is %q", got)
	}
	if got := l.One("d"); got != nil || l.Place("d") != -1 {
		t.Errorf("found %v, which is not there", got)
	}
}

// Those that something holds of come in their order, each the list's own.
func TestThoseThat(t *testing.T) {
	t.Parallel()
	l := New([]thing{{"a"}, {"b"}, {"c"}}, idOf)
	if got := l.Where(func(t *thing) bool { return t.id != "b" }); len(got) != 2 || got[0] != &l.All()[0] || got[1] != &l.All()[2] {
		t.Errorf("found %v", got)
	}
}

// The one beside another goes round at both ends, however far.
func TestTheOneBeside(t *testing.T) {
	t.Parallel()
	l := New([]thing{{"a"}, {"b"}, {"c"}}, idOf)
	for _, c := range []struct {
		from string
		n    int
		want string
	}{{"a", 1, "b"}, {"c", 1, "a"}, {"a", -1, "c"}, {"b", -7, "a"}, {"none", 1, "a"}} {
		if got := l.Beside(c.from, c.n); got != c.want {
			t.Errorf("%d from %s is %s, not %s", c.n, c.from, got, c.want)
		}
	}
	if got := New(nil, idOf).Beside("a", 1); got != "" {
		t.Errorf("an empty list has %q", got)
	}
}
