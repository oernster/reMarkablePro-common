package published

import (
	"errors"
	"strings"
	"testing"

	"remarkablepro-common/domain/version"
)

func TestNoBuildGoesAheadOfThePublishedOne(t *testing.T) {
	t.Parallel()
	list := []App{{"other", "9.0.0"}, {"sample", "1.1.0"}, {"broken", "soon"}}
	for _, c := range []struct {
		id, built string
		is        error
	}{
		{"sample", "1.1.0", nil},
		{"sample", "1.0.9", nil},
		{"sample", "1.1.1", ErrLater},
		{"unlisted", "1.0.0", nil},
		{"unlisted", "", version.ErrNotOne},
		{"broken", "1.0.0", version.ErrNotOne},
	} {
		err := Allow(list, c.id, c.built)
		if !errors.Is(err, c.is) {
			t.Errorf("%s %q: %v, want %v", c.id, c.built, err, c.is)
		}
		if c.is == ErrLater && !(strings.Contains(err.Error(), "1.1.1") && strings.Contains(err.Error(), "1.1.0")) {
			t.Errorf("it names neither version: %v", err)
		}
	}
}
