package graphql

import (
	"strconv"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/ratelimit"
	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// What a query costs and how the node limit refuses it (docs/rate-limits.md),
// against what captures/20261201T083900Z-limits recorded.

const rateFields = `rateLimit { limit cost remaining used nodeCount resetAt }`

func rate(t *testing.T, r reply) map[string]any {
	t.Helper()
	data, _ := r.Data.(map[string]any)
	rl, ok := data["rateLimit"].(map[string]any)
	if !ok {
		t.Fatalf("no rateLimit: %s", r.Raw)
	}
	return rl
}

func TestQueryCost(t *testing.T) {
	f := newFixture(t, nil)
	// pullRequests(74) with comments(1) under it is 75 requests; two of them
	// are 150, which rounds to 2; 74 and 73 are 149, which rounds to 1.
	pair := func(a, b int) string {
		return `{ ` + rateFields + ` repository(owner: "acme", name: "api") {
			a: pullRequests(first: ` + itoa(a) + `) { nodes { comments(first: 1) { totalCount } } }
			b: pullRequests(first: ` + itoa(b) + `) { nodes { comments(first: 1) { totalCount } } } } }`
	}
	for _, tc := range []struct {
		name        string
		query       string
		cost, nodes float64
	}{
		{"no connection", `{ ` + rateFields + ` viewer { login } }`, 1, 0},
		{"one connection", `{ ` + rateFields + ` repository(owner: "acme", name: "api") { pullRequests(first: 30) { totalCount } } }`, 1, 30},
		{"150 requests", pair(74, 74), 2, 74 + 74 + 74 + 74},
		{"149 requests", pair(74, 73), 1, 74 + 74 + 73 + 73},
		{"three deep", `{ ` + rateFields + ` repository(owner: "acme", name: "api") { pullRequests(first: 100) { nodes {
			comments(first: 100) { nodes { reactions(first: 40) { totalCount } } } } } } }`, 101, 410_100},
	} {
		before := rate(t, f.ask(world.Alice, `{ rateLimit { used } }`))["used"].(float64) //nolint:forcetypeassert // a test
		rl := rate(t, f.ask(world.Alice, tc.query))
		if rl["cost"] != tc.cost || rl["nodeCount"] != tc.nodes {
			t.Errorf("%s: cost %v, nodes %v; want %v, %v", tc.name, rl["cost"], rl["nodeCount"], tc.cost, tc.nodes)
		}
		// used includes this query's cost.
		if rl["used"] != before+tc.cost || rl["remaining"] != 5000-before-tc.cost || rl["limit"] != float64(5000) {
			t.Errorf("%s: %v after %v used", tc.name, rl, before)
		}
	}
}

func TestFreeQueries(t *testing.T) {
	f := newFixture(t, nil)
	used := func() any { return rate(t, f.ask(world.Alice, `{ rateLimit { used cost } }`))["used"] }
	start := used()
	// rateLimit alone spends nothing, though its cost reads 1.
	if c := rate(t, f.ask(world.Alice, `{ rateLimit { cost } }`))["cost"]; c != float64(1) || used() != start {
		t.Errorf("rateLimit alone: cost %v, used %v then %v", c, start, used())
	}
	// A dry run costs the query, runs only rateLimit and spends nothing.
	dry := f.ask(world.Alice, `{ rateLimit(dryRun: true) { cost nodeCount } repository(owner: "acme", name: "api") { pullRequests(first: 100) { nodes { comments(first: 100) { totalCount } } } } }`)
	dry.want(t, `{"rateLimit":{"cost":1,"nodeCount":10100}}`)
	if used() != start {
		t.Errorf("a dry run spent: %v then %v", start, used())
	}
	// A query that doesn't validate costs 1.
	f.ask(world.Alice, `{ nope }`)
	if got := used(); got != start.(float64)+1 { //nolint:forcetypeassert // a test
		t.Errorf("an invalid query: used %v then %v", start, got)
	}
}

func TestNodeLimit(t *testing.T) {
	f := newFixture(t, nil)
	deep := func(inner int) string {
		return `{ repository(owner: "acme", name: "api") { pullRequests(first: 100) { nodes { comments(first: 100) { nodes { reactions(first: ` + itoa(inner) + `) { totalCount } } } } } } }`
	}
	for _, tc := range []struct {
		name, query, message string
		located              bool
	}{
		{"one connection over", deep(51), "By the time this query traverses to the reactions connection, it is requesting up to 510,000 possible nodes which exceeds the maximum limit of 500,000.", true},
		{"the total over", deep(50), "This query requests up to 510,100 possible nodes which exceeds the maximum limit of 500,000.", false},
	} {
		r := f.ask(world.Alice, tc.query)
		if r.Data != nil || len(r.Errors) != 1 {
			t.Errorf("%s: %s", tc.name, r.Raw)
			continue
		}
		e := r.Errors[0]
		if e["type"] != typeMaxNodeLimit || e["message"] != tc.message || (e["locations"] != nil) != tc.located {
			t.Errorf("%s: %s", tc.name, r.Raw)
		}
	}
	// Just under is allowed: 490,100 in all.
	if r := f.ask(world.Alice, deep(48)); len(r.Errors) != 0 {
		t.Errorf("490,100 refused: %s", r.Raw)
	}
}

func TestGraphQLBudgetRunsOut(t *testing.T) {
	f := newFixture(t, ratelimit.New(ratelimit.Override{Kind: ratelimit.User, Resource: ratelimit.GraphQL, Limit: 2}))
	q := `{ viewer { login } }`
	for range 2 {
		if r := f.ask(world.Alice, q); len(r.Errors) != 0 {
			t.Fatalf("within the budget: %s", r.Raw)
		}
	}
	r := f.ask(world.Alice, q)
	if r.Status != 200 || len(r.Errors) != 1 || r.Errors[0]["type"] != "RATE_LIMITED" || r.Data != nil {
		t.Fatalf("over the budget: %d %s", r.Status, r.Raw)
	}
	if !strings.Contains(r.Raw, "API rate limit exceeded for user ID") {
		t.Errorf("message: %s", r.Raw)
	}
	// Bob's budget is his own.
	if r := f.ask(world.Bob, q); len(r.Errors) != 0 {
		t.Errorf("bob: %s", r.Raw)
	}
}

func itoa(n int) string { return strconv.Itoa(n) }
