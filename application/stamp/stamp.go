// Package stamp holds the formats every screen writes a date or a time in,
// so a date reads the same on every app's page.
package stamp

import "time"

// Time formats, in Go's reference-time notation.
const (
	Date  = "Monday 2 January 2006"
	Clock = "15:04"
	// Published dates a story: its time, then its day.
	Published = Clock + ", " + Date
)

// The two forms of an app's update line, the dashboard's footer and the
// newspaper's masthead alike; ClockSample is its time at its widest, for a
// painter measuring the room it needs.
const (
	UpdatedPrefix = "Updated "
	NotUpdated    = "No data yet"
	ClockSample   = "00:00"
)

// Updated is the update line for data last fetched at at, its time in the
// owner's zone through local; NotUpdated when at is zero.
func Updated(local func(time.Time) time.Time, at time.Time) string {
	if at.IsZero() {
		return NotUpdated
	}
	return UpdatedPrefix + local(at).Format(Clock)
}
