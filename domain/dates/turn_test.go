package dates

import (
	"testing"
	"time"
)

// Whatever the clock says and however many there are, each has its day before any has a
// second; a day gives the same one each time.
func TestEachHasItsTurn(t *testing.T) {
	t.Parallel()
	const most = 40
	for _, start := range []Date{{Year: 2026, Month: time.December, Day: 26}, {Year: 1969, Month: time.November, Day: 3}, {Year: 1, Month: time.January, Day: 1}, {}} {
		for n := 1; n <= most; n++ {
			seen := map[int]bool{}
			for i := range n {
				day := start.AddDays(i)
				of := day.Turn(n)
				if of < 0 || of >= n || seen[of] || day.Turn(n) != of {
					t.Fatalf("%v: %d of %d comes again or is none of them", day, of, n)
				}
				seen[of] = true
			}
		}
	}
}

// Those whose days follow one another do not stand side by side.
func TestNeighboursAreApart(t *testing.T) {
	t.Parallel()
	const n = 40
	day := Date{Year: 2026, Month: time.December, Day: 26}
	if a, b := day.Turn(n), day.AddDays(1).Turn(n); max(a-b, b-a) <= 1 {
		t.Errorf("%d comes the day after %d", b, a)
	}
}
