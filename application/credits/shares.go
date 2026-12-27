package credits

import (
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
)

// Share is what one source gives a page: what, as "photograph", whoever it is from and the
// licence, empty where there is none.
type Share struct{ What, From, Licence string }

// unlicensed is the word for no licence at all as a line has it after a name.
const unlicensed = "Public domain"

// Maker is whoever made a picture as a credit names them, for whom nobody may be known.
func Maker(of string) string {
	if of == "" || of == atlas.NotKnown {
		return "maker " + atlas.NotKnown
	}
	return of
}

// Shared credits what several sources give a page, those of one source under one licence
// together: "Words and record: a museum, CC0. Photograph: somebody, public domain."
func Shared(of ...Share) string {
	var from []string
	what := map[string][]string{}
	for _, s := range of {
		who := s.From
		if s.Licence == unlicensed {
			who += ", " + strings.ToLower(unlicensed)
		} else if s.Licence != "" {
			who += ", " + s.Licence
		}
		if !slices.Contains(from, who) {
			from = append(from, who)
		}
		what[who] = append(what[who], s.What)
	}
	for i, who := range from {
		words := atlas.InARow(what[who])
		from[i] = strings.ToUpper(words[:1]) + words[1:] + ": " + strings.TrimSuffix(who, ".") + "."
	}
	return strings.Join(from, " ")
}
