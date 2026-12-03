package agreement

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jay-aye-see-kay/digital-twins/internal/ratelimit"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/clock"
	"github.com/jay-aye-see-kay/digital-twins/internal/rng"
	"github.com/jay-aye-see-kay/digital-twins/internal/server"
	"github.com/jay-aye-see-kay/digital-twins/internal/twin"
	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// env is the base world behind the real HTTP server, on a manual clock so a
// test decides when time moves. Everything the tests do to it, they do over
// HTTP: reads over REST and GraphQL, writes through the /_twin control plane.
//
// The requests go to the server's handler in process, not over a socket: the
// handler (routing, authentication, faults, rate limits, both APIs) is the
// whole of what is compared, and a loopback round trip cost more than the
// twin's own work, half of every test's time (card 055).
type env struct {
	t *testing.T
	h http.Handler
}

// origin is where the server is reached: the host REST's Link headers and
// API URLs name.
const origin = "http://127.0.0.1:8090"

// epoch is where the clock starts: after the base world's last event
// (2025-04-15), so the whole seed is visible and a test's events come later.
func epoch() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }

func newEnv(t *testing.T) *env {
	t.Helper()
	return newEnvFor(t, t)
}

// newEnvFor is newEnv reporting a failure to t, with the twin closed when
// owner (t or a test it runs under) is done.
func newEnvFor(t, owner *testing.T) *env {
	t.Helper()
	clk, err := clock.NewManual(epoch())
	if err != nil {
		t.Fatal(err)
	}
	tw, err := twin.New(twin.Config{
		Clock: clk, Rand: rng.New(1), Seed: bytes.NewReader(world.BaseJSONL()),
		// The tests read the whole world through both APIs as every viewer,
		// far more than GitHub allows in the hour the clock never leaves;
		// TestRateLimitAgrees and the rest and graphql packages test budgets.
		RateLimits: ratelimit.Raised(1 << 30),
	})
	if err != nil {
		t.Fatal(err)
	}
	h, err := server.New(tw)
	if err != nil {
		t.Fatal(err)
	}
	owner.Cleanup(func() {
		if err := tw.Close(); err != nil {
			owner.Error(err)
		}
	})
	return &env{t: t, h: h}
}

// twins lends out twins of the base world, each after the first n of a list
// of steps, so that a comparison borrows a twin instead of building one.
// Building a twin replays the whole seed, and once there were a twin for
// each entity and each change test that was a fifth of the time (card 055).
// A comparison only reads, which changes nothing it or a later one compares
// (budgets are raised, the clock is manual), so a returned twin is as good
// as a new one. Twins only move forward: one after n steps that is wanted
// after more makes the steps it lacks, as the owning test's subtest.
type twins struct {
	owner *testing.T
	steps []step

	mu   sync.Mutex
	idle map[int][]*env // by the number of steps made
	cast map[int]cast   // who and what exists after n steps
}

func newTwins(t *testing.T, steps []step) *twins {
	t.Helper()
	return &twins{owner: t, steps: steps, idle: map[int][]*env{}, cast: map[int]cast{}}
}

// borrow returns a twin after n steps for t to use alone until it gives it
// back, and the cast then. It takes an idle one after n steps or, failing
// that, the furthest along of those after fewer, and makes the rest; or it
// builds one.
func (p *twins) borrow(t *testing.T, n int) (*env, cast) {
	t.Helper()
	p.mu.Lock()
	var en *env
	at := 0
	for j := n; j >= 0 && en == nil; j-- {
		if l := p.idle[j]; len(l) > 0 {
			en, at = l[len(l)-1], j
			p.idle[j] = l[:len(l)-1]
		}
	}
	p.mu.Unlock()
	if en == nil {
		en = newEnvFor(t, p.owner)
	}
	en = en.with(t)
	for _, s := range p.steps[at:n] {
		s.change(en)
	}
	p.mu.Lock()
	c, ok := p.cast[n]
	p.mu.Unlock()
	if !ok {
		c = readCast(en)
		p.mu.Lock()
		p.cast[n] = c
		p.mu.Unlock()
	}
	return en, c
}

// giveBack makes a borrowed twin, after n steps, idle again.
func (p *twins) giveBack(en *env, n int) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.idle[n] = append(p.idle[n], en)
}

// response is one HTTP response, body decoded as JSON if it is.
type response struct {
	status int
	header http.Header
	raw    string
	body   any
}

// send makes a request as a viewer (an empty token is anonymous), without
// following redirects: a 302 is an answer, not a detour. It is served as
// net/http's server would serve it (httptest.NewRequest gives the request
// its RequestURI, Host and a client address), straight into a recorder.
func (c *client) send(method, path, token, version, body string) response {
	t := c.t
	t.Helper()
	// Not t.Context(): parallel subtests outlive the test that made the env.
	req := httptest.NewRequestWithContext(context.WithoutCancel(t.Context()), method, origin+path, strings.NewReader(body))
	req.RemoteAddr = "127.0.0.1:50000"
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if version != "" {
		req.Header.Set("X-Github-Api-Version", version)
	}
	rec := httptest.NewRecorder()
	c.h.ServeHTTP(rec, req)
	data := rec.Body.Bytes()
	out := response{status: rec.Code, header: rec.Result().Header, raw: string(data)}
	if err := json.Unmarshal(data, &out.body); err != nil {
		out.body = nil
	}
	return out
}

