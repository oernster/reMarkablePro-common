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

// A clock stands on the day it is given; what is no day is refused.
func TestOn(t *testing.T) {
	t.Parallel()
	still, err := On("2026-02-28")
	if err != nil || still() != (dates.Date{Year: 2026, Month: time.February, Day: 28}) {
		t.Errorf("it stands on another day: %v", err)
	}
	if own, err := On(""); err != nil || own().Compare(Today()) > 0 {
		t.Errorf("with no day it is not the tablet's own: %v", err)
	}
	if _, err := On("yesterday"); err == nil {
		t.Error("yesterday was taken for a day")
	}
}
