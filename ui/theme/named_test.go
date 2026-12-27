package theme

import (
	"fmt"
	"testing"
)

// Each hue is the one its name says; a name that is none is white.
func TestAHueIsTheOneItsNameSays(t *testing.T) {
	t.Parallel()
	for name := range named {
		if c := Named(name); fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B) != name {
			t.Errorf("%s is %v", name, c)
		}
	}
	if Named("7f7f7f") != White || Named("") != White {
		t.Error("a name that is no hue has one")
	}
}
