package told

import "testing"

// A page is named by its sort and its ID; an ID alone is of no sort.
func TestWhatARefNames(t *testing.T) {
	t.Parallel()
	for ref, want := range map[Ref][2]string{"thing/moka": {"thing", "moka"}, "moka": {"moka", ""}} {
		if sort, id := ref.Of(); sort != want[0] || id != want[1] {
			t.Errorf("%s is %q of %q", ref, id, sort)
		}
	}
}
