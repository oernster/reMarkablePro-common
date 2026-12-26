// Package wikibox reads the wikitext of Wikipedia's articles at recorded revisions:
// its templates, its boxes of figures and its sentences. An app's own packer makes
// its figures from what is read here.
package wikibox

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"remarkablepro-common/infrastructure/webjson"
)

// ErrSource is a source that does not hold what is looked for in it.
var ErrSource = errors.New("not as expected")

const (
	service = "Wikipedia"
	// atOnce is how many revisions one request asks for.
	atOnce = 20
	// most is the largest answer read.
	most = 4 << 20
	ten  = 10
)

// Pages are the wikitexts of some pages, each at its revision, by their titles.
func Pages(ctx context.Context, client *http.Client, api string, revisions map[string]int64) (map[string]string, error) {
	var ids []string
	for _, id := range revisions {
		ids = append(ids, strconv.FormatInt(id, ten))
	}
	slices.Sort(ids)
	out := map[string]string{}
	for some := range slices.Chunk(ids, atOnce) {
		var got struct {
			Query struct {
				Pages []struct {
					Title     string
					Revisions []struct {
						Revid int64
						Slots struct{ Main struct{ Content string } }
					}
				}
			}
		}
		query := url.Values{
			"action": {"query"}, "prop": {"revisions"}, "rvprop": {"content|ids"}, "rvslots": {"main"},
			"format": {"json"}, "formatversion": {"2"}, "revids": {strings.Join(some, "|")},
		}
		if err := webjson.GetWithin(ctx, client, service, api+"?"+query.Encode(), nil, most, &got); err != nil {
			return nil, err
		}
		for _, p := range got.Query.Pages {
			for _, r := range p.Revisions {
				if revisions[p.Title] == r.Revid {
					out[p.Title] = r.Slots.Main.Content
				}
			}
		}
	}
	for title := range revisions {
		if out[title] == "" {
			return nil, fmt.Errorf("%w: no revision %d of %s", ErrSource, revisions[title], title)
		}
	}
	return out, nil
}
