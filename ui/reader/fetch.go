package reader

import (
	"context"
	"errors"
	"fmt"

	"remarkablepro-common/application/logging"
	"remarkablepro-common/application/reading"
	"remarkablepro-common/domain/article"
)

// What is said where an article was asked for, while it is being had and when
// it cannot be.
const (
	SaysFetching = "Fetching the article"
	SaysOffline  = "Needs Wi-Fi the first time"
	SaysRefused  = "Wikipedia is busy; try again later"
	SaysNone     = "Wikipedia has no such article"
)

// Fetcher has the article last asked for fetched beside an app's run loop,
// then its pictures, so it can be read whole with the network off. Only the
// loop's goroutine calls it.
type Fetcher struct {
	stock reading.Stock
	awake func() (release func())
	log   logging.Logger

	title, says string
	// fetched has room for every answer about the article last asked for, so the
	// work never waits for a loop that is busy with another screen.
	fetched chan Fetched
	// leave gives up the article before, whose pictures may still be coming.
	leave context.CancelFunc
}

// Fetched is an answer for Took. Fault is a panic the work stopped on.
type Fetched struct {
	Title string
	err   error
	Fault string
}

// Outcome is what an answer comes to.
type Outcome int

const (
	// Stale is the answer about an article since given up: nothing changes.
	Stale Outcome = iota
	// Failed is an article that could not be had, for the reason Says gives.
	Failed
	// Ready is an article kept, ready to open.
	Ready
	// Faulted is a panic beside the loop, told by Fault.
	Faulted
)

// mostAnswers are given about one article: how fetching it went, then a panic
// among its pictures.
const mostAnswers = 2

// NewFetcher fetches into stock, keeping the tablet awake meanwhile.
func NewFetcher(stock reading.Stock, awake func() (release func()), log logging.Logger) *Fetcher {
	return &Fetcher{stock: stock, awake: awake, log: log, leave: func() {}}
}

// Ask has the article titled title fetched, giving up the one before; one
// being fetched already goes on.
func (f *Fetcher) Ask(ctx context.Context, title string) {
	if f.Says(title) == SaysFetching {
		return
	}
	f.leave()
	f.title, f.says = title, SaysFetching
	f.fetched = make(chan Fetched, mostAnswers)
	ctx, f.leave = context.WithCancel(ctx)
	go f.fetch(ctx, title, f.fetched)
}

// fetch runs beside the loop and touches only the ports.
func (f *Fetcher) fetch(ctx context.Context, title string, to chan<- Fetched) {
	defer f.awake()()
	answer := func(got Fetched) {
		got.Title = title
		select {
		case to <- got:
		case <-ctx.Done():
		}
	}
	defer func() {
		if p := recover(); p != nil {
			answer(Fetched{Fault: fmt.Sprint(p)})
		}
	}()
	topic := article.Topic{Title: title}
	err := f.stock.Fetch(ctx, topic)
	answer(Fetched{err: err})
	if err == nil {
		f.stock.Bodies(ctx, []article.Topic{topic})
	}
}

// Fetched answers once for the article last asked for; hand it to Took. Ask for
// it anew each time round the loop.
func (f *Fetcher) Fetched() <-chan Fetched { return f.fetched }

// Took is what an answer comes to; a failure is logged.
func (f *Fetcher) Took(got Fetched) Outcome {
	switch {
	case got.Fault != "":
		f.title, f.says = "", ""
		return Faulted
	case got.Title != f.title:
		return Stale
	case got.err != nil:
		f.log.Printf("article %q: %v", got.Title, got.err)
		f.says = whyNot(got.err)
		return Failed
	}
	f.says = ""
	return Ready
}

func whyNot(err error) string {
	switch {
	case errors.Is(err, reading.ErrNoArticle):
		return SaysNone
	case errors.Is(err, reading.ErrRefused):
		return SaysRefused
	case errors.Is(err, reading.ErrNotKept):
		return reading.SaysNotKept
	}
	return SaysOffline
}

// Says is what to say of the article titled title; nothing when there is
// nothing to.
func (f *Fetcher) Says(title string) string {
	if title != f.title {
		return ""
	}
	return f.says
}

// Forget drops what is said of an article that could not be had.
func (f *Fetcher) Forget() {
	if f.says != SaysFetching {
		f.title, f.says = "", ""
	}
}
