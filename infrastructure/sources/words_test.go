package sources

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"remarkablepro-common/domain/passage"
)

// written is an article with what no sentence of it says and a sentence in a table.
const written = `<style>.a{}</style><p>Brie<span class="ext-phonos">(sound)</span> is a <b>soft</b>
cheese<sup class="reference">[1]</sup> of France.</p><table><tr><td>It is made of milk.</td></tr></table>`

// wiki is one that holds an article at revision 7.
func wiki(t *testing.T) Wiki {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("oldid") == "9" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"parse": map[string]any{"title": "Brie", "revid": 7, "text": written}})
	}))
	t.Cleanup(srv.Close)
	return Wiki{Client: srv.Client(), API: srv.URL}
}

// A sentence has to stand word for word in its article at the revision named.
func TestASentenceIsHeldToItsRevision(t *testing.T) {
	t.Parallel()
	from := wiki(t)
	of := func(title string, revision int64, sentences ...string) error {
		return Check(context.Background(), from, map[string]passage.Passage{"brie": {Article: title, Revision: revision, Sentences: sentences}})
	}
	if err := of("Brie", 7, "Brie is a soft cheese of France.", "It is made of milk."); err != nil {
		t.Errorf("good sentences: %v", err)
	}
	for name, err := range map[string]error{
		"a changed sentence":   of("Brie", 7, "Brie is a hard cheese of France."),
		"another revision":     of("Brie", 8, "It is made of milk."),
		"another article":      of("Edam", 7, "It is made of milk."),
		"what a button says":   of("Brie", 7, "(sound)"),
		"the mark of a source": of("Brie", 7, "cheese[1] of"),
	} {
		if name == "the mark of a source" {
			// Such marks are taken out of both, so a sentence copied with one still stands.
			if err != nil {
				t.Errorf("%s is refused: %v", name, err)
			}
			continue
		}
		if !errors.Is(err, ErrSource) || !strings.HasPrefix(err.Error(), "brie: ") {
			t.Errorf("%s is answered with %v", name, err)
		}
	}
	if err := of("Brie", 9, "It is made of milk."); err == nil {
		t.Error("a page that is not there is no fault")
	}
}

// A phrase stands in a document whole or as the parts of a table's row; a document
// whose words cannot be read says so.
func TestAPhraseIsHeldToItsDocument(t *testing.T) {
	t.Parallel()
	plain, err := Plain([]byte("<?xml version=\"1.0\"?><doc><p>Fat in dry\n matter: at least 45 %</p><tr><td>Weight</td><td>250 g</td><td>Small</td></tr><p>CO<sub>2</sub> escapes [3,4].</p><p>It is stretched (<xref ref-type=\"bibr\" rid=\"b\">2</xref>, <xref ref-type=\"bibr\" rid=\"c\"><italic toggle=\"yes\">22</italic></xref>) and blue<sup><xref ref-type=\"bibr\" rid=\"b\">1</xref>,<xref ref-type=\"bibr\" rid=\"c\">2</xref></sup>, says Banjara (<xref ref-type=\"bibr\" rid=\"d\">2015</xref>).</p></doc>"))
	if err != nil {
		t.Fatal(err)
	}
	for phrase, want := range map[string]bool{
		"Fat in dry matter: at least 45 %":               true,
		"Weight: 250 g [Small]":                          true,
		"CO₂ escapes.":                                   true,
		"It is stretched and blue, says Banjara (2015).": true,
		"says Banjara.":                                  false,
		"Fat in dry matter: at least 54 %":               false,
		"Weight: 260 g [Small]":                          false,
		"Weight: 250 g [Large]":                          false,
		"at most 45 %":                                   false,
	} {
		if got := Stands(plain, phrase); got != want {
			t.Errorf("%q stands: %v", phrase, got)
		}
	}
	for _, body := range []string{"%PDF-1.7 at least 45 %", "<doc"} {
		if _, err := Plain([]byte(body)); !errors.Is(err, ErrNoWords) {
			t.Errorf("%q is answered with %v", body, err)
		}
	}
}

// A page whose marks are not all closed is read as a browser would read it.
func TestALoosePageIsRead(t *testing.T) {
	t.Parallel()
	plain, err := Plain([]byte("<!DOCTYPE html><html><script async>if (1 < 2) {}</script><p class=a b>It loses <span class=\"pageno\" id=\"Page_540\">540</span>a <span id=\"p\" class='pagenum'><a id=p5>541</a></span>second &amp; gains none.</h2><br><p>So it is within 10<sup>-15</sup><script>{\"a\": \"By Fran\\u00e7ois.\"}</script>"))
	if err != nil || !Stands(plain, "It loses a second & gains none.") || !Stands(plain, "So it is within 10⁻¹⁵") || !Stands(plain, "By François.") || Stands(plain, "It loses a minute") {
		t.Errorf("read as %q, %v", plain, err)
	}
}

// What is fetched is whole, within bounds and an answer.
func TestWhatIsFetched(t *testing.T) {
	t.Parallel()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/accepted":
			w.WriteHeader(http.StatusAccepted)
		case "/none":
			w.WriteHeader(http.StatusNotFound)
		case "/long":
			_, _ = w.Write([]byte("more than four"))
			return
		}
		_, _ = w.Write([]byte(r.Header.Get(speak)))
	}))
	t.Cleanup(srv.Close)
	from := Asked{Client: srv.Client(), Most: 4}
	for _, path := range []string{"/", "/accepted"} {
		if body, err := from.Bytes(context.Background(), srv.URL+path); err != nil || string(body) != language {
			t.Errorf("%s answered %q, %v", path, body, err)
		}
	}
	for _, link := range []string{srv.URL + "/none", srv.URL + "/long", "http://127.0.0.1:0/", ":"} {
		if _, err := from.Bytes(context.Background(), link); err == nil {
			t.Errorf("%s is no fault", link)
		}
	}
}

// A book typed out for the web has signs of its own: underscores round what was in italics, letters in
// brackets that lead to the transcriber's notes. A letter that a quotation changed stays.
func TestTheSignsOfATranscriber(t *testing.T) {
	plain, err := Plain([]byte("<p>Stir in the _raw_ peanuts and the[G] long red pepper. \"[T]he pan\" is hot.</p>"))
	if err != nil {
		t.Fatal(err)
	}
	for phrase, stands := range map[string]bool{"Stir in the raw peanuts and the long red pepper.": true, "[T]he pan": true, "The pan": false, "Stir in the peanuts": false} {
		if Stands(plain, phrase) != stands {
			t.Errorf("%q stands: %v", phrase, !stands)
		}
	}
}
