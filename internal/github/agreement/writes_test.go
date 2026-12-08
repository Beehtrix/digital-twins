package agreement

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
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

	// REST deletes each, with a token that has delete_repo (frank's base
	// token hasn't); neither API shows it to anyone. acme/api is the base
	// world's busiest repository, with everything that goes with it.
	en.appendEvents(`{"actor":"frank","type":"token_issued","payload":{"token":"frank-delete","login":"frank","scopes":["repo","delete_repo"]}}`)
	for _, d := range []struct{ repo, token string }{
		{"acme/made-by-rest", owen.Token},
		{"frank/made-by-graphql", "frank-delete"},
		{"acme/api", owen.Token},
	} {
		if r := cl.send(http.MethodDelete, "/repos/"+d.repo, d.token, "", ""); r.status != http.StatusNoContent {
			t.Fatalf("REST delete %s: %d %s", d.repo, r.status, r.raw)
		}
		for _, login := range []string{"owen", "alice", "erin", "frank", ""} {
			wantSeen(t, en, login, d.repo, false)
		}
	}
}

// TestCollaboratorWritesReadBackAcrossAPIs (card 075): each collaborator
// write made through REST reads back the same through GraphQL's
// Repository.collaborators, as the collaborators entity compares it, and as
// each write meant. GraphQL serves no repository invitations (card 065), so
// a pending invitation shows only as the invitee not being a collaborator
// yet.
func TestCollaboratorWritesReadBackAcrossAPIs(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	cl := en.client(t, "", 100)
	owen, erin := viewerNamed("owen"), viewerNamed("erin")
	const repo = "acme/billing"

	agree := func(step string, want map[string]string) { t.Helper(); collaboratorsAgree(t, en, repo, step, want) }
	send := func(step, method, path string, v world.Viewer, body string, status int) response {
		t.Helper()
		r := cl.send(method, path, v.Token, "", body)
		if r.status != status {
			t.Fatalf("%s: %d %s", step, r.status, r.raw)
		}
		return r
	}

	agree("nothing", map[string]string{"bob": "READ", "dave": "WRITE", "erin": ""})
	send("adding a member", http.MethodPut, "/repos/"+repo+"/collaborators/bob", owen, `{"permission":"push"}`, http.StatusNoContent)
	agree("adding a member", map[string]string{"bob": "WRITE"})

	r := send("inviting a non-member", http.MethodPut, "/repos/"+repo+"/collaborators/erin", owen, `{"permission":"pull"}`, http.StatusCreated)
	agree("inviting a non-member", map[string]string{"erin": ""})
	wantSeen(t, en, "erin", repo, false)
	id := fmt.Sprint(obj(r.body)["id"])
	send("accepting", http.MethodPatch, "/user/repository_invitations/"+id, erin, "", http.StatusNoContent)
	agree("accepting", map[string]string{"erin": "READ"})
	wantSeen(t, en, "erin", repo, true)

	send("changing a grant", http.MethodPut, "/repos/"+repo+"/collaborators/erin", owen, `{"permission":"maintain"}`, http.StatusNoContent)
	agree("changing a grant", map[string]string{"erin": "MAINTAIN"})
	send("leaving", http.MethodDelete, "/repos/"+repo+"/collaborators/erin", erin, "", http.StatusNoContent)
	agree("leaving", map[string]string{"erin": ""})
	wantSeen(t, en, "erin", repo, false)
	send("removing a member's grant", http.MethodDelete, "/repos/"+repo+"/collaborators/bob", owen, "", http.StatusNoContent)
	agree("removing a member's grant", map[string]string{"bob": "READ", "dave": "WRITE"})
}

// collaboratorsAgree compares the collaborators entity on repo for the
// viewers who can and can't list them, and checks GraphQL's permission for
// each login in want ("" for not a collaborator). Each comparison has a
// client of its own: a client keeps what it learnt of each viewer's access,
// which the write before it changed.
func collaboratorsAgree(t *testing.T, en *env, repo, step string, want map[string]string) {
	t.Helper()
	cl := en.client(t, "", 100)
	rep := outcomeReport{fired: map[int]int{}, restKeys: map[string]bool{}}
	e := collaborators()
	for _, login := range []string{"owen", "alice", "dave", "erin"} {
		e.compareOne(t, cl, readCast(en), viewerNamed(login), repo, variant{name: "all"}, &rep)
	}
	g := cl.graphql(viewerNamed("owen"), `{ `+gqlRepoRoot(repo)+` { collaborators(first: 100) { edges { permission node { login } } } } }`)
	got := map[string]string{}
	for _, edge := range list(obj(obj(g.data["repository"])["collaborators"])["edges"]) {
		got[str(obj(obj(edge)["node"])["login"])] = str(obj(edge)["permission"])
	}
	for login, p := range want {
		if got[login] != p {
			t.Errorf("after %s, GraphQL's %s is %q, want %q", step, login, got[login], p)
		}
	}
}
