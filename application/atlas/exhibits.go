package atlas

import (
	"math"
	"strings"
)

// Exhibit is a museum's object as a list has it. Short is as much of its name as says what it is,
// for where the whole takes too much room. Notice is the word for what is no original, such as
// "Replica"; empty for one that is.
type Exhibit struct{ Name, Short, Notice, Date, Museum string }

// InShort is a name as far as its colon.
func InShort(name string) string {
	short, _, _ := strings.Cut(name, ": ")
	return short
}

// HowMany is a number of things in words: "1 object", "0 objects".
func HowMany(n int, thing string) string {
	if n != 1 {
		thing += "s"
	}
	return Count(n) + " " + thing
}

// Spread are n of some things or all where they are fewer, spread evenly from the first to the
// last.
func Spread[T any](of []T, n int) []T {
	if len(of) <= n || n < 2 {
		return of[:min(n, len(of))]
	}
	some := make([]T, n)
	for i := range some {
		some[i] = of[int(math.RoundToEven(float64(i*(len(of)-1))/float64(n-1)))]
	}
	return some
}
