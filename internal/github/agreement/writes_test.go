package agreement

import (
	"fmt"
	"net/http"
	"testing"
)

// TestWritesReadBackAcrossAPIs (card 072): a write made through one API
// reads back the same through the other, in the base world. A repository
// REST creates is GraphQL's to read, one GraphQL creates is REST's, and a
// REST delete hides both from both. The comparisons of the rest of the suite
// change the world through the control plane; this is the API's own way in.
func TestWritesReadBackAcrossAPIs(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	cl := en.client(t, "", 100)
	owen := viewerNamed("owen")
	const fields = `id databaseId nameWithOwner isPrivate description homepageUrl hasIssuesEnabled hasWikiEnabled isTemplate isEmpty createdAt updatedAt pushedAt viewerPermission`

	// sameRepo fails unless REST's repository and GraphQL's are the same one.
	sameRepo := func(rest map[string]any, gql map[string]any) {
		t.Helper()
		pairs := []struct {
			rest, gql string
		}{
			{"node_id", "id"}, {"id", "databaseId"}, {"full_name", "nameWithOwner"}, {"private", "isPrivate"},
			{"description", "description"}, {"homepage", "homepageUrl"}, {"has_issues", "hasIssuesEnabled"},
			{"has_wiki", "hasWikiEnabled"}, {"is_template", "isTemplate"}, {"created_at", "createdAt"},
			{"updated_at", "updatedAt"}, {"pushed_at", "pushedAt"},
		}
		for _, p := range pairs {
			if fmt.Sprint(rest[p.rest]) != fmt.Sprint(gql[p.gql]) {
				t.Errorf("REST %s %v, GraphQL %s %v", p.rest, rest[p.rest], p.gql, gql[p.gql])
			}
		}
		if obj(rest["permissions"])["admin"] != true || gql["viewerPermission"] != "ADMIN" {
			t.Errorf("the creator isn't an admin: REST %v, GraphQL %v", rest["permissions"], gql["viewerPermission"])
		}
	}

	// REST creates; GraphQL reads it back.
	r := cl.send(http.MethodPost, "/orgs/acme/repos", owen.Token, "", `{"name":"made-by-rest","private":true,"auto_init":true,"description":"REST made it","homepage":"https://acme.example","has_issues":false}`)
	if r.status != http.StatusCreated {
		t.Fatalf("REST create: %d %s", r.status, r.raw)
	}
	g := cl.graphql(owen, `{ `+gqlRepoRoot("acme/made-by-rest")+` { `+fields+` } }`)
	sameRepo(obj(r.body), obj(g.data["repository"]))
	wantSeen(t, en, "dana", "acme/made-by-rest", true) // a member, through the base permission
	wantSeen(t, en, "erin", "acme/made-by-rest", false)

	// GraphQL creates; REST reads it back.
	g = cl.graphql(viewerNamed("frank"), `mutation { createRepository(input: {name: "made-by-graphql", visibility: PUBLIC, description: "GraphQL made it", hasWikiEnabled: true}) { repository { `+fields+` } } }`)
	if len(g.errors) > 0 {
		t.Fatalf("GraphQL create: %s", g.raw)
	}
	r = cl.get(viewerNamed("frank"), "/repos/frank/made-by-graphql")
	if r.status != http.StatusOK {
		t.Fatalf("REST read of GraphQL's repository: %d %s", r.status, r.raw)
	}
	sameRepo(obj(r.body), obj(obj(g.data["createRepository"])["repository"]))
	wantSeen(t, en, "erin", "frank/made-by-graphql", true)
	wantSeen(t, en, "", "frank/made-by-graphql", true)

	// REST deletes each; neither API shows it to anyone.
	for _, d := range []struct{ repo, token string }{
		{"acme/made-by-rest", owen.Token},
		{"acme/api", owen.Token},
	} {
		if r := cl.send(http.MethodDelete, "/repos/"+d.repo, d.token, "", ""); r.status != http.StatusNoContent {
			t.Fatalf("REST delete %s: %d %s", d.repo, r.status, r.raw)
		}
		for _, login := range []string{"owen", "alice", "erin"} {
			wantSeen(t, en, login, d.repo, false)
		}
	}
}
