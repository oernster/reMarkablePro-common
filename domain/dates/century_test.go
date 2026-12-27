package dates

import "testing"

// A century ends with its hundredth year; the first begins with the year 1.
func TestTheCenturyOfAYear(t *testing.T) {
	t.Parallel()
	for year, want := range map[int]string{-1500: BeforeOurEra, 1: "1st", 100: "1st", 101: "2nd", 250: "3rd", 1086: "11th", 1200: "12th", 1700: "17th", 1701: "18th", 2001: "21st"} {
		if got := Century(year); got != want {
			t.Errorf("%d is of the %s, not the %s", year, got, want)
		}
	}
}