// control sends a /_twin request and fails the test unless it succeeds.
func (e *env) control(method, path, body string) response {
	e.t.Helper()
	r := e.client(e.t, "", 0).send(method, path, "", "", body)
	if r.status != http.StatusOK {
		e.t.Fatalf("%s %s: %d %s", method, path, r.status, r.raw)
	}
	return r
}

// appendEvents appends JSONL events through POST /_twin/events. The clock
// stamps any line that has no "at".
func (e *env) appendEvents(jsonl string) {
	e.t.Helper()
	e.control(http.MethodPost, "/_twin/events", jsonl)
}

// advance moves the clock forward by d (whole seconds).
func (e *env) advance(d time.Duration) {
	e.t.Helper()
	e.control(http.MethodPost, "/_twin/clock", fmt.Sprintf(`{"advance": %q}`, d.String()))
}

// client reads the twin over REST and GraphQL, asking for pages of pageSize
// (so a list that fits one page at 100 is many at 1) and, for REST, the API
// version given (empty is GitHub's default).
type client struct {
	*env
	t        *testing.T
	version  string
	pageSize int
}

func (e *env) client(t *testing.T, version string, pageSize int) *client {
	t.Helper()
	return &client{env: e, t: t, version: version, pageSize: pageSize}
}

// get is a REST read as a viewer.
func (c *client) get(v world.Viewer, path string) response {
	c.t.Helper()
	return c.send(http.MethodGet, path, v.Token, c.version, "")
}

// getPages reads a REST list, following Link rel="next" as a consumer does,
// and returns the response of the first page (or the first failure) and every
// element. key names the array inside an object body (the installation's
// repositories); empty means the body is the array.
func (c *client) getPages(v world.Viewer, path, key string) (response, []any) {
	c.t.Helper()
	path = strings.TrimRight(path, "?&")
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	next := fmt.Sprintf("%s%sper_page=%d", path, sep, c.pageSize)
	var first response
	var all []any
	for pages := 0; next != ""; pages++ {
		if pages > 1000 {
			c.t.Fatalf("%s: more than 1000 pages: Link never ends", path)
		}
		r := c.get(v, next)
		if pages == 0 {
			first = r
		}
		if r.status != http.StatusOK {
			return r, nil
		}
		items := r.body
		if key != "" {
			items = obj(r.body)[key]
		}
		list, ok := items.([]any)
		if !ok {
			c.t.Fatalf("%s: not a list: %s", next, r.raw)
		}
		all = append(all, list...)
		next = nextLink(r.header.Get("Link"), origin)
	}
	return first, all
}

// nextLink is the path and query of a Link header's rel="next", or "".
func nextLink(link, origin string) string {
	for part := range strings.SplitSeq(link, ",") {
		target, rel, ok := strings.Cut(strings.TrimSpace(part), ";")
		if !ok || strings.TrimSpace(rel) != `rel="next"` {
			continue
		}
		return strings.TrimPrefix(strings.Trim(strings.TrimSpace(target), "<>"), origin)
	}
	return ""
}

// gqlError is one entry of a GraphQL response's errors.
type gqlError struct {
	Type    string `json:"type"`
	Message string `json:"message"`
	Path    []any  `json:"path"`
}

// gqlResponse is a GraphQL response. status is the HTTP status.
type gqlResponse struct {
	query  string
	status int
	raw    string
	data   map[string]any
	errors []gqlError
}

// graphql runs a query as a viewer.
func (c *client) graphql(v world.Viewer, query string) gqlResponse {
	c.t.Helper()
	payload, err := json.Marshal(map[string]string{"query": query})
	if err != nil {
		c.t.Fatal(err)
	}
	r := c.send(http.MethodPost, "/graphql", v.Token, "", string(payload))
	out := gqlResponse{query: query, status: r.status, raw: r.raw}
	var parsed struct {
		Data   map[string]any `json:"data"`
		Errors []gqlError     `json:"errors"`
	}
	if err := json.Unmarshal([]byte(r.raw), &parsed); err != nil {
		c.t.Fatalf("GraphQL answered something that is not JSON (%d): %s", r.status, r.raw)
	}
	out.data, out.errors = parsed.Data, parsed.Errors
	return out
}

// obj and list read a decoded JSON value: the zero value if it isn't one.
func obj(v any) map[string]any { m, _ := v.(map[string]any); return m }
func list(v any) []any         { a, _ := v.([]any); return a }
func str(v any) string         { s, _ := v.(string); return s }
