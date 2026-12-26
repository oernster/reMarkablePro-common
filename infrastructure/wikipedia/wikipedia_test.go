package wikipedia

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/article"
)

type logLines struct{ lines []string }

func (l *logLines) Printf(format string, args ...any) {
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

// wiki answers a request by what it asks for: the page, the files or the
// openings.
type wiki struct {
	page, files, openings string
	asked                 []string
}

func (w *wiki) source(t *testing.T, log *logLines) Source {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		w.asked = append(w.asked, q.Get("page")+q.Get("oldid")+q.Get("titles"))
		body := w.page
		switch q.Get("prop") {
		case "imageinfo":
			body = w.files
		case "extracts|pageprops":
			body = w.openings
		}
		if body == "" {
			rw.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = rw.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	return New(srv.Client(), srv.URL, log)
}

func file(name, thumb string, w, h, tw, th int, meta string) string {
	return fmt.Sprintf(`{"title":"File:%s","imageinfo":[{"width":%d,"height":%d,"thumburl":"%s","thumbwidth":%d,"thumbheight":%d,"extmetadata":{%s}}]}`, name, w, h, thumb, tw, th, meta)
}

const (
	free     = `"LicenseShortName":{"value":"CC BY 4.0"},"Artist":{"value":"<a href=\"//x\">A. <b>Maker</b></a>"}`
	thumbs   = "https://example.com/thumb/"
	pageForm = `{"parse":{"title":"%s","revid":7,"text":"%s","properties":{"wikibase-shortdesc":"Measuring device","page_image_free":"Main_one.jpg"}}}`
	pageText = `<p>Words <span class='mwe-math-element'><img></span>.</p><figure><a href='/wiki/File:In_text.png' class='mw-file-description'></a><figcaption>Seen</figcaption></figure><figure><a href='/wiki/File:Fair_use.png' class='mw-file-description'></a></figure>`
)

// An article is read at a revision by that alone.
func TestAnArticleIsReadAtARevision(t *testing.T) {
	t.Parallel()
	w := &wiki{page: fmt.Sprintf(pageForm, "Sample", "<p>Words</p>"), files: `{"query":{"pages":[]}}`}
	a, err := w.source(t, &logLines{}).At(context.Background(), article.Topic{Title: "Sample device"}, 7)
	if err != nil || a.Revision != 7 || a.Opening() != "Words" || w.asked[0] != "7" {
		t.Errorf("%+v, %v, asked for %q", a, err, w.asked)
	}
}

// An article with its revision, its address and its pictures'
// credits; a picture not free is left out.
func TestAnArticleIsRead(t *testing.T) {
	t.Parallel()
	w := &wiki{page: fmt.Sprintf(pageForm, "Sample", pageText), files: `{"query":{"normalized":[{"from":"File:In text.png","to":"File:In Text.png"}],"pages":[` +
		strings.Join([]string{
			file("Main one.jpg", thumbs+"Main_one.jpg/1280px-Main_one.jpg?utm_source=x", 4000, 3000, 1280, 960, free),
			file("In Text.png", "https://example.com/In_text.png", 300, 200, 1280, 853, `"LicenseShortName":{"value":"Public domain"}`),
			file("Fair use.png", thumbs+"f.png", 300, 200, 300, 200, `"NonFree":{"value":"true"},"LicenseShortName":{"value":"Fair use"}`),
		}, ",") + `]}}`}
	log := &logLines{}
	topic := article.Topic{Title: "Sample device", Category: "instruments"}
	a, err := w.source(t, log).Article(context.Background(), topic)
	if err != nil {
		t.Fatal(err)
	}
	if a.Topic != topic || a.Name != "Sample" || a.Short != "Measuring device" || a.Revision != 7 || a.Address != "en.wikipedia.org/?oldid=7" {
		t.Errorf("article %+v", a)
	}
	if want := (article.Picture{Name: "Main one.jpg", Link: thumbs + "Main_one.jpg/1280px-Main_one.jpg", Author: "A. Maker", Licence: "CC BY 4.0", Width: 1280, Height: 960}); a.Main != want {
		t.Errorf("main picture %+v", a.Main)
	}
	if len(a.Parts) != 2 || a.Parts[1].Picture != (article.Picture{Name: "In text.png", Link: "https://example.com/In_text.png", Caption: "Seen", Licence: "Public domain", Width: 300, Height: 200}) {
		t.Errorf("parts %+v", a.Parts)
	}
	if len(w.asked) != 2 || w.asked[1] != "File:Main one.jpg|File:In text.png|File:Fair use.png" {
		t.Errorf("asked for %q", w.asked)
	}
	if len(log.lines) != 1 || !strings.Contains(log.lines[0], "Sample device") {
		t.Errorf("log %q", log.lines)
	}
	topic.Picture = "Chosen_one.jpg"
	if _, err := w.source(t, log).Article(context.Background(), topic); err != nil || !strings.HasPrefix(w.asked[3], "File:Chosen one.jpg|") {
		t.Errorf("a topic naming its picture: %v, asked %q", err, w.asked)
	}
}

// A file that says nothing of itself answers with an empty list: it is left
// out and the article is read all the same.
func TestAFileThatSaysNothingOfItself(t *testing.T) {
	t.Parallel()
	const bare = `{"title":"File:In text.png","imageinfo":[{"width":300,"height":200,"thumburl":"https://example.com/a.png","thumbwidth":300,"thumbheight":200,"extmetadata":[]}]}`
	w := &wiki{page: fmt.Sprintf(pageForm, "Sample", pageText), files: `{"query":{"pages":[` + file("Main one.jpg", thumbs+"m.jpg", 4000, 3000, 1280, 960, free) + "," + bare + `]}}`}
	a, err := w.source(t, &logLines{}).Article(context.Background(), article.Topic{Title: "Sample"})
	if err != nil || !a.Main.Usable() || len(a.Parts) != 1 {
		t.Errorf("%+v: %v", a, err)
	}
	if err := json.Unmarshal([]byte(`["what is this"]`), &metadata{}); err == nil {
		t.Error("a list that says something is read as nothing")
	}
}

// A missing title and a page with no words are no article; a failure
// is a failure.
func TestATopicWithNoArticle(t *testing.T) {
	t.Parallel()
	for name, body := range map[string]string{
		"missing":  `{"error":{"code":"missingtitle","info":"The page does not exist."}}`,
		"no words": fmt.Sprintf(pageForm, "Bare", "<table></table>"),
	} {
		if _, err := (&wiki{page: body}).source(t, &logLines{}).Article(context.Background(), article.Topic{Title: "X"}); !errors.Is(err, reading.ErrNoArticle) {
			t.Errorf("%s: %v", name, err)
		}
	}
	for name, w := range map[string]*wiki{"no page": {}, "no files": {page: fmt.Sprintf(pageForm, "Sample", pageText)}} {
		if _, err := w.source(t, &logLines{}).Article(context.Background(), article.Topic{Title: "X"}); err == nil || errors.Is(err, reading.ErrNoArticle) {
			t.Errorf("%s: %v", name, err)
		}
	}
	bare := &wiki{page: `{"parse":{"title":"Bare","revid":1,"text":"<p>Words.</p>","properties":{}}}`}
	if a, err := bare.source(t, &logLines{}).Article(context.Background(), article.Topic{Title: "Bare"}); err != nil || a.Main.Usable() || len(bare.asked) != 1 {
		t.Errorf("a page with no pictures: %+v, %v, asked %q", a, err, bare.asked)
	}
}

// What cannot be shown is not a usable picture.
func TestAPictureThatCannotBeShown(t *testing.T) {
	t.Parallel()
	meta := map[string]struct{ Value any }{"LicenseShortName": {"CC0"}}
	good := fileInfo{ThumbURL: thumbs + "a.svg.png", ThumbWidth: 1280, ThumbHeight: 900, Width: 100, Height: 70, ExtMetadata: meta}
	if p := good.picture("A"); !p.Usable() || p.Width != 1280 {
		t.Errorf("a drawing made larger: %+v", p)
	}
	for name, change := range map[string]func(*fileInfo){
		"no licence": func(f *fileInfo) { f.ExtMetadata = nil },
		"moving":     func(f *fileInfo) { f.ThumbURL = thumbs + "a.gif" },
		"too tall":   func(f *fileInfo) { f.ThumbHeight = 5000 },
		"no size":    func(f *fileInfo) { f.ThumbHeight = 0 },
		"no address": func(f *fileInfo) { f.ThumbURL = "%zz" },
	} {
		f := good
		change(&f)
		if p := f.picture("A"); p.Usable() {
			t.Errorf("%s: %+v", name, p)
		}
	}
	if got := once("Unknown authorUnknown author"); got != "Unknown author" {
		t.Errorf("an author said twice: %q", got)
	}
}

// The list check names what is wrong with each topic.
func TestTheSurveyNamesWhatIsWrong(t *testing.T) {
	t.Parallel()
	w := &wiki{
		openings: `{"query":{"redirects":[{"from":"Old","to":"New"}],"pages":[
{"title":"Good","extract":"Words.","pageprops":{"wikibase-shortdesc":"S","page_image_free":"Good.jpg"}},
{"title":"New","extract":"Words.","pageprops":{"wikibase-shortdesc":"S","page_image_free":"Small.jpg"}},
{"title":"Many","extract":"","pageprops":{"disambiguation":""}},{"title":"Gone","missing":true}]}}`,
		files: `{"query":{"pages":[` + file("Good.jpg", thumbs+"g.jpg", 4000, 3000, 1280, 960, free) + `,` + file("Small.jpg", "https://example.com/s.jpg", 200, 100, 1280, 640, free) + `,{"title":"File:Lost.jpg"}]}}`,
	}
	var topics []article.Topic
	for _, title := range []string{"Good", "Old", "Many", "Gone"} {
		topics = append(topics, article.Topic{Title: title})
	}
	got, err := w.source(t, &logLines{}).Survey(context.Background(), topics)
	if err != nil || len(got) != 3 {
		t.Fatalf("found %+v, %v", got, err)
	}
	for i, want := range [][]string{
		{"now titled New", "a small picture"},
		{"a list of meanings", "no opening", "no short description", "no picture the app can show"},
		{"no article", "no picture the app can show"},
	} {
		if !slices.Equal(got[i].Wrong, want) {
			t.Errorf("%s: %q", got[i].Topic.Title, got[i].Wrong)
		}
	}
	if _, err := (&wiki{}).source(t, &logLines{}).Survey(context.Background(), topics); err == nil {
		t.Error("a failed survey said nothing")
	}
	w.files = ""
	if _, err := w.source(t, &logLines{}).Survey(context.Background(), topics); err == nil {
		t.Error("a survey with no picture answer said nothing")
	}
}
