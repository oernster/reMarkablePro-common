package atlas_test

import (
	"strings"
	"testing"

	"remarkablepro-common/application/atlas"
)

// The words of a copy name the app that made it and what it holds.
func TestWhatACopySays(t *testing.T) {
	t.Parallel()
	got := strings.Join(atlas.CopySays("InkThings", "every thing", "Your things stay."), " ")
	want := "It opens in any web browser, with every thing. Fetch it over the cable or your own network, the way InkThings was put on this tablet. InkThings sends it nowhere. Copying again writes the file afresh. Your things stay."
	if got != want {
		t.Errorf("it says %q", got)
	}
}
