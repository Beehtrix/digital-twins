package agreement

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/jay-aye-see-kay/digital-twins/internal/ratelimit"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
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
type env struct {
	t   *testing.T
	srv *httptest.Server
}

// epoch is where the clock starts: after the base world's last event
// (2025-04-15), so the whole seed is visible and a test's events come later.
func epoch() time.Time { return time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC) }

func newEnv(t *testing.T) *env {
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
	srv := httptest.NewServer(h)
	t.Cleanup(func() {
		srv.Close()
		if err := tw.Close(); err != nil {
			t.Error(err)
		}
	})
	return &env{t: t, srv: srv}
}

// response is one HTTP response, body decoded as JSON if it is.
type response struct {
	status int
	header http.Header
	raw    string
	body   any
}

// send makes a request as a viewer (an empty token is anonymous), without
// following redirects: a 302 is an answer, not a detour.
func (c *client) send(method, path, token, version, body string) response {
	t := c.t
	t.Helper()
	// Not t.Context(): parallel subtests outlive the test that made the env.
	req, err := http.NewRequestWithContext(context.WithoutCancel(t.Context()), method, c.srv.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if version != "" {
		req.Header.Set("X-Github-Api-Version", version)
	}
	hc := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	res, err := hc.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			t.Error(err)
		}
	}()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	out := response{status: res.StatusCode, header: res.Header, raw: string(data)}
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
		next = nextLink(r.header.Get("Link"), c.srv.URL)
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
