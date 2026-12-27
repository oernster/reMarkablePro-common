package dates

// Turn is which of n has its turn on d: every one has had one before any has a second.
// Neighbours in the order they stand in do not follow one another.
func (d Date) Turn(n int) int {
	const (
		aDay          = 24 * 60 * 60
		golden, parts = 618, 1000 // the share of n that lands farthest from the days before
	)
	step := max(1, n*golden/parts)
	for common(step, n) != 1 { // else some would never come
		step++
	}
	days := int(d.time().Unix() / aDay)
	return ((days%n + n) % n) * step % n // a clock may stand before 1970
}

// common is the greatest number that divides both.
func common(a, b int) int {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
