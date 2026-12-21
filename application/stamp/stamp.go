// Package stamp holds the formats every screen writes a date or a time in,
// so a date reads the same on every app's page.
package stamp

// Time formats, in Go's reference-time notation.
const (
	Date  = "Monday 2 January 2006"
	Clock = "15:04"
	// Published dates a story: its time, then its day.
	Published = Clock + ", " + Date
)
