package agreement

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// TestCollaboratorWritesReadBackAcrossAPIs (card 075): each collaborator
// and invitation write made through REST reads back the same through
// GraphQL's Repository.collaborators, as the collaborators entity compares
// it, and as each write meant. GraphQL serves no repository invitations
// (card 065), so an invitation shows only through what it grants once
// accepted (an update's permission), or doesn't (a decline, a cancel).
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
	send("changing the invitation", http.MethodPatch, "/repos/"+repo+"/invitations/"+id, owen, `{"permissions":"triage"}`, http.StatusOK)
	agree("changing the invitation", map[string]string{"erin": ""})
	send("accepting", http.MethodPatch, "/user/repository_invitations/"+id, erin, "", http.StatusNoContent)
	agree("accepting", map[string]string{"erin": "TRIAGE"})
	wantSeen(t, en, "erin", repo, true)

	send("changing a grant", http.MethodPut, "/repos/"+repo+"/collaborators/erin", owen, `{"permission":"maintain"}`, http.StatusNoContent)
	agree("changing a grant", map[string]string{"erin": "MAINTAIN"})
	send("leaving", http.MethodDelete, "/repos/"+repo+"/collaborators/erin", erin, "", http.StatusNoContent)
	agree("leaving", map[string]string{"erin": ""})
	wantSeen(t, en, "erin", repo, false)
	send("removing a member's grant", http.MethodDelete, "/repos/"+repo+"/collaborators/bob", owen, "", http.StatusNoContent)
	agree("removing a member's grant", map[string]string{"bob": "READ", "dave": "WRITE"})

	// An invitation declined, and one cancelled, grant nothing.
	r = send("inviting again", http.MethodPut, "/repos/"+repo+"/collaborators/erin", owen, `{"permission":"push"}`, http.StatusCreated)
	send("declining", http.MethodDelete, "/user/repository_invitations/"+fmt.Sprint(obj(r.body)["id"]), erin, "", http.StatusNoContent)
	agree("declining", map[string]string{"erin": ""})
	r = send("inviting once more", http.MethodPut, "/repos/"+repo+"/collaborators/erin", owen, `{"permission":"push"}`, http.StatusCreated)
	send("cancelling", http.MethodDelete, "/repos/"+repo+"/invitations/"+fmt.Sprint(obj(r.body)["id"]), owen, "", http.StatusNoContent)
	agree("cancelling", map[string]string{"erin": ""})
	wantSeen(t, en, "erin", repo, false)
}

// collaboratorsAgree compares the collaborators entity on repo for the
// viewers who can and can't list them, and checks GraphQL's permission for
// each login in want ("" for not a collaborator).
func collaboratorsAgree(t *testing.T, en *env, repo, step string, want map[string]string) {
	t.Helper()
	entityAgrees(t, en, collaborators(), repo, "owen", "alice", "dave", "erin")
	g := en.client(t, "", 100).graphql(viewerNamed("owen"), `{ `+gqlRepoRoot(repo)+` { collaborators(first: 100) { edges { permission node { login } } } } }`)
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
