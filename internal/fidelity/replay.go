package fidelity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/clock"
	"github.com/jay-aye-see-kay/digital-twins/internal/rng"
	"github.com/jay-aye-see-kay/digital-twins/internal/server"
	"github.com/jay-aye-see-kay/digital-twins/internal/twin"
)

// ErrReplay means the replay itself failed (the twin wouldn't start, or the
// control plane refused the clock), as opposed to finding divergences.
var ErrReplay = errors.New("replay failed")

// A World is what a recording replays against: a seed that holds the
// scenario's history with GitHub's times, and the token each persona sends.
type World struct {
	Seed []byte
	// Tokens maps a capture's persona to the bearer token the twin knows
	// it by. A persona missing from it sends no Authorization header.
	Tokens map[string]string
	// Faults are fault rules (docs/faults.md) scripted through
	// POST /_twin/faults before the first step, so a step can compare a
	// scripted fault with an error GitHub was captured giving.
	Faults []string
}

// StepResult is one replayed step: how many of GitHub's values were compared
// and where the twin diverged.
type StepResult struct {
	Step        Step
	Area        string
	Compared    int
	Divergences []Divergence
	Twin        []byte // the twin's response body, for diagnosis
}

// Replay runs a recording's reads against a fresh twin over HTTP, in order,
// with the twin's clock set to the moment GitHub answered each, and compares
// every response with GitHub's. Writes are skipped: the world's seed holds
// them as events. topic names a step's area from its cause.

// WhereRequest is where an unbound divergence is: the request itself.
const WhereRequest = "request"

func Replay(ctx context.Context, rec *Recording, world World, topic func(Step) string) ([]StepResult, error) {
	first, ok := firstRead(rec)
	if !ok {
		return nil, fmt.Errorf("%w: %s has no reads", ErrReplay, rec.Header.Recording)
	}
	r, err := newReplayer(world, first) //nolint:contextcheck // building a twin and its server takes no context: nothing in it is cancellable
	if err != nil {
		return nil, err
	}
	defer r.close()
	for _, rule := range world.Faults {
		if err := r.control(ctx, "/_twin/faults", rule); err != nil {
			return nil, err
		}
	}
	b := newBinder()
	var out []StepResult
	for _, s := range rec.Steps {
		if s.Kind != KindRead {
			continue
		}
		res, err := r.step(ctx, b, s)
		if err != nil {
			return nil, fmt.Errorf("%s step %d: %w", rec.Header.Recording, s.N, err)
		}
		res.Area = topic(s)
		for i := range res.Divergences {
			d := &res.Divergences[i]
			d.Scenario, d.Step, d.File, d.Area = rec.Header.Recording, s.N, s.File, res.Area
		}
		out = append(out, res)
	}
	return out, nil
}

func firstRead(rec *Recording) (time.Time, bool) {
	for _, s := range rec.Steps {
		if s.Kind == KindRead {
			t, err := time.Parse(time.RFC3339, s.At)
			return t, err == nil
		}
	}
	return time.Time{}, false
}

type replayer struct {
	tw     *twin.Twin
	srv    *httptest.Server
	client *http.Client
	tokens map[string]string
	now    time.Time // the twin's clock, as this replayer last set it
}

// ErrOffline means the replay was about to send a request somewhere other
// than the twin: it never calls GitHub.
var ErrOffline = errors.New("the replay only talks to the twin")

// twinOnly is the replay's transport: the twin's, refusing any other host.
// The twin's URLs name api.github.com, so a client that followed one would
// otherwise call real GitHub.
type twinOnly struct {
	host string
	next http.RoundTripper
}

func (t twinOnly) RoundTrip(req *http.Request) (*http.Response, error) {
	if req.URL.Host != t.host {
		return nil, fmt.Errorf("%w: %s", ErrOffline, req.URL)
	}
	return t.next.RoundTrip(req) //nolint:wrapcheck // the twin's own answer, passed through
}

