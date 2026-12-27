// Package clock is the tablet's own clock.
package clock

import (
	"time"

	"remarkablepro-common/domain/dates"
)

// Today is the day by it.
func Today() dates.Date { return dates.Of(time.Now()) }
