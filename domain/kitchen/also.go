package kitchen

import (
	"math/big"
	"regexp"
	"strings"
)

// kinds stand between a number and its unit and change nothing of how it is multiplied.
const kinds = `(?:(?:imperial|US|fluid|fl\.?|level|heaped|heaping|scant|rounded|generous) )*`

var (
	// further is what follows an amount: words in brackets or another amount joined to it.
	further = regexp.MustCompile(`(?i)( ?)\(([^()]*)\)|( or | \+ | plus | and )(` + number + `)( ?)(` + kinds + `)([\p{L}]+\.?)`)
	// single is one measure of those in brackets, which parting parts.
	single  = regexp.MustCompile(`(?i)^((?:about )?)(` + number + `)( ?)(` + kinds + `)([\p{L}]+\.?)$`)
	inside  = regexp.MustCompile(`(?i)` + number + ` ?` + kinds + `([\p{L}]+\.?)`)
	parting = regexp.MustCompile(`(?i) ?/ ?| ?\+ ?| plus | or | and `)
	// divided is a fraction written with a stroke, which parts nothing.
	divided = regexp.MustCompile(`(\d)/(\d+)`)
)

const stroke = "\u2044" // stands for the stroke of a fraction while a bracket is parted

// amount is how much of what, as printed.
type amount struct {
	of *big.Rat
	unit
}

// size says that the brackets behind it tell how large one is, not how much it is in all: it is one alone or
// whole containers.
func (a amount) size() bool {
	return a.of.Cmp(big.NewRat(1, 1)) == 0 || a.holds && a.of.IsInt()
}

// also is what follows an amount, made so many times over as well: what brackets say of a measure in other
// units and the amounts joined to it. Brackets of which only a part can be read, as those of a count that
// may be of one or of all, are left out: a figure that is wrong would stand beside one that is right.
func also(rest string, last amount, over *big.Rat) string {
	return further.ReplaceAllStringFunc(rest, func(s string) string {
		of := further.FindStringSubmatch(s)
		if of[4] != "" {
			u, known := unitOf(of[7])
			if !known {
				return s
			}
			last = amount{parsed(of[4]), u}
			made := new(big.Rat).Mul(last.of, over)
			return of[3] + last.write(of[4], made) + of[5] + of[6] + u.called(made)
		}
		if !measures(of[2]) || !last.measure && last.size() {
			return s
		}
		if last.measure {
			if made, all := bracket(of[2], over); all {
				return of[1] + "(" + made + ")"
			}
		}
		return ""
	})
}

// measures says that words hold a measure.
func measures(words string) bool {
	for _, of := range inside.FindAllStringSubmatch(words, -1) {
		if u, _ := unitOf(of[1]); u.measure {
			return true
		}
	}
	return false
}

// bracket is measures made so many times over, each in its own unit; false where one cannot be read.
func bracket(words string, over *big.Rat) (string, bool) {
	words = divided.ReplaceAllString(words, "$1"+stroke+"$2")
	var out strings.Builder
	from := 0
	for _, at := range append(parting.FindAllStringIndex(words, -1), []int{len(words), len(words)}) {
		of := single.FindStringSubmatch(strings.ReplaceAll(words[from:at[0]], stroke, "/"))
		if of == nil {
			return "", false
		}
		u, _ := unitOf(of[5])
		if !u.measure {
			return "", false
		}
		v := parsed(of[2])
		v.Mul(v, over)
		named := of[5]
		if u.one != u.many { // "1 cup" is "2 cups"
			named = u.called(v)
		}
		out.WriteString(of[1] + u.write(of[2], v) + of[3] + of[4] + named + words[at[0]:at[1]])
		from = at[1]
	}
	return out.String(), true
}

// unitOf is the unit a word names; false where it names none.
func unitOf(word string) (unit, bool) {
	u, known := units[strings.ToLower(word)]
	if !known {
		u, known = units[word]
	}
	return u, known
}

// write is an amount of the unit: in tenths where it is counted so or was printed so.
func (u unit) write(printed string, v *big.Rat) string {
	if u.tenths || strings.Contains(printed, ".") {
		return decimal(v)
	}
	return fraction(v)
}
