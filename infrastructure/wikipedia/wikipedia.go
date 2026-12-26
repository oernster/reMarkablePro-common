// Package wikipedia reads an article from the English Wikipedia: its words
// and the names of its pictures in one request, then each picture's address,
// author and licence as Wikimedia Commons states them.
package wikipedia

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/infrastructure/markup"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/webjson"

	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/article"
)

// API is the wiki's address for programs, whose every answer is of Kind.
const (
	API  = "https://en.wikipedia.org/w/api.php"
	Kind = "application/json"
)

const (
	service = "Wikipedia"
	// revisionForm is the address of one revision for good, short enough for
	// one line of a page.
	revisionForm = "en.wikipedia.org/?oldid=%d"
	// PictureWidth is how wide a copy is asked for: Commons makes copies in a
	// few standard widths, of which this is the one nearest a page's width.
	PictureWidth = 1280
	// filesAtOnce is how many files one request may name.
	filesAtOnce = 50
	// maxBody caps an answer; the longest article measured took 325 KB.
	maxBody = 8 << 20
)

// decodable are the endings of the pictures the app can draw.
var decodable = []string{".jpg", ".jpeg", ".png", ".webp"}

// Source implements the application's Source.
type Source struct {
	client *http.Client
	api    string
	log    logging.Logger
}

// New reads from the wiki whose API is at api.
func New(client *http.Client, api string, log logging.Logger) Source {
	return Source{client: client, api: api, log: log}
}

type parsed struct {
	Error struct{ Code, Info string }
	Parse struct {
		Title      string
		RevID      int64
		Text       string
		Properties map[string]any
	}
}

// Article reads t's article. A title the wiki does not
// have and a page with no words are reading.ErrNoArticle.
func (s Source) Article(ctx context.Context, t article.Topic) (article.Article, error) {
	return s.read(ctx, t, url.Values{"page": {t.Title}, "redirects": {"1"}})
}

// At reads t's article as it stood at a revision, whatever it has become
// since.
func (s Source) At(ctx context.Context, t article.Topic, revision int64) (article.Article, error) {
	return s.read(ctx, t, url.Values{"oldid": {strconv.FormatInt(revision, 10)}})
}

// read reads the page which names.
func (s Source) read(ctx context.Context, t article.Topic, which url.Values) (article.Article, error) {
	which.Set("action", "parse")
	which.Set("prop", "text|revid|properties")
	for _, leftOut := range []string{"disableeditsection", "disablelimitreport", "disabletoc"} {
		which.Set(leftOut, "1")
	}
	var got parsed
	if err := s.ask(ctx, which, &got); err != nil {
		return article.Article{}, err
	}
	if got.Error.Code != "" {
		return article.Article{}, fmt.Errorf("%w: %s: %s", reading.ErrNoArticle, got.Error.Code, got.Error.Info)
	}
	read := parse(got.Parse.Text)
	if read.unwritten > 0 {
		s.log.Printf("article %q: %d equations could not be written", t.Title, read.unwritten)
	}
	a := article.Article{
		Topic: t, Name: got.Parse.Title, Short: property(got.Parse.Properties, "wikibase-shortdesc"),
		Address: fmt.Sprintf(revisionForm, got.Parse.RevID), Revision: got.Parse.RevID, Parts: read.parts,
	}
	if a.Opening() == "" {
		return article.Article{}, fmt.Errorf("%w: the page has no words", reading.ErrNoArticle)
	}
	main := t.Picture
	if main == "" {
		main = property(got.Parse.Properties, "page_image_free")
	}
	a.Main.Name = canonical(main)
	return s.withPictures(ctx, a)
}

func property(properties map[string]any, key string) string {
	s, _ := properties[key].(string)
	return s
}

// withPictures is a with each picture's address, size and credits; a picture
// that cannot be shown is left out.
func (s Source) withPictures(ctx context.Context, a article.Article) (article.Article, error) {
	var names []string
	add := func(name string) {
		if name != "" && !slices.Contains(names, name) {
			names = append(names, name)
		}
	}
	add(a.Main.Name)
	for _, p := range a.Parts {
		add(p.Picture.Name)
	}
	files := map[string]article.Picture{}
	for some := range slices.Chunk(names, filesAtOnce) {
		if err := s.files(ctx, some, []string{canonical(a.Topic.Picture)}, files); err != nil {
			return article.Article{}, err
		}
	}
	a.Main = files[a.Main.Name]
	var parts []article.Part
	for _, p := range a.Parts {
		if name := p.Picture.Name; name != "" {
			caption := p.Picture.Caption
			if p.Picture = files[name]; !p.Picture.Usable() {
				continue
			}
			p.Picture.Caption = caption
		}
		parts = append(parts, p)
	}
	a.Parts = parts
	return a, nil
}

