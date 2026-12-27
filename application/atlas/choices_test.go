package atlas

import (
	"strings"
	"testing"
)

// The first few of some options have those that are chosen among them.
func TestFew(t *testing.T) {
	t.Parallel()
	option := func(name string) Option {
		return Option{Name: strings.ToLower(name), On: name == strings.ToUpper(name)}
	}
	for of, want := range map[string]string{"a b c": "a b", "a b C": "a c", "a b C D": "c d", "A B C": "a b", "a": "a", "": ""} {
		var all []Option
		for _, n := range strings.Fields(of) {
			all = append(all, option(n))
		}
		var got []string
		for _, o := range Few(all, 2) {
			got = append(got, o.Name)
		}
		if strings.Join(got, " ") != want {
			t.Errorf("two of %q are %q, not %q", of, got, want)
		}
	}
}
