package faultdomain_test

import (
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/faultdomain"
)

func TestMatches(t *testing.T) {
	t.Parallel()
	get := func(path string) faultdomain.Request { return faultdomain.Request{Method: http.MethodGet, Path: path} }
	for _, tc := range []struct {
		rule faultdomain.Rule
		req  faultdomain.Request
		want bool
	}{
		{faultdomain.Rule{Path: "/repos/{owner}/{repo}/pulls"}, get("/repos/acme/api/pulls"), true},
		{faultdomain.Rule{Path: "/repos/{owner}/{repo}/pulls"}, get("/repos/ACME/api/pulls/"), true},
		{faultdomain.Rule{Path: "/Repos/acme/api"}, get("/repos/acme/api"), true},
		{faultdomain.Rule{Path: "/repos/{owner}/{repo}/pulls"}, get("/repos/acme/api/pulls/1"), false},
		{faultdomain.Rule{Path: "/repos/{owner}/{repo}/pulls"}, get("/repos/acme/api"), false},
		{faultdomain.Rule{Path: "/repos/*/api"}, get("/repos//api"), false},
		{faultdomain.Rule{Path: "/repos/**"}, get("/repos"), true},
		{faultdomain.Rule{Path: "/repos/**"}, get("/repos/a/b/c"), true},
		{faultdomain.Rule{Path: "/repos/**"}, get("/orgs/a"), false},
		{faultdomain.Rule{Path: "/**"}, get("/"), true},
		{faultdomain.Rule{Path: "/"}, get("/"), true},
		{faultdomain.Rule{Path: "/"}, get("/user"), false},
		{faultdomain.Rule{Path: "/user", Method: http.MethodPost}, get("/user"), false},
		{faultdomain.Rule{Path: "/user", Method: http.MethodGet}, get("/user"), true},
		{faultdomain.Rule{Path: "/graphql"}, faultdomain.Request{Method: http.MethodPost, Path: "/graphql", Operation: "Q"}, true},
		{faultdomain.Rule{Operation: "Q"}, faultdomain.Request{Method: http.MethodPost, Path: "/graphql", Operation: "Q"}, true},
		{faultdomain.Rule{Operation: "Q"}, faultdomain.Request{Method: http.MethodPost, Path: "/graphql", Operation: "q"}, false},
		{faultdomain.Rule{Operation: "Q"}, faultdomain.Request{Method: http.MethodPost, Path: "/graphql"}, false},
		{faultdomain.Rule{Operation: "Q"}, faultdomain.Request{Method: http.MethodGet, Path: "/graphql", Operation: "Q"}, false},
		{faultdomain.Rule{Operation: "Q"}, faultdomain.Request{Method: http.MethodPost, Path: "/user", Operation: "Q"}, false},
	} {
		if got := tc.rule.Matches(tc.req); got != tc.want {
			t.Errorf("%+v matches %+v: %v, want %v", tc.rule, tc.req, got, tc.want)
		}
	}
}

func TestInWindow(t *testing.T) {
	t.Parallel()
	one, three := 1, 3
	for _, tc := range []struct {
		name string
		rule faultdomain.Rule
		want string // calls 1..6, x for faulted
	}{
		{"every call", faultdomain.Rule{}, "xxxxxx"},
		{"the 3rd", faultdomain.Rule{After: 2, Times: &one}, "..x..."},
		{"the next 3", faultdomain.Rule{Times: &three}, "xxx..."},
		{"from the 5th", faultdomain.Rule{After: 4}, "....xx"},
	} {
		var b strings.Builder
		for n := int64(1); n <= 6; n++ {
			if tc.rule.InWindow(n) {
				b.WriteByte('x')
			} else {
				b.WriteByte('.')
			}
		}
		if got := b.String(); got != tc.want {
			t.Errorf("%s: %s, want %s", tc.name, b.String(), tc.want)
		}
	}
}

func TestCheck(t *testing.T) {
	t.Parallel()
	ev := func(actor string, p eventlog.Payload) eventlog.Event {
		return eventlog.Event{Seq: 1, At: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC), Actor: actor, Payload: p}
	}
	d := faultdomain.New()
	ok := faultdomain.FaultScripted{Path: "/user", Effect: faultdomain.Timeout}
	if err := d.Check(ev("twin", ok)); err != nil {
		t.Errorf("valid rule: %v", err)
	}
	if err := d.Check(ev("twin", faultdomain.FaultsCleared{})); err != nil {
		t.Errorf("clear: %v", err)
	}
	for _, p := range []eventlog.Payload{ok, faultdomain.FaultsCleared{}} {
		if err := d.Check(ev("alice", p)); !errors.Is(err, eventlog.ErrNotAllowed) {
			t.Errorf("%T by a user: %v", p, err)
		}
	}
	neg, zero := -1, 0
	for name, r := range map[string]faultdomain.Rule{
		"no effect":           {Path: "/user"},
		"neither":             {Effect: faultdomain.Timeout},
		"both":                {Path: "/graphql", Operation: "Q", Effect: faultdomain.Timeout},
		"lower-case method":   {Path: "/user", Method: "get", Effect: faultdomain.Timeout},
		"operation not POST":  {Operation: "Q", Method: http.MethodGet, Effect: faultdomain.Timeout},
		"relative path":       {Path: "user", Effect: faultdomain.Timeout},
		"query string":        {Path: "/user?x=1", Effect: faultdomain.Timeout},
		"negative after":      {Path: "/user", After: -1, Effect: faultdomain.Timeout},
		"zero times":          {Path: "/user", Times: &zero, Effect: faultdomain.Timeout},
		"wrong status":        {Path: "/user", Status: 500, Effect: faultdomain.PrimaryRateLimit},
		"502 with status 503": {Path: "/user", Status: 503, Effect: faultdomain.BadGateway},
		"retry on primary":    {Path: "/user", RetryAfter: &zero, Effect: faultdomain.PrimaryRateLimit},
		"negative retry":      {Path: "/user", RetryAfter: &neg, Effect: faultdomain.SecondaryRateLimit},
		"reset on secondary":  {Path: "/user", ResetAfter: &zero, Effect: faultdomain.SecondaryRateLimit},
		"** not last":         {Path: "/**/user", Effect: faultdomain.Timeout},
	} {
		if err := d.Check(ev("twin", faultdomain.FaultScripted{Rule: r})); !errors.Is(err, eventlog.ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
