// Package text fits words into the space a screen gives them: cutting a line
// short with an ellipsis and wrapping text into lines. Every rule takes a fits
// function, so it knows nothing of fonts or pixels. It imports the standard
// library only.
package text

import (
	"strings"
	"unicode/utf8"
)

// Ellipsis ends text that was cut to fit.
const Ellipsis = "…"

// FitWords returns text unchanged when it fits; otherwise the longest run of
// whole words that fits once the ellipsis is added. fits measures a candidate
// string against the space available. A first word too long on its own is
// returned as the ellipsis alone.
func FitWords(text string, fits func(string) bool) string {
	if fits(text) {
		return text
	}
	words := strings.Fields(text)
	for n := len(words) - 1; n > 0; n-- {
		candidate := strings.Join(words[:n], " ") + Ellipsis
		if fits(candidate) {
			return candidate
		}
	}
	return Ellipsis
}

// BreakWords is text with each word too long for a line of its own cut into
// pieces that fit, such as a web address or a chemical's name. A letter too
// wide on its own is left as it is.
func BreakWords(text string, fits func(string) bool) string {
	words := strings.Fields(text)
	whole := true
	for i, w := range words {
		if fits(w) {
			continue
		}
		whole = false
		var pieces []string
		piece := ""
		for _, r := range w {
			if piece != "" && !fits(piece+string(r)) {
				pieces = append(pieces, piece)
				piece = ""
			}
			piece += string(r)
		}
		words[i] = strings.Join(append(pieces, piece), " ")
	}
	if whole {
		return text
	}
	return strings.Join(words, " ")
}

// WrapWords breaks text into at most maxLines lines of whole words. Every line
// but the last takes as many words as fit; the last takes the rest through
// FitWords. A word too long for an empty line is placed alone so the text
// always advances.
func WrapWords(text string, fits func(string) bool, maxLines int) []string {
	words := strings.Fields(text)
	var lines []string
	for len(words) > 0 && len(lines) < maxLines {
		if len(lines) == maxLines-1 {
			return append(lines, FitWords(strings.Join(words, " "), fits))
		}
		n := 1
		for n < len(words) && fits(strings.Join(words[:n+1], " ")) {
			n++
		}
		lines = append(lines, strings.Join(words[:n], " "))
		words = words[n:]
	}
	return lines
}

// Capital is words with a capital letter at their head.
func Capital(words string) string {
	_, n := utf8.DecodeRuneInString(words)
	return strings.ToUpper(words[:n]) + words[n:]
}