func newReplayer(world World, start time.Time) (*replayer, error) {
	clk, err := clock.NewManual(start)
	if err != nil {
		return nil, fmt.Errorf("%w: clock: %w", ErrReplay, err)
	}
	tw, err := twin.New(twin.Config{Clock: clk, Rand: rng.New(1), Seed: bytes.NewReader(world.Seed)})
	if err != nil {
		return nil, fmt.Errorf("%w: twin: %w", ErrReplay, err)
	}
	h, err := server.New(tw, server.WithAPIURL(githubAPI))
	if err != nil {
		return nil, errors.Join(fmt.Errorf("%w: server: %w", ErrReplay, err), tw.Close())
	}
	srv := httptest.NewServer(h)
	base := srv.Client()
	// A recording compares the twin's own answer, so redirects (a 302 to
	// public_members) are compared, never followed.
	client := &http.Client{
		Transport:     twinOnly{host: srv.Listener.Addr().String(), next: base.Transport},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	return &replayer{tw: tw, srv: srv, client: client, tokens: world.Tokens, now: start}, nil
}

func (r *replayer) close() {
	r.srv.Close()
	_ = r.tw.Close()
}

func (r *replayer) step(ctx context.Context, b *binder, s Step) (StepResult, error) {
	res := StepResult{Step: s}
	if err := r.setClock(ctx, s.At); err != nil {
		return res, err
	}
	req, missing, err := r.request(ctx, b, s)
	if err != nil {
		return res, err
	}
	if missing != "" {
		n := 1 + len(s.Response.Headers) + leaves(s.Response.Body)
		res.Compared = n
		res.Divergences = []Divergence{{Where: WhereRequest, Kind: DivUnbound, GitHub: missing, Values: n}}
		return res, nil
	}
	got, raw, err := r.do(req)
	if err != nil {
		return res, err
	}
	var first []byte
	if q, ok := prunedQuery(req, raw); ok {
		first = raw
		if req, err = r.retarget(req, q); err != nil {
			return res, err
		}
		if got, raw, err = r.do(req); err != nil {
			return res, err
		}
	}
	c := &comparison{b: b, stepAt: fmt.Sprintf("step %03d", s.N)}
	compareResponse(c, s.Response, got, raw, first)
	res.Compared, res.Divergences, res.Twin = c.compared, c.divs, raw
	return res, nil
}

// answer is a twin response, read and closed.
type answer struct {
	status int
	header http.Header
}

func (r *replayer) do(req *http.Request) (answer, []byte, error) {
	got, err := r.client.Do(req)
	if err != nil {
		return answer{}, nil, fmt.Errorf("%w: %w", ErrReplay, err)
	}
	defer func() { _ = got.Body.Close() }()
	raw, err := io.ReadAll(got.Body)
	if err != nil {
		return answer{}, nil, fmt.Errorf("%w: read body: %w", ErrReplay, err)
	}
	return answer{status: got.StatusCode, header: got.Header}, raw, nil
}

// prunedQuery is a GraphQL request's query without the fields the twin
// answered NOT_IMPLEMENTED for (pruneQuery says why).
func prunedQuery(req *http.Request, raw []byte) (map[string]any, bool) {
	paths := notImplementedPaths(raw)
	if req.URL.Path != "/graphql" || len(paths) == 0 || req.GetBody == nil {
		return nil, false
	}
	rc, err := req.GetBody()
	if err != nil {
		return nil, false
	}
	var body map[string]any
	if json.NewDecoder(rc).Decode(&body) != nil {
		return nil, false
	}
	q, _ := body["query"].(string)
	pruned, ok := pruneQuery(q, paths)
	if !ok {
		return nil, false
	}
	body["query"] = pruned
	return body, true
}

// retarget is req again with another JSON body.
func (r *replayer) retarget(req *http.Request, body map[string]any) (*http.Request, error) {
	raw, err := json.Marshal(body)
	if err != nil {
		return nil, fmt.Errorf("%w: body: %w", ErrReplay, err)
	}
	again, err := http.NewRequestWithContext(req.Context(), req.Method, req.URL.String(), bytes.NewReader(raw)) //nolint:gosec // G704: the replay's own test server
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrReplay, err)
	}
	again.Header = req.Header.Clone()
	return again, nil
}

