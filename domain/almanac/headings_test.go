package almanac

import "testing"

// A line in square brackets names a part of a recipe and has no number; any other line is itself.
func TestTheHeadingsOfARecipe(t *testing.T) {
	t.Parallel()
	for line, want := range map[string]string{"[Filling]": "Filling", "[Filling": "", "Filling]": "", "Stir [well].": ""} {
		name, is := Heading(line)
		if is != (want != "") || is && name != want || !is && name != line {
			t.Errorf("%q: %q, %v", line, name, is)
		}
	}
	if n := Numbered([]string{"[Dough]", "Stir.", "[Filling]", "Fold.", "Bake."}); n != 3 {
		t.Errorf("%d steps have a number, not 3", n)
	}
}
