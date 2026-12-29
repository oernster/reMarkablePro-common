// Package publishedlist reads the list of the apps as published, the one InkFoundry installs from.
package publishedlist

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"remarkablepro-common/application/published"
	"remarkablepro-common/infrastructure/webjson"
)

// Address is where the list is.
const Address = "https://paperdev.ink/inkfoundry/catalogue.json"

const (
	service = "the published list"
	// format is the one form of the list this reads.
	format = 1
	// most caps the list, which holds an icon of each app.
	most = 8 << 20
)

// ErrList is a list that says nothing usable.
var ErrList = errors.New("not the list expected")

// Read is the apps on the list at address.
func Read(ctx context.Context, client *http.Client, address string) ([]published.App, error) {
	var list struct {
		Format int             `json:"format"`
		Apps   []published.App `json:"apps"`
	}
	if err := webjson.GetWithin(ctx, client, service, address, http.Header{"Cache-Control": {"no-cache"}}, most, &list); err != nil {
		return nil, err
	}
	if list.Format != format || len(list.Apps) == 0 {
		return nil, fmt.Errorf("%s: %w: format %d, %d apps", service, ErrList, list.Format, len(list.Apps))
	}
	return list.Apps, nil
}
