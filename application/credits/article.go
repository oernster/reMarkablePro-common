package credits

import (
	"slices"
	"strings"

	"remarkablepro-common/domain/cited"
)

// Article is the title of the article about a thing: of those its words are from, the one whose
// title has the most words of the thing's name, the first of them where some have as many. Empty
// where no words are from an article.
func Article(name string, of []cited.Words) (title string) {
	most, called := -1, strings.Fields(strings.ToLower(name))
	for _, s := range cited.Sources(of) {
		article, ok := strings.CutPrefix(s.Name, cited.FromWiki)
		if !ok {
			continue
		}
		same := 0
		for _, w := range strings.Fields(strings.ToLower(article)) {
			if slices.Contains(called, w) {
				same++
			}
		}
		if same > most {
			most, title = same, article
		}
	}
	return title
}
