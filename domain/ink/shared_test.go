package ink_test

import (
	"testing"

	"remarkablepro-common/domain/ink"
)

func TestWhatTwoBoxesShare(t *testing.T) {
	t.Parallel()
	a := ink.Box{X0: 0, Y0: 0, X1: 10, Y1: 10}
	if got := a.Shared(ink.Box{X0: 5, Y0: -5, X1: 20, Y1: 8}); got != (ink.Box{X0: 5, Y0: 0, X1: 10, Y1: 8}) {
		t.Errorf("shared %+v", got)
	}
	if got := a.Shared(ink.Box{X0: 11, Y0: 0, X1: 20, Y1: 10}); !got.Empty() {
		t.Errorf("apart they share %+v", got)
	}
}
