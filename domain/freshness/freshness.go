// Package freshness holds the one rule both apps use to say data has grown
// old: the dashboard marks a panel's edge, the newspaper its masthead's
// update time.
package freshness

import "time"

// StaleAfterCycles is how many refresh intervals data may age before it is
// stale.
const StaleAfterCycles = 2

// Stale reports whether data fetched at fetched is, at now, older than
// StaleAfterCycles intervals. Data never fetched (a zero time) is not stale;
// it is absent.
func Stale(fetched, now time.Time, interval time.Duration) bool {
	return !fetched.IsZero() && now.Sub(fetched) > StaleAfterCycles*interval
}
