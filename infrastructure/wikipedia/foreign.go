package wikipedia

import (
	"regexp"
	"slices"
	"strings"
	"unicode"

	"remarkablepro-common/infrastructure/markup"
)

// leastForeign is how many of another tongue's small words tell it: one may
// stand in a name, such as Rio de Janeiro.
const leastForeign = 2

var (
	// drawn is a category of maps and drawings, whose words are part of the
	// picture.
	drawn = regexp.MustCompile(`(?i)\b(maps?|diagrams?|charts?|graphs?|svg|vector|schematics?|infographics?)\b`)
	// itself is a category of works so old that they are what the article tells
	// of, such as a map of 1529. Maps with no words on them are here too.
	itself = regexp.MustCompile(`(?i)\bPD[- ](old|art)\b|CC-PD-Mark|\bPD US expired|\bold maps\b|\blocation maps\b`)
	// tongued is a category that names the language of a file's words.
	tongued = regexp.MustCompile(`(?i)\b(\w+)-language\b`)
	// deposits is the French word in the name of each of one maker's maps of
	// where gemstones are mined, one of which is described in English.
	deposits = regexp.MustCompile(`(?i)\bgisements?\b`)
	// english are small words only English has among those counted here.
	english = strings.Fields("the of and with from by is are was for this that which showing shows at on its their as between")
	// others are small words of French, German, Spanish, Italian, Dutch and
	// Portuguese that are no English word.
	others = strings.Fields("le la les des du de dans sur une un aux est avec pour par der das und von im mit ein eine einer aus " +
		"dem zur zum el los las del con una por il lo gli della di dei delle nel per van het een op uit da dos das com um uma")
)

// foreign reports whether the file called name is a map or a drawing with its
// words in another language than English. They cannot be put into English, so
// it is no use to a reader. A photograph stays whatever its maker wrote of it,
// as does an old map, which is shown for itself.
//
// Commons seldom says which language a drawing is in, so what its maker wrote
// of it is taken for the drawing's own.
func (i fileInfo) foreign(name string) bool {
	categories := i.said("Categories")
	if !drawn.MatchString(categories) || itself.MatchString(categories) {
		return false
	}
	if tongues := tongued.FindAllStringSubmatch(categories, -1); len(tongues) > 0 {
		return !slices.ContainsFunc(tongues, func(m []string) bool { return strings.EqualFold(m[1], "English") })
	}
	return deposits.MatchString(name) || otherwise(markup.Fragment(i.said("ImageDescription"), ""))
}

// otherwise reports whether words are in another language than English, told
// by their letters or by their small words.
func otherwise(words string) bool {
	var latin, letters, in, out int
	for _, r := range words {
		if unicode.IsLetter(r) {
			letters++
			if unicode.Is(unicode.Latin, r) {
				latin++
			}
		}
	}
	for _, w := range strings.FieldsFunc(strings.ToLower(words), func(r rune) bool { return !unicode.IsLetter(r) }) {
		if slices.Contains(english, w) {
			in++
		}
		if slices.Contains(others, w) {
			out++
		}
	}
	return latin*2 < letters || out >= leastForeign && out > in
}
