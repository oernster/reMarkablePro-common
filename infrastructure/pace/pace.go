// Package pace is how the app asks the web for anything: one request at a
// time to each host, their starts parted by a gap, each given up after a
// time limit; a host that asks for a short wait gets it, one that refuses is
// left alone for a while.
package pace

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"remarkablepro-common/application/reading"
)

// Rules are the pace: Gap between two starts, Limit on each request and Rest
// after a refusal. A wait of up to Patience that a host names is waited out.
type Rules struct{ Gap, Limit, Patience, Rest time.Duration }

const (
	// asks is how many times one request is sent to a host that keeps naming
	// a short wait.
	asks = 3
	// longestRest caps the wait a host may name: the number is foreign input.
	longestRest = 24 * time.Hour
)

// Clock tells the time and waits; Wait gives up when ctx ends.
type Clock interface {
	Now() time.Time
	Wait(ctx context.Context, d time.Duration) error
}

// Pacer holds every host to the rules.
type Pacer struct {
	base  http.RoundTripper
	rules Rules
	clock Clock
	agent string

	mu    sync.Mutex
	hosts map[string]*host
}

// host is one source: turn holds a token while a request to it is under way.
type host struct {
	turn chan struct{}
	// next is when the next request may start; rested when a host that
	// refused may be asked again, by the clock alone (Round), which goes on
	// while the tablet sleeps.
	next, rested time.Time
}

// New paces requests sent through base, each naming the app as agent.
func New(base http.RoundTripper, rules Rules, clock Clock, agent string) *Pacer {
	return &Pacer{base: base, rules: rules, clock: clock, agent: agent, hosts: map[string]*host{}}
}

// Client asks for one kind of answer, the start of its content type; an
// answer of another kind counts as a refusal. Every client of one Pacer
// shares its turns.
func (p *Pacer) Client(kind string) *http.Client {
	return &http.Client{Transport: transport{p, kind}}
}

func (p *Pacer) host(name string) *host {
	p.mu.Lock()
	defer p.mu.Unlock()
	h := p.hosts[name]
	if h == nil {
		h = &host{turn: make(chan struct{}, 1)}
		p.hosts[name] = h
	}
	return h
}

type transport struct {
	p    *Pacer
	kind string
}

// RoundTrip sends req in its host's turn. The time limit starts with the
// request, not with the wait for its turn; it covers the body too.
func (t transport) RoundTrip(req *http.Request) (*http.Response, error) {
	h := t.p.host(req.URL.Host)
	select {
	case h.turn <- struct{}{}:
	case <-req.Context().Done():
		return nil, req.Context().Err()
	}
	defer func() { <-h.turn }()

	now := t.p.clock.Now()
	if now.Before(h.rested) {
		return nil, fmt.Errorf("%w: %s is left alone until %s", reading.ErrRefused, req.URL.Host, h.rested.Format(time.TimeOnly))
	}
	for left := asks - 1; ; left-- {
		resp, wait, err := t.send(req, h)
		if !errors.Is(err, reading.ErrRefused) {
			return resp, err
		}
		if left > 0 && wait > 0 && wait <= t.p.rules.Patience {
			h.next = t.p.clock.Now().Add(max(wait, t.p.rules.Gap))
			continue
		}
		h.rested = t.p.clock.Now().Round(0).Add(max(wait, t.p.rules.Rest))
		return nil, err
	}
}

// send sends req once, when h's gap has passed. A refusal is an error wrapping
// ErrRefused, with the wait the host named, if any.
func (t transport) send(req *http.Request, h *host) (*http.Response, time.Duration, error) {
	if wait := h.next.Sub(t.p.clock.Now()); wait > 0 {
		if err := t.p.clock.Wait(req.Context(), wait); err != nil {
			return nil, 0, err
		}
	}
	h.next = t.p.clock.Now().Add(t.p.rules.Gap)

	ctx, stop := context.WithTimeout(req.Context(), t.p.rules.Limit)
	sent := req.Clone(ctx)
	sent.Header.Set("User-Agent", t.p.agent)
	resp, err := t.p.base.RoundTrip(sent)
	if err != nil {
		stop()
		return nil, 0, err
	}
	if why := t.refusal(resp); why != "" {
		stop()
		resp.Body.Close()
		return nil, named(resp.Header.Get("Retry-After")), fmt.Errorf("%w: %s answered %s", reading.ErrRefused, req.URL.Host, why)
	}
	resp.Body = body{resp.Body, stop}
	return resp, 0, nil
}

// named is the wait a Retry-After header gives in seconds, 0 for none.
func named(header string) time.Duration {
	seconds, err := strconv.Atoi(header)
	if err != nil || seconds <= 0 {
		return 0
	}
	return time.Duration(min(seconds, int(longestRest/time.Second))) * time.Second
}

// refusal says how resp refuses, empty when it does not.
func (t transport) refusal(resp *http.Response) string {
	switch resp.StatusCode {
	case http.StatusTooManyRequests, http.StatusServiceUnavailable:
		return resp.Status
	case http.StatusOK:
		if kind := resp.Header.Get("Content-Type"); !strings.HasPrefix(kind, t.kind) {
			return fmt.Sprintf("%q instead of %q", kind, t.kind)
		}
	}
	return ""
}

// body ends the request's time limit once it is closed.
type body struct {
	io.ReadCloser
	stop context.CancelFunc
}

func (b body) Close() error {
	defer b.stop()
	return b.ReadCloser.Close()
}

// SystemClock is the real one.
type SystemClock struct{}

// Now is the time now.
func (SystemClock) Now() time.Time { return time.Now() }

// Wait waits for d, less when ctx ends.
func (SystemClock) Wait(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
