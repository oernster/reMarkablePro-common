package freshness

import (
	"testing"
	"time"
)

func TestDataGrowsStaleAfterTwoIntervals(t *testing.T) {
	t.Parallel()
	fetched := time.Date(2026, 12, 21, 9, 0, 0, 0, time.UTC)
	const interval = 30 * time.Minute
	for _, c := range []struct {
		name    string
		fetched time.Time
		now     time.Time
		want    bool
	}{
		{"at two intervals", fetched, fetched.Add(StaleAfterCycles * interval), false},
		{"just past two intervals", fetched, fetched.Add(StaleAfterCycles*interval + time.Second), true},
		{"never fetched", time.Time{}, fetched, false},
	} {
		if got := Stale(c.fetched, c.now, interval); got != c.want {
			t.Errorf("%s: stale %v, want %v", c.name, got, c.want)
		}
	}
}
