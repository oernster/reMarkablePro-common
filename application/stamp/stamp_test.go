package stamp

import (
	"testing"
	"time"
)

func TestTheUpdateLineReadsInTheOwnersZone(t *testing.T) {
	t.Parallel()
	zone, err := time.LoadLocation("Europe/London")
	if err != nil {
		t.Fatal(err)
	}
	local := func(at time.Time) time.Time { return at.In(zone) }
	// July is British Summer Time, so a time left in UTC would read an hour early.
	if got := Updated(local, time.Date(2026, 7, 1, 6, 15, 0, 0, time.UTC)); got != "Updated 07:15" {
		t.Errorf("update line %q", got)
	}
	if got := Updated(local, time.Time{}); got != NotUpdated {
		t.Errorf("never updated reads %q", got)
	}
}
