package dates

import "strconv"

// BeforeOurEra is the century of every year below 1.
const BeforeOurEra = "BC"

const (
	yearsOfOne = 100
	teen       = 10 // the tens in which every number ends in "th"
)

// Century is the one a year is in, as "17th"; BeforeOurEra for one below 1.
func Century(year int) string {
	if year < 1 {
		return BeforeOurEra
	}
	n := (year-1)/yearsOfOne + 1
	end := "th"
	if n/teen%teen != 1 {
		switch n % teen {
		case 1:
			end = "st"
		case 2:
			end = "nd"
		case 3:
			end = "rd"
		}
	}
	return strconv.Itoa(n) + end
}