// setClock moves the twin's clock to when GitHub answered, through the
// control plane, as a harness would. It never moves it back: parallel
// exchanges can be answered out of order.
func (r *replayer) setClock(ctx context.Context, at string) error {
	t, err := time.Parse(time.RFC3339, at)
	if err != nil {
		return fmt.Errorf("%w: step time %q: %w", ErrReplay, at, err)
	}
	if !t.After(r.now) {
		return nil
	}
	r.now = t
	return r.control(ctx, "/_twin/clock", fmt.Sprintf(`{"set": %q}`, t.Format(time.RFC3339)))
}

// control posts body to a control endpoint, which must accept it.
func (r *replayer) control(ctx context.Context, path, body string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, r.srv.URL+path, strings.NewReader(body))
	if err != nil {
		return fmt.Errorf("%w: %w", ErrReplay, err)
	}
	res, err := r.client.Do(req)
	if err != nil {
		return fmt.Errorf("%w: %w", ErrReplay, err)
	}
	defer func() { _ = res.Body.Close() }()
	if res.StatusCode != http.StatusOK {
		msg, _ := io.ReadAll(res.Body)
		return fmt.Errorf("%w: %s %s: %d %s", ErrReplay, path, body, res.StatusCode, msg)
	}
	return nil
}

// request builds the twin request for a step, putting the twin's values in
// for GitHub's placeholders. missing names a placeholder the twin never gave.
func (r *replayer) request(ctx context.Context, b *binder, s Step) (*http.Request, string, error) {
	path, missing := fill(b, s.Request.Path)
	if missing != "" {
		return nil, missing, nil
	}
	var body io.Reader
	if s.Request.Body != nil {
		filled, missing := fillValue(b, s.Request.Body)
		if missing != "" {
			return nil, missing, nil
		}
		// A capture keeps a body that isn't JSON as a string
		// (docs/raw-captures.md), so a string is sent as it was.
		raw, err := json.Marshal(filled)
		if text, ok := filled.(string); ok {
			raw, err = []byte(text), nil
		}
		if err != nil {
			return nil, "", fmt.Errorf("%w: body: %w", ErrReplay, err)
		}
		body = bytes.NewReader(raw)
	}
	req, err := http.NewRequestWithContext(ctx, s.Request.Method, r.srv.URL+path, body)
	if err != nil {
		return nil, "", fmt.Errorf("%w: %w", ErrReplay, err)
	}
	for _, h := range s.Request.Headers {
		v, missing := fill(b, h[1])
		if missing != "" {
			return nil, missing, nil
		}
		req.Header.Add(h[0], v)
	}
	if tok := r.tokens[s.Persona]; tok != "" {
		req.Header.Set("Authorization", "Bearer "+tok)
	}
	return req, "", nil
}

// fill replaces placeholders in a request string with the twin's values.
func fill(b *binder, s string) (string, string) {
	missing := ""
	out := placeholderRE.ReplaceAllStringFunc(s, func(m string) string {
		p, _ := parseWhole(m)
		v, ok := b.lookup(p)
		if !ok && missing == "" {
			missing = m
		}
		return v
	})
	return out, missing
}

func fillValue(b *binder, v any) (any, string) {
	switch v := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(v))
		for _, k := range slices.Sorted(maps.Keys(v)) {
			x, missing := fillValue(b, v[k])
			if missing != "" {
				return nil, missing
			}
			out[k] = x
		}
		return out, ""
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			y, missing := fillValue(b, x)
			if missing != "" {
				return nil, missing
			}
			out[i] = y
		}
		return out, ""
	case string:
		return fill(b, v)
	}
	return v, ""
}
