// Package kitchen is the arithmetic of a recipe: amounts made more or less in the units they are printed
// in, what a mix of foods holds and a temperature on its three scales.
package kitchen

import (
	"math/big"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/domain/figures"
)

// Times is a recipe made so many times over, as a fraction.
type Times struct{ Over, Under int64 }

// Batches are the times over that are offered.
var Batches = []Times{{1, 2}, {3, 2}, {2, 1}, {3, 1}}

// String is it as a page writes it: ½, 1½, 2.
func (t Times) String() string { return fraction(big.NewRat(t.Over, t.Under)) }

// unit is a word that follows an amount: how it is written for one and for many. A measure is one that
// what stands in brackets after it says again in another unit; tenths is written as a decimal; one that
// holds something is a container, which has a size of its own.
type unit struct {
	one, many              string
	measure, tenths, holds bool
}

var units = func() map[string]unit {
	out := map[string]unit{}
	for _, one := range []string{"cup", "cupful", "teaspoon", "teaspoonful", "tablespoon", "tablespoonful", "pound", "ounce", "pint", "quart", "gallon", "stick", "square"} {
		out[one] = unit{one: one, many: one + "s", measure: true}
	}
	out["egg"] = unit{one: "egg", many: "eggs"}
	for _, one := range []string{"tin", "can", "bar", "packet", "package", "jar", "cake"} {
		out[one] = unit{one: one, many: one + "s", holds: true}
	}
	for _, same := range []string{"oz", "lb", "tsp", "tbsp", "oz.", "lb.", "tsp.", "tbsp."} {
		out[same] = unit{one: same, many: same, measure: true}
	}
	for _, same := range []string{"g", "kg", "ml", "mL", "l", "L", "cc", "gram", "grams", "°C"} {
		out[same] = unit{one: same, many: same, measure: true, tenths: true}
	}
	for _, u := range out {
		out[u.many] = u
	}
	return out
}()

var glyphs = map[string][2]int64{"½": {1, 2}, "⅓": {1, 3}, "⅔": {2, 3}, "¼": {1, 4}, "¾": {3, 4}, "⅛": {1, 8}, "⅜": {3, 8}, "⅝": {5, 8}, "⅞": {7, 8}, "⅙": {1, 6}, "⅚": {5, 6}}

var named = map[string][2]int64{
	"one": {1, 1}, "two": {2, 1}, "three": {3, 1}, "four": {4, 1}, "five": {5, 1}, "six": {6, 1}, "seven": {7, 1}, "eight": {8, 1}, "nine": {9, 1}, "ten": {10, 1}, "twelve": {12, 1},
	"half": {1, 2}, "one-half": {1, 2}, "one-third": {1, 3}, "two-thirds": {2, 3}, "one-quarter": {1, 4}, "one-fourth": {1, 4}, "three-quarters": {3, 4}, "three-fourths": {3, 4}, "one-eighth": {1, 8},
}

const (
	// rangeSign is the dash that some print between two figures.
	rangeSign = "\u2013"
	glyph     = `[½⅓⅔¼¾⅛⅜⅝⅞⅙⅚]`
	number    = `(?:\d+(?:-| and | )\d+/\d+|\d+/\d+|\d+ ?` + glyph + `|` + glyph + `|\d+\.\d+|\d+)`
	word      = `(?:(?:one|two|three|four|five|six|seven|eight|nine|ten|twelve)(?: and (?:a |one-)(?:half|third|quarter|fourth))|(?:one|two|three)-(?:half|thirds?|quarters?|fourths?|eighth)|one|two|three|four|five|six|seven|eight|nine|ten|twelve|half)`
)

var (
	leading = regexp.MustCompile(`^(?i)((?:about )?)(` + number + `|` + word + `\b)(?:( to |-|` + rangeSign + `| or )(` + number + `|` + word + `\b))?( of an? | an? | |-)?(` + kinds + `)([\p{L}°]+\.?)?`)
	ends    = regexp.MustCompile(`^(\d+)(?:-| and | )(\d+/\d+)$`)
)

// Counts says that an amount starts with a number, so that it can be made more or less.
func Counts(printed string) bool { return leading.MatchString(printed) }

