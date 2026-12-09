package agreement

import (
	"fmt"
	"testing"
)

// TestIssueGraphQLWritesReadBackAcrossAPIs (card 092): each issue mutation
// (unmarkIssueAsDuplicate after a close as a duplicate)
// reads back the same through both APIs, as the issue and issue labels
// entities compare it, for its writer, a reader, someone who can't read the
// private repository, and anonymously.
func TestIssueGraphQLWritesReadBackAcrossAPIs(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	cl := en.client(t, "", 100)
	alice := viewerNamed("alice")
	who := []string{"owen", "alice", "erin", "dave", ""}
	agree := func(subject string) {
		t.Helper()
		entityAgrees(t, en, plainIssueEntities()[0], subject, who...)
		entityAgrees(t, en, plainIssueEntities()[1], subject, who...)
	}
	mutate := func(step string, as string, query string) map[string]any {
		t.Helper()
		g := cl.graphql(viewerNamed(as), query)
		if len(g.errors) > 0 {
			t.Fatalf("%s: %s", step, g.raw)
		}
		return g.data
	}
	idOf := func(repo string) string {
		t.Helper()
		return str(obj(cl.graphql(alice, fmt.Sprintf(`{ repository(owner: "acme", name: %q) { id } }`, repo)).data["repository"])["id"])
	}
	nodeOf := func(repo, field, args string) string {
		t.Helper()
		return str(obj(obj(cl.graphql(alice, fmt.Sprintf(`{ repository(owner: "acme", name: %q) { %s(%s) { id } } }`, repo, field, args)).data["repository"])[field])["id"])
	}

	api := idOf("api")
	bug := str(obj(cl.get(alice, "/repos/acme/api/labels/bug").body)["node_id"])
	task := nodeOf("api", "issueType", `name: "Task"`)
	created := mutate("createIssue", "alice", fmt.Sprintf(`mutation { createIssue(input: {repositoryId: %q, title: "Cache the token", body: "It is fetched on every call.", labelIds: [%q], issueTypeId: %q}) { issue { id number } } }`, api, bug, task))
	is := obj(obj(created["createIssue"])["issue"])
	id, subject := str(is["id"]), fmt.Sprintf("acme/api#%v", is["number"])
	agree(subject)

	canonical := nodeOf("api", "issue", "number: 14")
	for _, w := range issueGraphQLWrites() {
		mutate(w.step, "alice", fmt.Sprintf(w.query, id, canonical))
		if w.agree {
			agree(subject)
		}
	}

	moved := mutate("transferIssue", "alice", fmt.Sprintf(`mutation { transferIssue(input: {issueId: %q, repositoryId: %q}) { issue { id number } } }`, id, idOf("ops")))
	to := obj(obj(moved["transferIssue"])["issue"])
	movedSubject := fmt.Sprintf("acme/ops#%v", to["number"])
	agree(subject)
	agree(movedSubject)
	mutate("deleteIssue", "owen", fmt.Sprintf(`mutation { deleteIssue(input: {issueId: %q}) { clientMutationId } }`, str(to["id"])))
	agree(movedSubject)
}

// issueGraphQLWrite is one of TestIssueGraphQLWritesReadBackAcrossAPIs's
// mutations of the issue (%[1]q) it made, with #14's ID (%[2]q), and
// whether both APIs are compared after it.
type issueGraphQLWrite struct {
	step, query string
	agree       bool
}

func issueGraphQLWrites() []issueGraphQLWrite {
	return []issueGraphQLWrite{
		{"updateIssue", `mutation { updateIssue(input: {id: %[1]q, title: "Cache the token for an hour", labelIds: [], state: CLOSED}) { issue { id } } }`, true},
		{"closeIssue", `mutation { closeIssue(input: {issueId: %[1]q, stateReason: NOT_PLANNED}) { issue { id } } }`, true},
		{"reopenIssue", `mutation { reopenIssue(input: {issueId: %[1]q}) { issue { id } } }`, true},
		{"closeIssue as a duplicate", `mutation { closeIssue(input: {issueId: %[1]q, duplicateIssueId: %[2]q}) { issue { id } } }`, true},
		{"unmarkIssueAsDuplicate", `mutation { unmarkIssueAsDuplicate(input: {duplicateId: %[1]q, canonicalId: %[2]q}) { clientMutationId } }`, true},
		{"reopenIssue again", `mutation { reopenIssue(input: {issueId: %[1]q}) { issue { id } } }`, false},
		{"lockLockable", `mutation { lockLockable(input: {lockableId: %[1]q, lockReason: TOO_HEATED}) { clientMutationId } }`, true},
		{"unlockLockable", `mutation { unlockLockable(input: {lockableId: %[1]q}) { clientMutationId } }`, false},
		{"updateIssueIssueType", `mutation { updateIssueIssueType(input: {issueId: %[1]q, issueTypeId: null}) { clientMutationId } }`, true},
	}
}
