// Package clock is the tablet's own clock.
package clock

import (
	"fmt"
	"time"

	"remarkablepro-common/domain/dates"
)

// Today is the day by it.
func Today() dates.Date { return dates.Of(time.Now()) }

// On is a clock that stands on a day written as 2006-01-02, so that pictures can be drawn as on that day; with
// nothing written it is the tablet's own.
func On(day string) (func() dates.Date, error) {
	if day == "" {
		return Today, nil
	}
	at, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return nil, fmt.Errorf("the day: %w", err)
	}
	return func() dates.Date { return dates.Of(at) }, nil
}
