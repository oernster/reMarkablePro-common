package credits_test

import (
	"testing"

	. "remarkablepro-common/application/credits"
)

// What one source gives under one licence is credited once; nobody known is said.
func TestShared(t *testing.T) {
	t.Parallel()
	for want, of := range map[string][]Share{
		"": nil,
		"Words, record and photograph: A museum, CC0.":                       {{"words", "A museum", "CC0"}, {"record", "A museum", "CC0"}, {"photograph", "A museum", "CC0"}},
		"Record: A museum, CC0. Photograph: maker not known, public domain.": {{"record", "A museum", "CC0"}, {"photograph", Maker("not known"), "Public domain"}},
		"Record: A museum. Photograph: Somebody Jr.":                         {{"record", "A museum", ""}, {"photograph", Maker("Somebody Jr."), ""}},
	} {
		if got := Shared(of...); got != want {
			t.Errorf("%q, not %q", got, want)
		}
	}
}
