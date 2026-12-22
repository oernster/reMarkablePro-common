//go:build !linux

package awake

import "time"

// alarm waits for d; only the tablet has a sleep to wake from.
func alarm(d time.Duration, woke func()) error {
	time.Sleep(d)
	woke()
	return nil
}
