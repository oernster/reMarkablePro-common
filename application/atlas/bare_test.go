package atlas

import "testing"

// A plain page is about nothing alone and leads nowhere.
func TestAPlainPage(t *testing.T) {
	t.Parallel()
	var p Bare
	p.Step(1)
	if of, held := p.Matter(); p.Reading() != "" || held || of != (Thing{}) {
		t.Errorf("it reads %q about %v", p.Reading(), of)
	}
}
