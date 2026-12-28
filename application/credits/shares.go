package credits

import (
	"cmp"
	"slices"
	"strings"

	"remarkablepro-common/application/atlas"
	"remarkablepro-common/domain/cited"
	"remarkablepro-common/domain/text"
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
		from[i] = text.Capital(words) + ": " + strings.TrimSuffix(who, ".") + "."
	}
	return strings.Join(from, " ")
}

// How the address of a page of Commons starts, where somebody shared a photograph with everyone;
// how a source of words from there does.
const (
	commons      = "Wikimedia Commons"
	onCommons    = "https://commons.wikimedia.org/"
	fromUploader = commons + ": "
)

// Object is what a page of a museum's object takes from others: its words, which may be none, its
// record under a licence and its photograph, which may be none. Page is where the record is.
type Object struct {
	Words                *cited.Words
	Page, Museum, Record string
	Picture              *cited.Picture
}

// Credit names whoever gives them with their licences, each once. Words from Commons are their
// uploader's; a record there is its own.
func (o Object) Credit() string {
	var of []Share
	if w := o.Words; w != nil {
		who := w.From.Name
		if name, ok := strings.CutPrefix(who, fromUploader); ok {
			who = Maker(name) + ", " + commons
		}
		of = append(of, Share{What: "words", From: who, Licence: w.From.Licence})
	}
	shared := strings.HasPrefix(o.Page, onCommons)
	record := Share{What: "record", From: cmp.Or(o.Museum, "museum "+atlas.NotKnown), Licence: o.Record}
	if shared {
		record.From = commons
	}
	of = append(of, record)
	if p := o.Picture; p != nil {
		who := Maker(p.Maker)
		if shared {
			who += ", " + commons
		}
		of = append(of, Share{What: "photograph", From: who, Licence: p.Licence})
	}
	return Shared(of...)
}
