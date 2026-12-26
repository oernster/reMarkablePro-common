package wikipedia

import (
	"context"
	"net/url"
	"slices"
	"strings"

	"remarkablepro-common/domain/article"
)

// titlesAtOnce is how many openings one request gives.
const titlesAtOnce = 20

// NarrowPicture is the width under which a main picture is too small to fill
// its place on the front page.
const NarrowPicture = 400

// Finding is what is wrong with a topic of the lists.
type Finding struct {
	Topic article.Topic
	Wrong []string
}

type surveyed struct {
	Query struct {
		Normalized, Redirects []renamed
		Pages                 []openingPage
	}
}

type openingPage struct {
	Title     string
	Missing   bool
	Extract   string
	PageProps map[string]any
}

// Survey checks topics against the wiki, many to a
// request: each has an article of its own under that very title, with an
// opening, a short description and a main picture the app can show large.
func (s Source) Survey(ctx context.Context, topics []article.Topic) ([]Finding, error) {
	var out []Finding
	for some := range slices.Chunk(topics, titlesAtOnce) {
		found, err := s.surveyed(ctx, some)
		if err != nil {
			return out, err
		}
		out = append(out, found...)
	}
	return out, nil
}

func (s Source) surveyed(ctx context.Context, topics []article.Topic) ([]Finding, error) {
	titles := make([]string, len(topics))
	for i, t := range topics {
		titles[i] = t.Title
	}
	var got surveyed
	if err := s.ask(ctx, url.Values{
		"action": {"query"}, "prop": {"extracts|pageprops"}, "titles": {strings.Join(titles, "|")}, "redirects": {"1"},
		"exintro": {"1"}, "explaintext": {"1"}, "exlimit": {"max"}, "ppprop": {"wikibase-shortdesc|page_image_free|disambiguation"},
	}, &got); err != nil {
		return nil, err
	}
	moved := map[string]string{}
	for _, r := range append(got.Query.Normalized, got.Query.Redirects...) {
		moved[r.From] = r.To
	}
	wrong := make([][]string, len(topics))
	pictures := make([]string, len(topics))
	var chosen []string
	for i, t := range topics {
		note := func(s string) { wrong[i] = append(wrong[i], s) }
		title := t.Title
		if to, ok := moved[title]; ok {
			note("now titled " + to)
			title = to
		}
		at := slices.IndexFunc(got.Query.Pages, func(p openingPage) bool { return p.Title == title })
		if at < 0 || got.Query.Pages[at].Missing {
			note("no article")
			continue
		}
		page := got.Query.Pages[at]
		if _, ok := page.PageProps["disambiguation"]; ok {
			note("a list of meanings")
		}
		if strings.TrimSpace(page.Extract) == "" {
			note("no opening")
		}
		if property(page.PageProps, "wikibase-shortdesc") == "" {
			note("no short description")
		}
		if pictures[i] = canonical(t.Picture); pictures[i] == "" {
			pictures[i] = canonical(property(page.PageProps, "page_image_free"))
		} else {
			chosen = append(chosen, pictures[i])
		}
	}
	files := map[string]article.Picture{}
	if err := s.files(ctx, slices.DeleteFunc(slices.Clone(pictures), func(n string) bool { return n == "" }), chosen, files); err != nil {
		return nil, err
	}
	var out []Finding
	for i, t := range topics {
		switch p := files[pictures[i]]; {
		case !p.Usable():
			wrong[i] = append(wrong[i], "no picture the app can show")
		case p.Width < NarrowPicture:
			wrong[i] = append(wrong[i], "a small picture")
		}
		if len(wrong[i]) > 0 {
			out = append(out, Finding{Topic: t, Wrong: wrong[i]})
		}
	}
	return out, nil
}
