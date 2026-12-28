package atlas_test

import (
	"testing"

	. "remarkablepro-common/application/atlas"
)

func TestAPageAboutNothingAlone(t *testing.T) {
	t.Parallel()
	var bare Bare
	bare.Step(1)
	if of, there := bare.Matter(); there || of != (Thing{}) || bare.Reading() != "" {
		t.Error("it is about something")
	}
}