// Made is an amount of a recipe made so many times over, in the unit it is printed in: "2 cups of sugar" is
// "3 cups of sugar" 1½ times over. One that starts with no number stays as printed, which false says.
func Made(printed string, by Times) (string, bool) {
	at := leading.FindStringSubmatchIndex(printed)
	if at == nil {
		return printed, false
	}
	part := func(n int) string {
		if at[2*n] < 0 {
			return ""
		}
		return printed[at[2*n]:at[2*n+1]]
	}
	over := big.NewRat(by.Over, by.Under)
	u, known := unitOf(part(7))
	first := amount{parsed(part(2)), u}
	v := new(big.Rat).Mul(first.of, over)
	most := v
	write := fraction
	if u.tenths {
		write = decimal
	}
	out := part(1) + write(v)
	if part(4) != "" {
		most = parsed(part(4))
		most.Mul(most, over)
		joint := part(3)
		if joint == "-" || joint == rangeSign {
			joint = " to "
		}
		out += joint + write(most)
	}
	rest := also(printed[at[1]:], first, over)
	if !known {
		return out + part(5) + part(6) + part(7) + rest, true
	}
	return out + " " + part(6) + u.called(most) + rest, true
}

func (u unit) called(v *big.Rat) string {
	if v.Cmp(big.NewRat(1, 1)) > 0 {
		return u.many
	}
	return u.one
}

// parsed is a number that number or word has matched.
func parsed(s string) *big.Rat {
	s = strings.ToLower(strings.TrimSpace(s))
	if v, ok := named[s]; ok {
		return big.NewRat(v[0], v[1])
	}
	if whole, part, ok := strings.Cut(s, " and "); ok && named[whole][0] != 0 {
		part = strings.TrimPrefix(strings.TrimPrefix(part, "a "), "one-")
		return new(big.Rat).Add(parsed(whole), parsed("one-"+part))
	}
	if of := ends.FindStringSubmatch(s); of != nil {
		return new(big.Rat).Add(parsed(of[1]), parsed(of[2]))
	}
	for g, v := range glyphs {
		if whole, ok := strings.CutSuffix(s, g); ok {
			out := big.NewRat(v[0], v[1])
			if whole = strings.TrimSpace(whole); whole != "" {
				out.Add(out, parsed(whole))
			}
			return out
		}
	}
	out, ok := new(big.Rat).SetString(s)
	if !ok { // a nought under the line
		return new(big.Rat)
	}
	return out
}

// fraction writes a number as a cook reads it: 1½, 3/16.
func fraction(v *big.Rat) string {
	whole := new(big.Int).Quo(v.Num(), v.Denom())
	part := new(big.Rat).Sub(v, new(big.Rat).SetInt(whole))
	if part.Sign() == 0 {
		return whole.String()
	}
	said := " " + part.String()
	of := [2]int64{part.Num().Int64(), part.Denom().Int64()}
	for g, is := range glyphs {
		if is == of {
			said = g
		}
	}
	if whole.Sign() == 0 {
		return strings.TrimSpace(said)
	}
	return whole.String() + said
}

const (
	sureDigits = 12
	mostDigits = 4
)

func decimal(v *big.Rat) string {
	f, _ := v.Float64()
	return figures.Plain(figures.Near(f, sureDigits).Round(mostDigits).Float(), sureDigits).String()
}

// Scaled are masses that together come to wanted, each the same part of all as before; as they are where
// they come to nothing.
func Scaled(masses []float64, wanted float64) []float64 {
	all := Sum(masses)
	out := slices.Clone(masses)
	if all <= 0 {
		return out
	}
	for i, m := range masses {
		out[i] = m * wanted / all
	}
	return out
}

// Sum is some masses together.
func Sum(masses []float64) (all float64) {
	for _, m := range masses {
		all += m
	}
	return all
}

// Heat finds temperatures in °F in a text and answers each with it in °C, to a whole degree. One that the text gives in
// °C is passed over.
func Heat(printed string) (out []string) {
	for _, of := range degrees.FindAllStringSubmatch(printed, -1) {
		if strings.HasPrefix(strings.TrimSpace(of[2]), "C") {
			continue
		}
		f, _ := strconv.ParseFloat(of[1], 64) // digits alone
		out = append(out, of[1]+" °F is "+strconv.Itoa(int(Celsius(f)+.5))+" °C")
	}
	return slices.Compact(out)
}

var degrees = regexp.MustCompile(`(\d{3}) ?(?:°|degrees|deg\.|º)( ?F\b| ?Fahrenheit| ?C\b| ?Celsius)?`)
