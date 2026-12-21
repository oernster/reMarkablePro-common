// Package text fits words into the space a screen gives them: cutting a line
// short with an ellipsis, wrapping into lines and splitting a story into
// pages. Every rule takes a fits function, so it knows nothing of fonts or
// pixels. It imports the standard library only.
package text

import "strings"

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

// PageLines wraps a story's paragraphs into lines that fit and splits them
// into pages of at most perPage lines. One empty line separates two
// paragraphs, never at the top of a page. There is always at least one page;
// a perPage below one counts as one.
func PageLines(paragraphs []string, fits func(string) bool, perPage int) [][]string {
	perPage = max(perPage, 1)
	var lines []string
	for _, p := range paragraphs {
		words := strings.Fields(p)
		if len(words) == 0 {
			continue
		}
		if len(lines) > 0 {
			lines = append(lines, "")
		}
		// Every line holds at least one word, so the word count is enough
		// lines for the whole paragraph.
		lines = append(lines, WrapWords(p, fits, len(words))...)
	}
	pages := [][]string{{}}
	for _, line := range lines {
		last := len(pages) - 1
		if len(pages[last]) == perPage {
			pages = append(pages, []string{})
			last++
		}
		if line == "" && len(pages[last]) == 0 {
			continue
		}
		pages[last] = append(pages[last], line)
	}
	return pages
}
