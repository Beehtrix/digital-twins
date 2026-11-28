package rest

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/github/auth"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

type fixedClock time.Time

func (c fixedClock) Now() time.Time { return time.Time(c) }

// tokens knows one token, "alice-token".
type tokens struct{}

func (tokens) ViewerForToken(_ context.Context, token string) (auth.Viewer, error) {
	if token == "alice-token" {
		return "alice", nil
	}
	return "", fmt.Errorf("%w: token", orgproj.ErrNotFound)
}

func newHandler(t *testing.T, now time.Time) *Handler {
	t.Helper()
	h, err := New(fixedClock(now), auth.New(tokens{}, fixedClock(now)))
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// today is when the version behaviour was observed against real GitHub.
func today() time.Time { return time.Date(2026, 11, 29, 0, 0, 0, 0, time.UTC) }

type response struct {
	status   int
	selected string
	body     map[string]string
}

func call(t *testing.T, now time.Time, method, path string, header map[string]string) response {
	t.Helper()
	h := newHandler(t, now)
	req := httptest.NewRequestWithContext(t.Context(), method, path, nil)
	for k, v := range header {
		req.Header.Set(k, v)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if ct := rec.Header().Get("Content-Type"); ct != "application/json; charset=utf-8" {
		t.Errorf("%s %s: Content-Type %q", method, path, ct)
	}
	var body map[string]string
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("%s %s: body %q: %v", method, path, rec.Body.String(), err)
	}
	return response{status: rec.Code, selected: rec.Header().Get(versionSelectedHeader), body: body}
}

func TestGeneratedOperationIsNotImplemented(t *testing.T) {
	got := call(t, today(), http.MethodGet, "/orgs/acme", nil)
	if got.status != http.StatusNotImplemented || got.selected != "2022-11-28" {
		t.Fatalf("status %d, selected %q", got.status, got.selected)
	}
	want := map[string]string{
		"message":           "not implemented",
		"documentation_url": "https://docs.github.com/rest/orgs/orgs#get-an-organization",
		"operation":         "orgs/get",
		"status":            "501",
	}
	assertBody(t, got.body, want)
}

// TestEveryOperationRoutes calls every operation in GitHub's REST API, with
// each path parameter filled in, and expects the twin's "not implemented"
// naming that operation: from ogen for the generated ones (so ogen's router
// agrees with the route table), and from the route table for the rest.
func TestEveryOperationRoutes(t *testing.T) {
	param := regexp.MustCompile(`\{[^}]+\}`)
	generated := 0
	for _, op := range operations {
		path := param.ReplaceAllString(op.path, "1")
		got := call(t, today(), op.method, path, nil)
		if got.status != http.StatusNotImplemented || got.body["operation"] != op.id {
			t.Errorf("%s %s (%s): status %d, operation %q, message %q", op.method, path, op.id, got.status, got.body["operation"], got.body["message"])
		}
		if op.generated {
			generated++
		}
	}
	if len(operations) < 1000 || generated == 0 {
		t.Errorf("route table has %d operations, %d generated", len(operations), generated)
	}
}

func TestMalformedQueryValuesAreAccepted(t *testing.T) {
	// GitHub ignores these (observed 2026-11-29), so ogen mustn't reject them.
	got := call(t, today(), http.MethodGet, "/orgs/acme/repos?per_page=abc&page=abc&type=bogus&sort=nope", nil)
	if got.status != http.StatusNotImplemented || got.body["operation"] != "repos/list-for-org" {
		t.Fatalf("status %d, body %v", got.status, got.body)
	}
}

func TestUnknownRoutes(t *testing.T) {
	notFound := map[string]string{"message": "Not Found", "documentation_url": "https://docs.github.com/rest", "status": "404"}
	for _, tc := range []struct{ method, path, version string }{
		{http.MethodGet, "/definitely-not-a-route", ""},
		{http.MethodGet, "/repos/octocat/hello-world/nope", ""},
		{http.MethodPut, "/orgs/acme", ""}, // a method the path doesn't have: 404, not 405
		{http.MethodGet, "/orgs/acme/", ""},
		{http.MethodGet, "/definitely-not-a-route", "garbage"}, // the route is checked before the version
	} {
		got := call(t, today(), tc.method, tc.path, map[string]string{"X-GitHub-Api-Version": tc.version})
		if got.status != http.StatusNotFound || got.selected != "" {
			t.Errorf("%s %s: status %d, selected %q", tc.method, tc.path, got.status, got.selected)
		}
		assertBody(t, got.body, notFound)
	}
}

func TestVersionSelection(t *testing.T) {
	retire2022 := time.Date(2028, 3, 10, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name     string
		now      time.Time
		header   string
		status   int
		selected string
		errors   string
	}{
		{"default", today(), "", 501, "2022-11-28", ""},
		{"2022-11-28", today(), "2022-11-28", 501, "2022-11-28", ""},
		{"2026-03-10", today(), "2026-03-10", 501, "2026-03-10", ""},
		{"spaces trimmed", today(), " 2026-03-10 ", 501, "2026-03-10", ""},
		{
			"unknown", today(), "garbage", 400, "",
			`The version you specified in the "X-GitHub-API-Version" request header, "garbage", is not a supported version. The following versions are currently supported: "2026-03-10" (most recent) and "2022-11-28".`,
		},
		{
			"never existed", today(), "2021-01-01", 400, "",
			`The version you specified in the "X-GitHub-API-Version" request header, "2021-01-01", is not a supported version. The following versions are currently supported: "2026-03-10" (most recent) and "2022-11-28".`,
		},
		{
			"before its release", time.Date(2026, 3, 9, 23, 59, 59, 0, time.UTC), "2026-03-10", 400, "",
			`The version you specified in the "X-GitHub-API-Version" request header, "2026-03-10", is not a supported version. The following versions are currently supported: "2022-11-28" (most recent).`,
		},
		{"on its release", time.Date(2026, 3, 10, 0, 0, 0, 0, time.UTC), "2026-03-10", 501, "2026-03-10", ""},
		{"last second of 2022-11-28", retire2022.Add(-time.Second), "2022-11-28", 501, "2022-11-28", ""},
		{
			"2022-11-28 retired", retire2022, "2022-11-28", 410, "",
			`The version you specified in the "X-GitHub-API-Version" request header, "2022-11-28", is no longer supported. The following versions are currently supported: "2026-03-10" (most recent).`,
		},
		{
			"default retired", retire2022, "", 410, "",
			`The version you specified in the "X-GitHub-API-Version" request header, "2022-11-28", is no longer supported. The following versions are currently supported: "2026-03-10" (most recent).`,
		},
		{"2026-03-10 after 2022-11-28 retires", retire2022, "2026-03-10", 501, "2026-03-10", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := call(t, tc.now, http.MethodGet, "/orgs/acme", map[string]string{"X-GitHub-Api-Version": tc.header})
			if got.status != tc.status || got.selected != tc.selected {
				t.Fatalf("status %d, selected %q; want %d, %q", got.status, got.selected, tc.status, tc.selected)
			}
			if tc.errors == "" {
				return
			}
			message := map[int]string{400: "Bad Request", 410: "Gone"}[tc.status]
			assertBody(t, got.body, map[string]string{
				"message":           message,
				"errors":            tc.errors,
				"documentation_url": "https://docs.github.com/rest",
				"status":            map[int]string{400: "400", 410: "410"}[tc.status],
			})
		})
	}
}

