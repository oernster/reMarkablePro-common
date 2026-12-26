package wikibox

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"remarkablepro-common/domain/article"
	"remarkablepro-common/domain/passage"
	"remarkablepro-common/testkit"
)

func TestTemplatesAreWorkedOut(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]string{
		"{{val|1.5|0.2|e=3|u=K}}": "1.5±0.2×10³", "{{nowrap|a [[b|c]]}}": "a c", "2{{e|5}}": "2×10⁵", "x{{=}}y": "x=y", "a{{refn|gone}}": "a", "{{{asked|}}}b": "b",
	} {
		if got := Plain(in, Written); got != want {
			t.Errorf("%s is %q", in, got)
		}
	}
}

// A page is taken at its recorded revision alone.
func TestPagesAtTheirRevisions(t *testing.T) {
	t.Parallel()
	server, _ := testkit.Serve(t, http.StatusOK, `{"query":{"pages":[{"title":"A","revisions":[{"revid":7,"slots":{"main":{"content":"text"}}}]}]}}`)
	got, err := Pages(context.Background(), server.Client(), server.URL, map[string]int64{"A": 7})
	if err != nil || got["A"] != "text" {
		t.Errorf("%v: %v", got, err)
	}
	if _, err := Pages(context.Background(), server.Client(), server.URL, map[string]int64{"A": 8}); !errors.Is(err, ErrSource) {
		t.Errorf("another revision: %v", err)
	}
	server, _ = testkit.Serve(t, http.StatusTeapot, "")
	if _, err := Pages(context.Background(), server.Client(), server.URL, map[string]int64{"A": 7}); err == nil {
		t.Error("a refusal is taken")
	}
}

// articles answers one article for any title.
type articles struct {
	article.Article
	err error
}

func (a articles) At(context.Context, article.Topic, int64) (article.Article, error) {
	return a.Article, a.err
}

// A sentence that is not in its article, word for word, is told.
func TestSentencesAreHeldToTheirArticles(t *testing.T) {
	t.Parallel()
	of := map[string]passage.Passage{"Fe": {Article: "Iron", Revision: 7, Sentences: []string{"Never written."}}}
	gone := errors.New("gone")
	for what, c := range map[string]struct {
		from articles
		want error
	}{"another article": {articles{Article: article.Article{Name: "Tin"}}, ErrArticle}, "no answer": {articles{err: gone}, gone}} {
		if err := Check(context.Background(), c.from, of); !errors.Is(err, c.want) {
			t.Errorf("%s: %v", what, err)
		}
	}
	from := articles{Article: article.Article{Name: "Iron"}}
	if err := Check(context.Background(), from, of); err == nil || !strings.HasPrefix(err.Error(), "Fe: ") {
		t.Errorf("a sentence that is not there: %v", err)
	}
	if a, err := (Pinned{from, 7}).Article(context.Background(), article.Topic{}); err != nil || a.Name != "Iron" {
		t.Errorf("%v: %v", a.Name, err)
	}
}

// Every template of a box is written as its article shows it.
func TestAFormulaKeepsItsCharges(t *testing.T) {
	t.Parallel()
	if got := Chemical([]string{"(Mg,Fe(2+))4(Al,Fe(3+))6(SiO4,BO4)5(O,OH)2"}); got != "(Mg,Fe²⁺)₄(Al,Fe³⁺)₆(SiO₄,BO₄)₅(O,OH)₂" {
		t.Error(got)
	}
}

func TestABoxIsOpened(t *testing.T) {
	t.Parallel()
	for field, want := range map[string]string{
		"{{chem2|Al2O3}}":                             "Al₂O₃",
		"{{Chem|H|2|O}}":                              "H₂O",
		"R{{overline|3}}c":                            "R3̅c",
		"{{sm|p}}":                                    "P",
		"m<sup>2</sup>":                               "m²",
		"{{sm}}x":                                     "x",
		"6{{frac|1|2}}{{frac|7|1|2}}":                 "67.5",
		"1{{nbsp}}2{{snd}}3":                          "1 2−3",
		"{{convert|5|+/-|1|C}}":                       "5 ± 1 C",
		"{{cvt|5|to|7|C}}":                            "5\u20137 C",
		"{{cvt|5|C|F}}{{cvt|5}}":                      "5 °C",
		"{{val|3.5|-|3.53}}":                          "3.5\u20133.53",
		"{{val|3.5|0.1|0.2|u=kg.m}}":                  "3.5 (+0.1−0.2) kg·m",
		"{{ubl|a|b}}":                                 "a\nb",
		"H{{sub|2}}O<sub>3</sub>":                     "H₂O₃",
		"Fe<sup>II</sup> {{nowrap|x}}":                "Fe II x",
		"''n'' = 1 ± .5<ref name=\"x\" /><!-- no -->": "n = 1 ± 0.5",
		"<br />* a<br />{0001}":                       "a\n[0001]",
		"9<ref>[https://x Materials Project]</ref>":   "9 (calculated)",
	} {
		if got := Material("{{Infobox mineral | x = " + field + " | x = second | y = }}")["x"]; got != want {
			t.Errorf("%s is %q, not %q", field, got, want)
		}
	}
	if got := Named("{{Other|x=1}}", func(name string) bool { return name == "other" }); got["x"] != "1" || len(Material("{{Other|x=1}}")) != 0 {
		t.Errorf("another box: %v", got)
	}
	for in, want := range map[string]string{"{{sup|2}}": "²", "{{=}}": "=", "{{val|1=5|e=3|0.1}}": "5±0.1×10³", "{{gone}}": ""} {
		if got := Plain(in, Written); got != want {
			t.Errorf("%s is %q", in, got)
		}
	}
}

// The words of a field stand on one line, in British spelling.
func TestAFieldInWords(t *testing.T) {
	t.Parallel()
	if got := Spaced("Gray [[a|b]] \u2013 one, 1\u20132 , ( c )\nd;"); got != "Grey b, one, 1 to 2, (c), d" {
		t.Errorf("%q", got)
	}
	if got := Uncapped(Unjoined("Colour,Pale Al")); got != "colour, pale Al" {
		t.Errorf("%q", got)
	}
	for in, want := range map[string]string{"Fm<u style=\"x\">3</u>m #225": "Fm3̅m No. 225", "List#Triclinic": ""} {
		if got := SpaceGroup(in); got != want {
			t.Errorf("%s is %q", in, got)
		}
	}
	if got := Remarks("(20 °C)", "", "at −5", "20 °C", "−cold−"); got != "20 °C, at −5, cold" {
		t.Errorf("%q", got)
	}
}
