package pace

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"remarkablepro-common/application/reading"
)

var rules = Rules{Gap: 2 * time.Second, Limit: 5 * time.Second, Patience: time.Minute, Rest: 30 * time.Minute}

// clock is a time that moves only by being waited for or set.
type clock struct {
	now    time.Time
	waited []time.Duration
}

func (c *clock) Now() time.Time { return c.now }

func (c *clock) Wait(_ context.Context, d time.Duration) error {
	c.waited = append(c.waited, d)
	c.now = c.now.Add(d)
	return nil
}

type reply struct {
	status int
	kind   string
	after  string
}

// server answers each request with the next reply, the last one for ever.
func server(t *testing.T, replies ...reply) (*httptest.Server, *[]string) {
	t.Helper()
	agents := &[]string{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		re := replies[min(len(*agents), len(replies)-1)]
		*agents = append(*agents, r.Header.Get("User-Agent"))
		w.Header().Set("Content-Type", re.kind)
		if re.after != "" {
			w.Header().Set("Retry-After", re.after)
		}
		w.WriteHeader(re.status)
		_, _ = io.WriteString(w, "body")
	}))
	t.Cleanup(srv.Close)
	return srv, agents
}

func ask(c *http.Client, address string) error {
	resp, err := c.Get(address)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, err = io.ReadAll(resp.Body)
	return err
}

// Two clients of one pacer start two seconds apart at one host;
// every request names the app.
func TestRequestsToOneHostArePartedByTheGap(t *testing.T) {
	t.Parallel()
	srv, agents := server(t, reply{status: 200, kind: "application/json; charset=utf-8"}, reply{status: 200, kind: "image/png"}, reply{status: 404, kind: "text/html"})
	c := &clock{now: time.Unix(1000, 0)}
	p := New(http.DefaultTransport, rules, c, "App/1 (reader)")
	words, pictures := p.Client("application/json"), p.Client("image/")
	if err := errors.Join(ask(words, srv.URL), ask(pictures, srv.URL)); err != nil {
		t.Fatal(err)
	}
	c.now = c.now.Add(time.Minute)
	if err := ask(words, srv.URL); err != nil {
		t.Fatalf("a missing page is an answer, not a refusal: %v", err)
	}
	if len(c.waited) != 1 || c.waited[0] != rules.Gap {
		t.Errorf("waited %v", c.waited)
	}
	if len(*agents) != 3 || (*agents)[0] != "App/1 (reader)" {
		t.Errorf("agents %q", *agents)
	}
}

// After each kind of refusal the host is not asked again until
// it has rested.
func TestARefusalIsLeftAlone(t *testing.T) {
	t.Parallel()
	for name, r := range map[string]reply{"too many": {429, "application/json", ""}, "busy": {503, "text/html", "soon"}, "another kind": {200, "text/html", ""}} {
		srv, agents := server(t, r, reply{status: 200, kind: "application/json"})
		c := &clock{now: time.Unix(1000, 0)}
		words := New(http.DefaultTransport, rules, c, "App").Client("application/json")
		if err := ask(words, srv.URL); !errors.Is(err, reading.ErrRefused) {
			t.Errorf("%s: %v", name, err)
		}
		c.now = c.now.Add(rules.Rest - time.Second)
		if err := ask(words, srv.URL); !errors.Is(err, reading.ErrRefused) || len(*agents) != 1 {
			t.Errorf("%s: asked %d times while resting: %v", name, len(*agents), err)
		}
		c.now = c.now.Add(time.Second)
		if err := ask(words, srv.URL); err != nil || len(*agents) != 2 {
			t.Errorf("%s: after resting: %v", name, err)
		}
	}
}

// A short wait the host names is waited out, then the request is
// sent again; a host that goes on naming it is left alone, as is one naming a
// long wait, for as long as it says.
func TestAShortWaitIsWaitedOut(t *testing.T) {
	t.Parallel()
	const kind = "application/json"
	busy, good := reply{429, "text/plain", "8"}, reply{status: 200, kind: kind}
	srv, agents := server(t, busy, good)
	c := &clock{now: time.Unix(1000, 0)}
	if err := ask(New(http.DefaultTransport, rules, c, "App").Client(kind), srv.URL); err != nil || len(*agents) != 2 || c.waited[0] != 8*time.Second {
		t.Errorf("asked %d times, waited %v: %v", len(*agents), c.waited, err)
	}
	for name, r := range map[string]struct {
		reply reply
		asked int
		rests time.Duration
	}{"goes on": {busy, asks, rules.Rest}, "long": {reply{429, kind, "7200"}, 1, 2 * time.Hour}, "for ever": {reply{429, kind, "999999999"}, 1, longestRest}} {
		srv, agents := server(t, r.reply)
		c := &clock{now: time.Unix(1000, 0)}
		words := New(http.DefaultTransport, rules, c, "App").Client(kind)
		if err := ask(words, srv.URL); !errors.Is(err, reading.ErrRefused) || len(*agents) != r.asked {
			t.Errorf("%s: asked %d times: %v", name, len(*agents), err)
		}
		c.now = c.now.Add(r.rests - time.Second)
		if _ = ask(words, srv.URL); len(*agents) != r.asked {
			t.Errorf("%s: asked again before %v", name, r.rests)
		}
		c.now = c.now.Add(time.Second)
		if _ = ask(words, srv.URL); len(*agents) == r.asked {
			t.Errorf("%s: not asked again after %v", name, r.rests)
		}
	}
}

// A server that never answers is given up on, as is one that
// stops in the middle; so is waiting once the caller stops.
func TestASilentServerIsGivenUpOn(t *testing.T) {
	t.Parallel()
	hold := make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/half" {
			w.Header().Set("Content-Type", "image/png")
			w.WriteHeader(http.StatusOK)
			w.(http.Flusher).Flush()
		}
		<-hold
	}))
	t.Cleanup(srv.Close)
	t.Cleanup(func() { close(hold) })
	short := Rules{Gap: time.Millisecond, Limit: 50 * time.Millisecond, Rest: time.Minute}
	pictures := New(http.DefaultTransport, short, SystemClock{}, "App").Client("image/")
	for _, path := range []string{"/none", "/half"} {
		if err := ask(pictures, srv.URL+path); !errors.Is(err, context.DeadlineExceeded) {
			t.Errorf("%s: %v", path, err)
		}
	}
	slow := New(http.DefaultTransport, Rules{Gap: time.Hour, Limit: short.Limit}, SystemClock{}, "App").Client("image/")
	_ = ask(slow, srv.URL+"/half")
	ctx, stop := context.WithTimeout(context.Background(), short.Limit)
	defer stop()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, srv.URL, nil)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := slow.Do(req); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("waiting for a turn: %v", err)
	}
}