type renamed struct{ From, To string }

type described struct {
	Query struct {
		Normalized []renamed
		Pages      []struct {
			Title     string
			ImageInfo []fileInfo
		}
	}
}

type fileInfo struct {
	ThumbURL                string
	ThumbWidth, ThumbHeight int
	Width, Height           int
	ExtMetadata             metadata
}

// metadata is what a file says of itself. One that says nothing answers with
// an empty list in place of a table.
type metadata map[string]struct{ Value any }

// UnmarshalJSON reads either.
func (m *metadata) UnmarshalJSON(raw []byte) error {
	var none []any
	if json.Unmarshal(raw, &none) == nil && len(none) == 0 {
		return nil
	}
	return json.Unmarshal(raw, (*map[string]struct{ Value any })(m))
}

// files adds to into the pictures named names that can be shown; those chosen
// for a topic were looked at by a person, whatever language their words are in.
func (s Source) files(ctx context.Context, names, chosen []string, into map[string]article.Picture) error {
	titles := make([]string, len(names))
	for i, n := range names {
		titles[i] = "File:" + n
	}
	var got described
	if err := s.ask(ctx, url.Values{
		"action": {"query"}, "prop": {"imageinfo"}, "titles": {strings.Join(titles, "|")},
		"iiprop": {"url|size|extmetadata"}, "iiurlwidth": {strconv.Itoa(PictureWidth)},
		"iiextmetadatafilter": {"LicenseShortName|Artist|NonFree|Categories|ImageDescription"},
	}, &got); err != nil {
		return err
	}
	asked := map[string]string{}
	for _, r := range got.Query.Normalized {
		asked[r.To] = r.From
	}
	for _, f := range got.Query.Pages {
		title := f.Title
		if from, ok := asked[title]; ok {
			title = from
		}
		name := strings.TrimPrefix(title, "File:")
		if len(f.ImageInfo) == 0 {
			continue
		}
		if !slices.Contains(chosen, name) && f.ImageInfo[0].foreign(name) {
			continue
		}
		if pic := f.ImageInfo[0].picture(name); pic.Usable() {
			into[name] = pic
		}
	}
	return nil
}

// said is what the file says of key, nothing when it says nothing.
func (i fileInfo) said(key string) string {
	if v, ok := i.ExtMetadata[key]; ok {
		return fmt.Sprint(v.Value)
	}
	return ""
}

// picture is the file as a picture, not a usable one when it is not free, in
// a form the app cannot draw or larger than it decodes.
func (i fileInfo) picture(name string) article.Picture {
	if _, nonFree := i.ExtMetadata["NonFree"]; nonFree {
		return article.Picture{}
	}
	if _, licensed := i.ExtMetadata["LicenseShortName"]; !licensed {
		return article.Picture{}
	}
	link, err := url.Parse(i.ThumbURL)
	if err != nil || !slices.Contains(decodable, strings.ToLower(path.Ext(link.Path))) {
		return article.Picture{}
	}
	link.RawQuery = "" // where the address was found, of no use to a reader
	w, h := i.ThumbWidth, i.ThumbHeight
	if i.Width < w && !strings.Contains(link.Path, "/thumb/") {
		w, h = i.Width, i.Height // sent as it is, not enlarged
	}
	if w <= 0 || h <= 0 || max(w, h) > picture.MaxSide {
		return article.Picture{}
	}
	p := article.Picture{Name: name, Link: link.String(), Width: w, Height: h, Licence: markup.Fragment(i.said("LicenseShortName"), "")}
	if _, signed := i.ExtMetadata["Artist"]; signed {
		p.Author = once(markup.Fragment(i.said("Artist"), ""))
	}
	return p
}

// once is s, halved when it says the same thing twice, as Commons' template
// for an unknown author does.
func once(s string) string {
	if half := len(s) / 2; half > 0 && strings.TrimSpace(s[:half]) == strings.TrimSpace(s[half:]) {
		return strings.TrimSpace(s[:half])
	}
	return s
}

func (s Source) ask(ctx context.Context, query url.Values, into any) error {
	query.Set("format", "json")
	query.Set("formatversion", "2")
	return webjson.GetWithin(ctx, s.client, service, s.api+"?"+query.Encode(), nil, maxBody, into)
}
