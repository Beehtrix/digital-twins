package agreement

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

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
