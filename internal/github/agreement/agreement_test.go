package agreement

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// checkAll compares every entity in its own parallel subtest.
func checkAll(t *testing.T, en *env, requireUsed bool) {
	t.Helper()
	c := readCast(en)
	t.Run("entities", func(t *testing.T) {
		for _, e := range allEntities() {
			t.Run(e.name, func(t *testing.T) {
				t.Parallel()
				e.check(t, en, c, requireUsed)
			})
		}
	})
}

func TestBaseWorldAgrees(t *testing.T) { //nolint:tparallel // checkAll runs each entity in a parallel subtest, under one non-parallel group
	t.Parallel()
	checkAll(t, newEnv(t), true)
}

// removedIn20260310 are the columns REST 2026-03-10 removes (docs/domain.md,
// REST API versions).
var removedIn20260310 = []string{"merge_commit_sha"}

// compareVersions compares an entity's REST rows under the two versions.
func compareVersions(t *testing.T, en *env, e entity, c cast) {
	t.Helper()
	old, next := en.client(t, "2022-11-28", 100), en.client(t, "2026-03-10", 100)
	variants := e.variants
	if len(variants) == 0 {
		variants = []variant{{}}
	}
	for _, v := range world.Viewers() {
		if e.viewers != nil && !e.viewers(v) {
			continue
		}
		for _, s := range e.subjects(c) {
			for _, vr := range variants {
				a, b := e.rest(old, v, s, vr), e.rest(next, v, s, vr)
				if k := dropRemoved(a, b); k != "" {
					t.Errorf("%s as %s of %s [%s]: 2026-03-10 has %s", e.name, v.Login, s, vr.name, k)
				}
				if d := diffResults(a, b); d != "" {
					t.Errorf("%s as %s of %s [%s]: %s", e.name, v.Login, s, vr.name, d)
				}
			}
		}
	}
}

// dropRemoved takes the columns 2026-03-10 removes out of the 2022-11-28
// rows, and names one the 2026-03-10 rows still have.
func dropRemoved(old, next result) string {
	for _, row := range next.rows {
		for _, k := range removedIn20260310 {
			if _, ok := row[k]; ok {
				return k
			}
		}
	}
	for _, row := range old.rows {
		for _, k := range removedIn20260310 {
			delete(row, k)
		}
	}
	return ""
}

// TestRESTVersionsAgree: both REST versions render the same projection, so
// every column is the same under 2022-11-28 and 2026-03-10, except those the
// later version removes, which it must not have.
func TestRESTVersionsAgree(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	// 2026-03-10 isn't a version until the simulated clock reaches its
	// release date (docs/domain.md, REST API versions).
	en.advance(70 * 24 * time.Hour)
	c := readCast(en)
	for _, e := range allEntities() {
		if e.rest == nil {
			continue // no REST side yet (restPending)
		}
		t.Run(e.name, func(t *testing.T) {
			t.Parallel()
			compareVersions(t, en, e, c)
		})
	}
}

// TestAnonymousGraphQLIsRefused is why anonymous REST is compared with a
// non-member's GraphQL: GraphQL won't talk to a caller with no token (a 403,
// observed 2026-11-29).
func TestAnonymousGraphQLIsRefused(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	r := en.client(t, "", 100).graphql(world.Viewers()[len(world.Viewers())-1], `{ viewer { login } }`)
	if gqlOutcome(t, r) != refused {
		t.Errorf("anonymous GraphQL: %d %s", r.status, r.raw)
	}
}

// aThing is something REST served the owner: where to ask for it, and its
// type, node ID and database ID.
type aThing struct {
	path, login, typ, node string
	id                     float64
}

// thingsInTheWorld reads every user, organisation and repository over REST as
// the owner, who can see them all.
func thingsInTheWorld(cl *client, c cast) []aThing {
	owner := viewerNamed(world.Owner)
	var out []aThing
	add := func(path, login, typ string, cols []column) {
		r := restOne(cl, owner, path, cols)
		if r.outcome != answered {
			return
		}
		f := r.rows[0]
		if typ == "" {
			typ = str(f["type"])
		}
		out = append(out, aThing{path: path, login: login, typ: typ, node: str(f["node_id"]), id: num(f["id"])})
	}
	for _, s := range c.users {
		add("/users/"+s, s, "", userCols)
	}
	for _, s := range c.orgs {
		add("/orgs/"+s, s, "", orgCols)
	}
	for _, s := range c.repos {
		add("/repos/"+s, "", "Repository", repoCols)
	}
	return out
}

// TestNodeIDsResolveToTheSameEntity: a REST node_id is a GraphQL node ID, and
// node(id:) finds exactly what REST shows the viewer, with the same database
// ID. What REST hides from a viewer, node() hides too.
func TestNodeIDsResolveToTheSameEntity(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	things := thingsInTheWorld(en.client(t, "", 100), readCast(en))
	for _, v := range world.Viewers() {
		if v.Login == "" {
			continue // GraphQL refuses it
		}
		t.Run(v.Login, func(t *testing.T) {
			t.Parallel()
			cl := en.client(t, "", 100)
			for _, th := range things {
				seen := cl.get(v, th.path).status == http.StatusOK
				r := cl.graphql(v, fmt.Sprintf(`{ node(id: %q) { __typename id ... on User { databaseId } ... on Organization { databaseId } ... on Repository { databaseId } } }`, th.node))
				got := obj(r.data["node"])
				switch {
				case !seen && got == nil:
				case !seen:
					t.Errorf("%s: node(%s) finds %s, which REST hides", v.Login, th.node, show(got))
				case got == nil:
					t.Errorf("%s: REST shows %s, but node is null: %s", v.Login, th.node, r.raw)
				case got["id"] != th.node || got["__typename"] != th.typ || num(got["databaseId"]) != th.id:
					t.Errorf("%s: node(%s) is %s, want a %s with databaseId %v", v.Login, th.node, show(got), th.typ, th.id)
				}
			}
		})
	}
	t.Run("repositoryOwner", func(t *testing.T) {
		t.Parallel()
		cl := en.client(t, "", 100)
		for _, th := range things {
			if th.login == "" {
				continue
			}
			r := cl.graphql(viewerNamed(world.Owner), fmt.Sprintf(`{ repositoryOwner(login: %q) { id } }`, th.login))
			if got := str(obj(obj(r.data)["repositoryOwner"])["id"]); got != th.node {
				t.Errorf("repositoryOwner(%s) is %q, want %s: %s", th.login, got, th.node, r.raw)
			}
		}
	})
}
