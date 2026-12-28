package atlas

import (
	"strings"
	"unicode/utf8"
)

// goesOn says that words go on.
const goesOn = "\u2026"

// Shortened is words where so many letters hold them; else as many whole ones as do with a sign
// that they go on.
func Shortened(words string, most int) string {
	if utf8.RuneCountInString(words) <= most {
		return words
	}
	short := ""
	for w := range strings.FieldsSeq(words) {
		longer := strings.TrimSpace(short + " " + w)
		if utf8.RuneCountInString(longer) >= most {
			break
		}
		short = longer
	}
	return strings.TrimRight(short, ",;:") + goesOn
}

// InARow are names as a sentence has them.
func InARow(names []string) string { return joined(names, " and ") }

// OneOf are names of which any one will do.
func OneOf(names []string) string { return joined(names, " or ") }

func joined(names []string, before string) string {
	last := len(names) - 1
	if last < 1 {
		return strings.Join(names, "")
	}
	return strings.Join(names[:last], ", ") + before + names[last]
}
