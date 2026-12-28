package sources

import (
	"image"
	"testing"

	"remarkablepro-common/domain/cited"
)

// The words of Wikipedia's articles are held to their revisions, all others to their pages.
func TestWhereWordsAreFrom(t *testing.T) {
	articles, pages := Passages([]Told{
		{"a pen", cited.Words{Sentences: []string{"It writes."}, From: cited.Source{Name: cited.FromWiki + "Pen", Revision: 7}}},
		{"a pen", cited.Words{Sentences: []string{"It is held."}, From: cited.Source{Name: "A museum"}}},
	})
	if p := articles["a pen (0)"]; p.Article != "Pen" || p.Revision != 7 || len(articles) != 1 {
		t.Errorf("the articles are %v", articles)
	}
	if w := pages["a pen (1)"]; w.From.Name != "A museum" || len(pages) != 1 {
		t.Errorf("the pages are %v", pages)
	}
}

// Each source is named once, each photograph with its maker; one with no address is not linked.
func TestAFileOfCredits(t *testing.T) {
	pen := Named{Shot{Key: "pen", Picture: cited.Picture{File: "Pen.jpg", Address: "https://a", Maker: "Ann | Co", Licence: "Public domain"}, Part: image.Rect(0, 0, 1, 1)}, "A pen"}
	museum := cited.Source{Name: "A museum", Address: "https://m", Licence: "its terms"}
	wiki := cited.Source{Name: cited.FromWiki + "Pen", Address: "https://w"}
	got := Credited(Heads{"P\n", "A\n", "O\n", "F\n"}, []Named{pen}, []cited.Source{wiki, museum, museum})
	const want = "P\n| A pen | [Pen.jpg](https://a) | Ann \\| Co | Public domain, cropped |\nA\n- [Pen](https://w)\nO\n| [A museum](https://m) | its terms |\nF\n"
	if got != want {
		t.Errorf("it is\n%s\nnot\n%s", got, want)
	}
	if of := Shots([]Named{pen}); len(of) != 1 || of[0].Key != "pen" {
		t.Errorf("the photographs are %v", of)
	}
}
