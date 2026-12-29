package almanac

import "strings"

// Heading is the name of a part of a recipe, for a line of its Amounts or Steps that is one: such a line stands in
// square brackets in the data, as "[Filling]". It says false of every other line.
func Heading(line string) (string, bool) {
	name, opens := strings.CutPrefix(line, "[")
	name, shuts := strings.CutSuffix(name, "]")
	if !opens || !shuts {
		return line, false
	}
	return name, true
}

// Numbered is how many of some steps have a number: all but the headings.
func Numbered(steps []string) (sum int) {
	for _, s := range steps {
		if _, is := Heading(s); !is {
			sum++
		}
	}
	return sum
}
