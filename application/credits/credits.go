// Package credits words who made what an atlas shows: the line under a page, the source under
// its words, the one under a picture and those of About these figures.
package credits

import (
	"fmt"
	"path"
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"
)

// Wikipedia is what a line of credits calls it with its licence.
const Wikipedia = wiki + ", CC BY-SA 4.0"

// openPaper is how the number of a paper in PubMed Central starts.
const (
	wiki      = "Wikipedia"
	openPaper = "PMC"
)

// inBrief is what a line of credits calls a source: Wikipedia, a paper's number or its name.
func inBrief(s cited.Source) string {
	if strings.HasPrefix(s.Name, cited.FromWiki) {
		return wiki
	}
	if number := path.Base(s.Address); strings.HasPrefix(number, openPaper) {
		return number
	}
	return s.Name
}

// Line names the sources of some words in a line, each once, those of one licence
// together.
func Line(of []cited.Words) string {
	var licences []string
	names := map[string][]string{}
	for _, s := range cited.Sources(of) {
		if !slices.Contains(licences, s.Licence) {
			licences = append(licences, s.Licence)
		}
		if name := inBrief(s); !slices.Contains(names[s.Licence], name) {
			names[s.Licence] = append(names[s.Licence], name)
		}
	}
	var out []string
	for _, l := range licences {
		out = append(out, strings.Join(names[l], ", ")+", "+l)
	}
	return strings.Join(out, "; ")
}

// Source is a source in full, as it stands under its words; sort is what one is that is no
// article, such as a paper.
func Source(s cited.Source, sort string) string {
	if title, ok := strings.CutPrefix(s.Name, cited.FromWiki); ok {
		return "From the article " + title + ", Wikipedia."
	}
	return "From the " + sort + " " + strings.TrimSuffix(s.Name, ".") + "."
}

// Picture credits a picture under it; of is what it is.
func Picture(of string, p *cited.Picture) string {
	return of + ": " + p.Maker + ", " + p.Licence + "."
}

// Sources are the sources of some words for About these figures: the articles in
// one passage with the revision of each, then the others with where they are.
func Sources(of []cited.Words) (out []string) {
	var articles, others []string
	for _, s := range cited.Sources(of) {
		if title, ok := strings.CutPrefix(s.Name, cited.FromWiki); ok {
			articles = append(articles, fmt.Sprintf("%s (%d)", title, s.Revision))
		} else {
			others = append(others, strings.TrimSuffix(s.Name, ".")+", "+s.Licence+", "+s.Address)
		}
	}
	if len(articles) > 0 {
		out = append(out, "Words from "+Wikipedia+", each article with the revision read: "+strings.Join(articles, "; ")+".")
	}
	return append(out, others...)
}
