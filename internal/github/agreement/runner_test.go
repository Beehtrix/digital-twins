package agreement

import (
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// cast is who and what exists in the world, read from the event log over
// GET /_twin/events (so a world that changes is re-read), plus a name of each
// kind that doesn't exist, so "not found" is compared too.
type cast struct {
	users, orgs, repos []string
	// pulls are "owner/name#number", with one missing number in a real
	// repository and one in a missing repository.
	pulls []string
}

// missingPulls are pull requests that don't exist: a number past the last in
// a real repository, and one in a repository that doesn't exist.
var missingPulls = []string{world.RepoAPI + "#999", "acme/missing#1"}

func readCast(e *env) cast {
	e.t.Helper()
	c := cast{users: []string{"nobody"}, orgs: []string{"nobody-org"}, repos: []string{"acme/missing"},
		pulls: append([]string{}, missingPulls...)}
	numbers := map[string]int{} // the next number of each repository: no issues yet, so pull requests count alone
	for line := range strings.SplitSeq(e.control("GET", "/_twin/events", "").raw, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var ev struct {
			Type    string `json:"type"`
			Payload struct {
				Login string `json:"login"`
				Owner string `json:"owner"`
				Name  string `json:"name"`
				Repo  string `json:"repo"`
			} `json:"payload"`
		}
		if err := json.Unmarshal([]byte(line), &ev); err != nil {
			e.t.Fatal(err)
		}
		switch ev.Type {
		case "user_created":
			c.users = append(c.users, ev.Payload.Login)
		case "org_created":
			c.orgs = append(c.orgs, ev.Payload.Login)
		case "repo_created", "repo_forked":
			c.repos = append(c.repos, ev.Payload.Owner+"/"+ev.Payload.Name)
		case "pr_opened":
			numbers[ev.Payload.Repo]++
			c.pulls = append(c.pulls, fmt.Sprintf("%s#%d", ev.Payload.Repo, numbers[ev.Payload.Repo]))
		}
	}
	return c
}

// viewerNamed finds a base-world viewer by login.
func viewerNamed(login string) world.Viewer {
	for _, v := range world.Viewers() {
		if v.Login == login {
			return v
		}
	}
	panic("no such viewer " + login)
}

func isBot(v world.Viewer) bool { return v.Login == world.AppBot }

// A variant is one way of asking for the same list: REST's query and the
// matching GraphQL arguments (and a filter for what GraphQL can't ask).
type variant struct {
	name, rest, gql string
	gqlKeep         func(fact) bool
}

// anonymousMode says how a caller with no token is compared. GraphQL refuses
// such a caller outright (a 403 before the query is read), so the comparison
// has to be made against a stand-in.
type anonymousMode int

const (
	// The zero value compares REST for the anonymous caller with GraphQL for
	// a non-member: the world as the public sees it.
	_ anonymousMode = iota
	// mustAuthenticate expects REST to ask for credentials (401) and compares
	// nothing.
	mustAuthenticate
)

// entity is one kind of thing both APIs serve, and how to read it both ways.
type entity struct {
	name string
	// ops are the REST operations (operations.txt) this compares.
	ops []string
	// gqlType and gqlCovers say which GraphQL fields it compares, besides the
	// roots of its columns, for the coverage check.
	nodeType  string
	gqlCovers []string
	columns   []column
	// restOnly says which REST keys have no GraphQL counterpart (globs).
	restOnly  []reasoned
	subjects  func(cast) []string
	variants  []variant
	viewers   func(world.Viewer) bool
	anonymous anonymousMode
	// rest is nil while the REST side is still to come: restPending names
	// the card that adds it, and until then the GraphQL side is checked alone
	// against its repository (checkGraphQLAlone).
	rest        func(c *client, v world.Viewer, subject string, vr variant) result
	restPending string
	graphql     func(c *client, v world.Viewer, subject string, vr variant) result
	// differences are this entity's declared differences. The global ones
	// (below) apply to every entity.
	differences []difference
}

// globalDifferences hold for every entity.
var globalDifferences = []difference{{
	reason: "REST asks an anonymous caller to authenticate (401) before it looks the thing up, where an authenticated non-member is told it is forbidden (403) or that it doesn't exist (404); the stand-in for anonymous on GraphQL is a non-member.",
	reconcile: func(v world.Viewer, _ string, rest, gql *result) bool {
		if v.Login != "" || rest.outcome != unauthenticated || (gql.outcome != forbidden && gql.outcome != notFound) {
			return false
		}
		rest.outcome = gql.outcome
		return true
	},
}}

// pageSizes are the page sizes every list is read with: one page, and a page
// per row, so the cursors and Link headers are exercised on every list.
var pageSizes = []int{100, 1}

// outcomeReport is what a run of an entity found.
type outcomeReport struct {
	fired    map[int]int
	restKeys map[string]bool
	compared int
}

// check compares the entity over both APIs for every viewer, subject, variant
// and page size, and fails on any difference that isn't declared. With
// requireUsed (the base world) it also fails on a declared difference that
// never applied. Without it (after each change), it reads the first variant
// in one page of 100: the base world has compared every order, filter and
// page size, and a change is about what each viewer sees, which the first
// variant shows. Every variant on every step made the suite take minutes.
func (e entity) check(t *testing.T, en *env, c cast, requireUsed bool) {
	t.Helper()
	rep := outcomeReport{fired: map[int]int{}, restKeys: map[string]bool{}}
	variants, sizes := e.variants, pageSizes
	if len(variants) == 0 {
		variants = []variant{{}}
	}
	if !requireUsed {
		variants, sizes = variants[:1], pageSizes[:1]
	}
	for _, size := range sizes {
		cl := en.client(t, "", size)
		for _, v := range world.Viewers() {
			if e.viewers != nil && !e.viewers(v) {
				continue
			}
			for _, s := range e.subjects(c) {
				for _, vr := range variants {
					e.compareOne(t, cl, v, s, vr, &rep)
				}
			}
		}
	}
	if rep.compared == 0 {
		t.Errorf("%s: nothing was compared", e.name)
	}
	if requireUsed {
		for i, d := range e.differences {
			if rep.fired[i] == 0 && !d.optional {
				t.Errorf("%s: declared difference never applies, so remove it: %s", e.name, d.reason)
			}
		}
		e.checkRestKeys(t, rep.restKeys)
	}
}

func (e entity) compareOne(t *testing.T, cl *client, v world.Viewer, s string, vr variant, rep *outcomeReport) {
	t.Helper()
	label := e.name + " as " + v.Kind + " (" + v.Login + ") of " + s
	if vr.name != "" {
		label += " [" + vr.name + "]"
	}
	if e.rest == nil {
		e.checkGraphQLAlone(t, cl, v, s, vr, label)
		rep.compared++
		return
	}
	rest := e.rest(cl, v, s, vr)
	for _, k := range rest.keys {
		rep.restKeys[k] = true
	}
	if v.Login == "" && e.anonymous == mustAuthenticate {
		if rest.outcome != unauthenticated {
			t.Errorf("%s: anonymous REST is %s, want unauthenticated", label, rest.outcome)
		}
		rep.compared++
		return
	}
	gv := v
	if v.Login == "" {
		gv = viewerNamed(world.Erin)
	}
	gql := e.graphql(cl, gv, s, vr)
	if vr.gqlKeep != nil {
		kept := []fact{}
		for _, f := range gql.rows {
			if vr.gqlKeep(f) {
				kept = append(kept, f)
			}
		}
		gql.rows = kept
	}
	for i, d := range e.differences {
		if d.reconcile(v, s, &rest, &gql) {
			rep.fired[i]++
		}
	}
	for _, d := range globalDifferences {
		d.reconcile(v, s, &rest, &gql)
	}
	stripPrivate(rest.rows)
	stripPrivate(gql.rows)
	rep.compared++
	if d := diffResults(rest, gql); d != "" {
		t.Errorf("%s, page size %d: %s\n  REST    %s\n  GraphQL %s", label, cl.pageSize, d, trim(rest.detail), trim(gql.detail))
	}
}

func trim(s string) string {
	if len(s) > 600 {
		return s[:600] + "..."
	}
	return s
}

// checkRestKeys fails if REST served a key the columns don't map and the
// entity doesn't declare REST-only.
func (e entity) checkRestKeys(t *testing.T, seen map[string]bool) {
	t.Helper()
	mapped := map[string]bool{}
	for _, r := range restRoots(e.columns) {
		mapped[r] = true
	}
	for k := range seen {
		if mapped[k] {
			continue
		}
		matched := false
		for _, r := range e.restOnly {
			if match(r.name, k) {
				matched = true
			}
		}
		if !matched {
			t.Errorf("%s: REST serves %q, which the comparison neither maps nor declares REST-only", e.name, k)
		}
	}
}

// stripPrivate removes the facts a column keeps for a difference or a filter
// to use (names starting "_"): they are not part of the comparison.
func stripPrivate(rows []fact) {
	for _, f := range rows {
		for k := range f {
			if strings.HasPrefix(k, "_") {
				delete(f, k)
			}
		}
	}
}

// checkGraphQLAlone is the check of an entity whose REST side is still to
// come: every column resolves (an unserved field is a failure, not a
// difference), and the thing is visible exactly when its repository is,
// except a pull request that doesn't exist.
func (e entity) checkGraphQLAlone(t *testing.T, cl *client, v world.Viewer, s string, vr variant, label string) {
	t.Helper()
	if v.Login == "" {
		v = viewerNamed(world.Erin) // GraphQL refuses an anonymous caller: the public's stand-in
	}
	repo, _, _ := strings.Cut(s, "#")
	want := gqlOne(cl, v, gqlRepoRoot(repo), []column{{name: "id", gql: "id"}}).outcome
	if want == answered && slices.Contains(missingPulls, s) {
		want = notFound
	}
	if got := e.graphql(cl, v, s, vr); got.outcome != want {
		t.Errorf("%s: GraphQL %s, want %s as for its repository (REST side: card %s)\n  %s", label, got.outcome, want, e.restPending, trim(got.detail))
	}
}
