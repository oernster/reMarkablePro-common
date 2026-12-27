package atlaskit

import (
	"net/url"
	"regexp"
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"
)

// scraps are what a sentence taken from a page may bring along, by what is wrong with it.
var scraps = map[string]*regexp.Regexp{
	"a long dash":       regexp.MustCompile("\u2014"),
	"a mark of a note":  regexp.MustCompile(`\[(?:[1-9][\d,\s\x{2013}-]*|citation needed|note \d+)\]`),
	"markup":            regexp.MustCompile(`</?\w[^>]*>|&\w+;|\{\{|\[\[`),
	"an address":        regexp.MustCompile(`https?:|\bwww\.|[\w.+-]+@[\w-]+\.\w`),
	"a gap":             regexp.MustCompile(` [,.;:)]|\( |  |^ | $`),
	"marks in a heap":   regexp.MustCompile(`[,;]\s*[,;]`),
	"no end":            regexp.MustCompile(`[^.!?"'\x{201d}\x{2019})]$`),
	"a place on a wall": regexp.MustCompile(`(?i)\b(?:now|currently|today) on (?:display|view)|\bon (?:display|view) (?:now|today)`),
}

// Faults are the scraps in some words, with what their source lacks.
func Faults(w cited.Words) (out []string) {
	for what, scrap := range scraps {
		if slices.ContainsFunc(w.Sentences, scrap.MatchString) {
			out = append(out, what)
		}
	}
	for _, s := range w.Sentences {
		if strings.Count(s, `"`)%2 != 0 || strings.Count(s, "(") != strings.Count(s, ")") {
			out = append(out, "half of a pair")
		}
	}
	if len(w.Sentences) == 0 {
		out = append(out, "no sentence")
	}
	at, err := url.Parse(w.From.Address)
	if err != nil || at.Host == "" || w.From.Name == "" || w.From.Licence == "" || strings.HasPrefix(w.From.Name, cited.FromWiki) != (w.From.Revision > 0) {
		out = append(out, "no source")
	}
	return out
}

// free is the licence with no address: what nobody has a right in.
const free = "Public domain"

// signed is what a site puts round the name of a maker.
var signed = regexp.MustCompile(`(?i)\(talk\)|\(utc\)|&[a-z]+;|user:|creator:|commonswiki|^--|,$|^myself$|^own work$|^unknown$`)

// sum is a SHA-256.
var sum = regexp.MustCompile(`^[0-9a-f]{64}$`)

// Unfit is what a photograph lacks to be passed on. A maker may ask to be named with their site.
func Unfit(p cited.Picture) (out []string) {
	if p.Maker == "" || p.Maker != strings.TrimSpace(p.Maker) || signed.MatchString(p.Maker) || len(Faults(cited.Words{Sentences: []string{strings.ReplaceAll(p.Maker, "www.", "") + "."}, From: cited.Source{Name: "-", Address: "https://a", Licence: "-"}})) > 0 {
		out = append(out, "its maker")
	}
	if (p.LicenceAddress == "") != (p.Licence == free) || strings.Contains(p.Licence, "NC") || strings.Contains(p.Licence, "ND") {
		out = append(out, "its licence")
	}
	if !sum.MatchString(p.Sum) || !strings.HasPrefix(p.Copy, "https://") || tracked(p.Copy) || !strings.HasPrefix(p.Address, "http") {
		out = append(out, "where it is")
	}
	return out
}

// tracked says that the address of a copy on Commons carries more than the place of its file. A
// museum may well serve its photographs by a question.
func tracked(copy string) bool {
	return strings.Contains(copy, "wikimedia.org/") && strings.Contains(copy, "?")
}

// loose is a comma or a semicolon with a space before it.
var loose = regexp.MustCompile(` [,;](?: |$)`)

// Untidy says that a few words that are no sentence, such as a museum's measurements, have a
// loose mark, a heap of marks, markup or a space at an end. How a record spaces its figures is
// its own.
func Untidy(s string) bool {
	return s != strings.TrimSpace(s) || loose.MatchString(s) || scraps["marks in a heap"].MatchString(s) || scraps["markup"].MatchString(s)
}
