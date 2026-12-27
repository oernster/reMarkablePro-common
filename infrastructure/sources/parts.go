package sources

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"remarkablepro-common/infrastructure/answers"
	"remarkablepro-common/infrastructure/pace"
)

// Part is one thing that a command which makes an app's data can do alone; it answers what it
// has done.
type Part struct {
	Name string
	Do   func(context.Context) (told string, err error)
}

// Run does the part called only, every one in its order where that is empty.
func Run(ctx context.Context, parts []Part, only string, tell func(string)) error {
	done := 0
	var names []string
	for _, one := range parts {
		names = append(names, one.Name)
		if only != "" && only != one.Name {
			continue
		}
		told, err := one.Do(ctx)
		if err != nil {
			return fmt.Errorf("%s:\n%w", one.Name, err)
		}
		tell(told)
		done++
	}
	if done == 0 {
		return fmt.Errorf("there is no part called %q, only %s", only, strings.Join(names, ", "))
	}
	return nil
}

// Clients are those a command asks the sites with: every answer is kept in Folder, so a second
// run asks for nothing. With Still no site is asked at all.
type Clients struct {
	Folder string
	Still  bool
	Paced  *pace.Pacer
}

// For is the client for a kind of site, which is the one the pace knows it by.
func (c Clients) For(kind string) *http.Client {
	var next http.RoundTripper = silence{c.Folder}
	if !c.Still {
		next = c.Paced.Client(kind).Transport
	}
	return &http.Client{Transport: answers.Kept{Folder: c.Folder, Next: next}}
}

// silence sends nothing.
type silence struct{ folder string }

// RoundTrip refuses every request.
func (s silence) RoundTrip(req *http.Request) (*http.Response, error) {
	return nil, fmt.Errorf("%s is not in %s", req.URL, s.folder)
}
