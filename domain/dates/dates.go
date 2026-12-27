// Package dates is a day as a journal has it, with no time or zone. It reads no
// clock.
package dates

import "time"

// Date is a day with no time or zone. Apps keep dates in their files, so its
// names stay as they are.
type Date struct {
	Year  int
	Month time.Month
	Day   int
}

// Of is the day of t where t's clock stands.
func Of(t time.Time) Date {
	y, m, d := t.Date()
	return Date{y, m, d}
}

func (d Date) time() time.Time { return time.Date(d.Year, d.Month, d.Day, 0, 0, 0, 0, time.UTC) }

// Format writes d in a layout of the time package.
func (d Date) Format(layout string) string { return d.time().Format(layout) }

// Compare is below 0 when d comes before o, above it when after.
func (d Date) Compare(o Date) int { return d.time().Compare(o.time()) }

// After reports whether d comes after o.
func (d Date) After(o Date) bool { return d.Compare(o) > 0 }

// Since is how many days d comes after o; below 0 for before.
func (d Date) Since(o Date) int {
	const day = 24 * 60 * 60
	return int((d.time().Unix() - o.time().Unix()) / day)
}

// AddDays is the day n days after d.
func (d Date) AddDays(n int) Date { return Of(d.time().AddDate(0, 0, n)) }

// AddMonths is d n months on, the last day of a month too short for it.
func (d Date) AddMonths(n int) Date {
	first := Date{d.Year, d.Month, 1}.time().AddDate(0, n, 0)
	last := first.AddDate(0, 1, -1).Day()
	return Date{first.Year(), first.Month(), min(d.Day, last)}
}
