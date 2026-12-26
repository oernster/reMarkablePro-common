package wikibox

import (
	"html"
	"regexp"
	"strings"

	"remarkablepro-common/domain/figures"
)

// What is taken out of a wikitext or turned into plain words.
var (
	comments  = regexp.MustCompile(`(?s)<!--.*?-->`)
	notes     = regexp.MustCompile(`(?s)<ref[^>]*?/>|<ref.*?</ref>`)
	links     = regexp.MustCompile(`\[\[(?:[^\[\]|]*\|)?([^\[\]|]*)\]\]`)
	powers    = regexp.MustCompile(`<sup>([^<]*)</sup>`)
	breaks    = regexp.MustCompile(`<br ?/?>`)
	tags      = regexp.MustCompile(`</?[a-z][^<>]*>`)
	asked     = regexp.MustCompile(`\{\{\{[^{}]*\}\}\}`) // what a page is given by another
	templates = regexp.MustCompile(`\{\{([^{}]*)\}\}`)
	spaces    = regexp.MustCompile(`[ \x{a0}\x{2009}\t]+`)
)

// Plain is a wikitext in plain words. Each template is worked out by use, the
// innermost first, from its name and what it is given.
func Plain(s string, use func(name string, given []string) string) string {
	s = asked.ReplaceAllString(Unnoted(s), "")
	s = html.UnescapeString(links.ReplaceAllString(s, "$1"))
	s = powers.ReplaceAllStringFunc(s, func(p string) string { return figures.Raise(powers.FindStringSubmatch(p)[1]) })
	s = tags.ReplaceAllString(breaks.ReplaceAllString(s, "\n"), "")
	s = strings.ReplaceAll(strings.ReplaceAll(s, "'''", ""), "''", "")
	s = spaces.ReplaceAllString(s, " ")
	for templates.MatchString(s) {
		s = templates.ReplaceAllStringFunc(s, func(t string) string {
			given := strings.Split(templates.FindStringSubmatch(t)[1], "|")
			return use(strings.TrimSpace(given[0]), given[1:])
		})
	}
	return s
}

// Written is what a template of a figure writes; nothing for one that only
// comments on it.
func Written(name string, given []string) string {
	switch name {
	case "nowrap", "nobr", "chem2", "Chem2", "circa", "abbr":
		return strings.TrimPrefix(given[0], "1=")
	case "sup":
		return figures.Raise(given[0])
	case "=":
		return "="
	case "e":
		return "×10" + figures.Raise(given[0])
	case "val":
		var figure, off, power string
		for _, g := range given {
			key, value, named := strings.Cut(g, "=")
			switch {
			case named && key == "e":
				power = "×10" + figures.Raise(value)
			case named && key == "1":
				figure = strings.TrimSpace(value)
			case named:
			case figure == "":
				figure = strings.TrimSpace(g)
			default:
				off = "±" + strings.TrimSpace(g)
			}
		}
		return figure + off + power
	}
	return ""
}

// Unnoted is a wikitext with neither its comments nor its references.
func Unnoted(s string) string { return Unreferenced(comments.ReplaceAllString(s, "")) }

// Unreferenced is a wikitext with no references, which may stand within what is
// quoted.
func Unreferenced(s string) string { return notes.ReplaceAllString(s, "") }