func TestRouterPrecedence(t *testing.T) {
	r := newRouter([]operation{
		{method: "GET", path: "/repos/{owner}/{repo}/pulls/{pull_number}", id: "pull"},
		{method: "GET", path: "/repos/{owner}/{repo}/pulls/comments", id: "comments"},
		{method: "GET", path: "/repos/{owner}/{repo}/contents/{path}", id: "contents"},
		{method: "GET", path: "/repos/{owner}/{repo}/contents/{path}/history", id: "history"},
		{method: "GET", path: "/", id: "root"},
	})
	for _, tc := range []struct{ path, want string }{
		{"/repos/o/r/pulls/comments", "comments"},     // a literal beats a parameter
		{"/repos/o/r/pulls/7", "pull"},                // a parameter takes one segment
		{"/repos/o/r/contents/README.md", "contents"}, // ...
		{"/repos/o/r/contents/a/b/c.go", "contents"},  // a final parameter can span segments
		{"/repos/o/r/contents/a/history", "history"},  // but a narrower template wins
		{"/", "root"},
		{"/repos/o/r/pulls/", ""},    // a parameter never matches an empty segment
		{"/repos/o/r/pulls", ""},     // no template
		{"/repos/o//pulls/7", ""},    // ...
		{"/repos/o/r/pulls/7/x", ""}, // only some parameters span segments, and pull_number isn't one
	} {
		op, ok := r.match("GET", tc.path)
		if got := op.id; !ok && tc.want != "" || ok && got != tc.want {
			t.Errorf("%s: matched %q (%t), want %q", tc.path, got, ok, tc.want)
		}
	}
	if _, ok := r.match("POST", "/repos/o/r/pulls/7"); ok {
		t.Error("POST matched a GET-only template")
	}
}

func assertBody(t *testing.T, got, want map[string]string) {
	t.Helper()
	if len(got) != len(want) {
		t.Errorf("body %v, want %v", got, want)
		return
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("body[%q] = %q, want %q", k, got[k], v)
		}
	}
}

// GitHub resolves the route, then the credentials, then the version
// (observed 2026-11-29).
func TestCredentialsComeAfterTheRouteAndBeforeTheVersion(t *testing.T) {
	bad := map[string]string{"Authorization": "Bearer bogus"}
	got := call(t, today(), http.MethodGet, "/nope/nothing", bad)
	if got.status != http.StatusNotFound {
		t.Errorf("a bad token on an unknown route: status %d, want 404", got.status)
	}

	got = call(t, today(), http.MethodGet, "/orgs/acme", bad)
	if got.status != http.StatusUnauthorized || got.selected != "" {
		t.Errorf("a bad token: status %d, selected %q; want 401 and no version header", got.status, got.selected)
	}
	assertBody(t, got.body, map[string]string{"message": "Bad credentials", "documentation_url": "https://docs.github.com/rest", "status": "401"})

	got = call(t, today(), http.MethodGet, "/orgs/acme", map[string]string{"Authorization": "Bearer bogus", versionHeader: "1999-01-01"})
	if got.status != http.StatusUnauthorized {
		t.Errorf("a bad token and a bad version: status %d, want 401", got.status)
	}

	got = call(t, today(), http.MethodGet, "/orgs/acme", map[string]string{"Authorization": "Bearer alice-token", versionHeader: "1999-01-01"})
	if got.status != http.StatusBadRequest {
		t.Errorf("a good token and a bad version: status %d, want 400", got.status)
	}
}

func TestIssuedTokenAndAnonymousReachTheOperation(t *testing.T) {
	for _, header := range []map[string]string{nil, {"Authorization": "Bearer alice-token"}, {"Authorization": "token alice-token"}} {
		got := call(t, today(), http.MethodGet, "/orgs/acme", header)
		if got.status != http.StatusNotImplemented || got.selected != "2022-11-28" {
			t.Errorf("headers %v: status %d, selected %q; want 501 from the operation", header, got.status, got.selected)
		}
	}
}
