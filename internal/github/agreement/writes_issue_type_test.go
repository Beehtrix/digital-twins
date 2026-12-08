package agreement

import (
	"fmt"
	"net/http"
	"testing"
)

// TestIssueTypeWritesReadBackAcrossAPIs (card 090): each issue type write,
// REST's create, update and delete and GraphQL's three mutations, reads back
// the same through both APIs, as the organisation's and a repository's
// issue type entities compare it.
func TestIssueTypeWritesReadBackAcrossAPIs(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	cl := en.client(t, "", 100)
	owen := viewerNamed("owen")
	who := []string{"owen", "alice", "dave", "erin", ""}
	agree := func() {
		t.Helper()
		entityAgrees(t, en, orgIssueTypes(), "acme", who...)
		entityAgrees(t, en, repoIssueTypes(), "acme/billing", who...)
	}
	send := func(step, method, path, body string, status int) map[string]any {
		t.Helper()
		r := cl.send(method, path, owen.Token, "", body)
		if r.status != status {
			t.Fatalf("%s: %d %s", step, r.status, r.raw)
		}
		return obj(r.body)
	}
	mutate := func(step, query string) map[string]any {
		t.Helper()
		g := cl.graphql(owen, query)
		if len(g.errors) > 0 {
			t.Fatalf("%s: %s", step, g.raw)
		}
		return g.data
	}

	epic := send("REST create", http.MethodPost, "/orgs/acme/issue-types", `{"name":"Epic","is_enabled":true,"description":"Big","color":"purple"}`, http.StatusOK)
	agree()
	path := fmt.Sprintf("/orgs/acme/issue-types/%v", epic["id"])
	send("REST update, disabling it", http.MethodPut, path, `{"name":"Saga","is_enabled":false,"description":null}`, http.StatusOK)
	agree()

	org := str(obj(cl.graphql(owen, `{ organization(login: "acme") { id } }`).data["organization"])["id"])
	created := mutate("createIssueType", fmt.Sprintf(`mutation { createIssueType(input: {ownerId: %q, name: "Spike", color: ORANGE, isEnabled: true}) { issueType { id } } }`, org))
	spike := str(obj(obj(created["createIssueType"])["issueType"])["id"])
	agree()
	mutate("updateIssueType", fmt.Sprintf(`mutation { updateIssueType(input: {issueTypeId: %q, name: "Research", description: "Find out"}) { issueType { name } } }`, spike))
	agree()
	mutate("deleteIssueType", fmt.Sprintf(`mutation { deleteIssueType(input: {issueTypeId: %q}) { deletedIssueTypeId } }`, spike))
	send("REST delete", http.MethodDelete, path, "", http.StatusNoContent)
	agree()
}
