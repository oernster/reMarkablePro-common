package wikibox

import (
	"regexp"
	"slices"
	"strings"

	"remarkablepro-common/domain/figures"
)

var (
	// dashed is a dash between words.
	dashed   = regexp.MustCompile(` \x{2013} ([^\d ])`)
	between  = regexp.MustCompile(`(\d)\x{2013}(\d)`)
	common   = regexp.MustCompile(`\b[A-Z][a-z]{2,}`)
	leftLink = regexp.MustCompile(`\[\[(?:[^\[\]|]*\|)?|\]\]`)
	inwards  = regexp.MustCompile(` {2,}`)
	// joined is a name run on to the one before it.
	joined = regexp.MustCompile(`,([A-Z][a-z])`)
	// addressed is a space group written as the address of a page about it.
	addressed = regexp.MustCompile(`#[A-Za-z]`)
	// barred is a figure under a bar.
	barred = regexp.MustCompile(`<[uU] [^<>]*>(\d)</[uU]>`)
)

// Spaced is the words of a field on one line.
func Spaced(text string) string {
	text = strings.ReplaceAll(british.Replace(leftLink.ReplaceAllString(text, "")), "\n", ", ")
	text = dashed.ReplaceAllString(text, ", $1")
	text = strings.ReplaceAll(between.ReplaceAllString(text, "$1"+UpTo+"$2"), "\u2013", figures.Minus)
	text = strings.NewReplacer(" ,", ",", ",,", ",", ", ,", ",", "( ", "(", " )", ")").Replace(inwards.ReplaceAllString(text, " "))
	return strings.Trim(text, " ,;.")
}

// Unjoined parts names run on to one another.
func Unjoined(text string) string { return joined.ReplaceAllString(text, ", $1") }

// Uncapped is a field's words with no capitals but a formula's or a symbol's.
func Uncapped(text string) string { return common.ReplaceAllStringFunc(text, strings.ToLower) }

// SpaceGroup is a field that names one; nothing if it only gives the address of a
// page about it.
func SpaceGroup(field string) string {
	if addressed.MatchString(field) {
		return ""
	}
	return strings.ReplaceAll(barred.ReplaceAllString(Spaced(field), "$1\u0305"), "#", "No. ")
}

// colder is a remark that begins with a figure less than nought.
var colder = regexp.MustCompile(`^\x{2212}\d`)

// Remarks joins what stands round a figure into one remark.
func Remarks(parts ...string) string {
	var out []string
	for _, p := range parts {
		p = strings.Trim(Spaced(strings.NewReplacer(") (", ", ", " (", ", ", "(", "", ")", "", "]", "", "[", "", "（", "", "）", "").Replace(p)), " ,;:")
		if !colder.MatchString(p) {
			p = strings.TrimPrefix(p, figures.Minus)
		}
		p = strings.TrimSuffix(p, figures.Minus)
		if p != "" && !slices.Contains(out, p) {
			out = append(out, p)
		}
	}
	return strings.Join(out, ", ")
}

// british puts a box's words in the atlas's spelling.
var british = strings.NewReplacer("Colorless", "colourless", "colorless", "colourless", "Color", "Colour", "color", "colour", "Luster", "lustre", "gray", "grey", "Gray", "Grey", "fiber", "fibre", " luster", " lustre",
	"centered", "centred", "evapor", "evapor", "vapor", "vapour", "odor", "odour", "@", "at ", "r.t.", "room temperature")
