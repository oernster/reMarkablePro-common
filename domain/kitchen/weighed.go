package kitchen

import (
	"regexp"
	"strconv"
	"strings"
)

// weighed is a line of a recipe that begins with a weight of its own.
var weighed = regexp.MustCompile(`^(\d+(?:\.\d+)?) ?(g|kg|grams?) (?:of )?(\p{L}.*)$`)

// Weighed parts a printed line into what goes in and its grams. A line in any other measure is answered
// whole with no grams: cups are never turned into grams.
func Weighed(printed string) (name, grams string) {
	of := weighed.FindStringSubmatch(printed)
	if of == nil {
		return printed, ""
	}
	const kilogram = 1000
	v, _ := strconv.ParseFloat(of[1], 64) // the expression lets nothing else in
	if of[2] == "kg" {
		v *= kilogram
	}
	first := []rune(of[3])
	return strings.ToUpper(string(first[:1])) + string(first[1:]), strconv.FormatFloat(v, 'f', -1, 64)
}
