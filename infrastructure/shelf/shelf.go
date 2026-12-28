// Package shelf puts together how an app reads Wikipedia: its articles and
// their pictures fetched at the network's pace and kept in one folder.
package shelf

import (
	"net/http"
	"path/filepath"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/reading"
	"remarkablepro-common/infrastructure/kept"
	"remarkablepro-common/infrastructure/library"
	"remarkablepro-common/infrastructure/pace"
	"remarkablepro-common/infrastructure/picture"
	"remarkablepro-common/infrastructure/wikipedia"
)

const (
	articlesDir = "articles"
	picturesDir = "pictures"
	pictureKind = "image/"
)

// Open keeps articles under folder, asking for others as agent.
func Open(folder, agent string, log logging.Logger) reading.Stock {
	stock, _ := OpenAsking(folder, agent, log)
	return stock
}

// OpenAsking is Open for an app that asks Wikipedia for more than its articles: asking is the
// client for that, which waits its turn with the fetching of them.
func OpenAsking(folder, agent string, log logging.Logger) (stock reading.Stock, asking *http.Client) {
	paced := pace.New(http.DefaultTransport, pace.Rules{
		Gap: reading.FetchGap, Limit: reading.FetchTimeout, Patience: reading.FetchPatience, Rest: reading.RetryAfter,
	}, pace.SystemClock{}, agent)
	asking = paced.Client(wikipedia.Kind)
	return reading.Stock{
		Source:   wikipedia.New(asking, wikipedia.API, log),
		Library:  library.Open(filepath.Join(folder, articlesDir), log),
		Pictures: kept.New(filepath.Join(folder, picturesDir), picture.New(paced.Client(pictureKind)), picture.Standard(), log),
		Log:      log,
	}, asking
}
