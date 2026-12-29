// Package published holds a build to the versions the apps are published at: a tablet never gets a later
// one.
package published

import (
	"errors"
	"fmt"

	"remarkablepro-common/domain/version"
)

// App is an app on the published list, by the name of its folder on the tablet.
type App struct{ ID, Version string }

// ErrLater is a build later than what is published.
var ErrLater = errors.New("later than the published version")

// Allow answers nil where a build of the app id at version may go on a tablet: it is no later than the
// published one. An app not on the list has nothing published to be later than.
func Allow(list []App, id, built string) error {
	if _, err := version.Compare(built, built); err != nil {
		return fmt.Errorf("%s: %w", id, err)
	}
	for _, app := range list {
		if app.ID != id {
			continue
		}
		order, err := version.Compare(built, app.Version)
		if err != nil {
			return fmt.Errorf("%s as published: %w", id, err)
		}
		if order > 0 {
			return fmt.Errorf("%s %s is %w, %s: try a build out at the published version and raise VERSION just before its release",
				id, built, ErrLater, app.Version)
		}
	}
	return nil
}
