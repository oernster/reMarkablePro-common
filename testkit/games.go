package testkit

import "remarkablepro-common/application/gamebook/sample"

// What an app keeps, held in memory, with a clock that a test moves.
type (
	Games[O any] = sample.Games[O]
	Kept[T any]  = sample.Kept[T]
	Clock        = sample.Clock
)

// NewClock is such a clock.
func NewClock() *Clock { return sample.NewClock() }
