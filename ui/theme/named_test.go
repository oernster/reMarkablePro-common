package theme

import (
	"fmt"
	"testing"
)

// Each hue is the one its name says and so is each grey; a name that is neither is white.
func TestAHueIsTheOneItsNameSays(t *testing.T) {
	t.Parallel()
	greys := []string{"606060", "a0a0a0", "d0d0d0", "ffffff"}
	for name := range named {
		greys = append(greys, name)
	}
	for _, name := range greys {
		if c := Named(name); fmt.Sprintf("%02x%02x%02x", c.R, c.G, c.B) != name || c.A != White.A {
			t.Errorf("%s is %v", name, c)
		}
	}
	for _, name := range []string{"7f7f60", "", "60", "606060ff", "grey"} {
		if Named(name) != White {
			t.Errorf("%q, which is no hue, has one", name)
		}
	}
}
