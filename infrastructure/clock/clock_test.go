package clock

import (
	"testing"
	"time"

	"remarkablepro-common/domain/dates"
)

// The day is that of the moment it is asked, midnight in between allowed for.
func TestToday(t *testing.T) {
	t.Parallel()
	before := dates.Of(time.Now())
	got := Today()
	if after := dates.Of(time.Now()); got != before && got != after {
		t.Errorf("today is %v, not %v", got, after)
	}
}
