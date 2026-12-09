package agreement

import (
	"fmt"
	"net/http"
	"testing"
)

// TestAssigneeAndReactionWritesReadBackAcrossAPIs (card 096): REST's assignee
// and reaction writes, and GraphQL's assignee and reaction mutations, read
// back the same through both APIs: an issue's assignees and reactions (the
// lists, and the rollup of the issue itself), a pull request's, the review
// comment's, and who can be assigned, as the owner, a writer, a reader,
// someone outside the organisation and anonymously.
func TestAssigneeAndReactionWritesReadBackAcrossAPIs(t *testing.T) {
	t.Parallel()
	w := newIssueWriter(t)
	who := []string{"owen", "alice", "dana", "erin", ""}
	is := w.send("create issue", http.MethodPost, "/repos/acme/api/issues", `{"title":"People agree"}`, http.StatusCreated)
	issue := fmt.Sprintf("acme/api#%v", is["number"])
	path := fmt.Sprintf("/repos/acme/api/issues/%v", is["number"])
	comment := w.send("comment", http.MethodPost, path+"/comments", `{"body":"React to this"}`, http.StatusCreated)
	commentPath := fmt.Sprintf("/repos/acme/api/issues/comments/%v", comment["id"])
	prComment := w.send("comment on the pull request", http.MethodPost, "/repos/acme/api/issues/3/comments", `{"body":"React to this too"}`, http.StatusCreated)
	prCommentPath := fmt.Sprintf("/repos/acme/api/issues/comments/%v", prComment["id"])
	agree := func() {
		t.Helper()
		entityAgrees(t, w.en, entityNamed(t, "issue assignees"), issue, who...)
		entityAgrees(t, w.en, entityNamed(t, "issue reactions"), issue, who...)
		entityAgrees(t, w.en, entityNamed(t, "issue comments"), issue, who...)
		entityAgrees(t, w.en, entityNamed(t, "issue comment reactions"), "acme/api#3", who...)
		entityAgrees(t, w.en, entityNamed(t, "issue"), issue, who...)
		entityAgrees(t, w.en, entityNamed(t, "assignable users"), "acme/api", who...)
		entityAgrees(t, w.en, entityNamed(t, "pull request assignees"), "acme/api#3", who...)
		entityAgrees(t, w.en, entityNamed(t, "pull request reactions"), "acme/api#3", who...)
	}
	agree()
	as := func(login, method, p, body string, status int) map[string]any {
		t.Helper()
		r := w.cl.send(method, p, viewerNamed(login).Token, "", body)
		if r.status != status {
			t.Fatalf("%s %s as %s: %d %s", method, p, login, r.status, r.raw)
		}
		return obj(r.body)
	}

	// Assignees over REST, on a plain issue and a pull request: added
	// (kept in user ID order), one taken off, the same again.
	w.send("assign", http.MethodPost, path+"/assignees", `{"assignees":["bob","alice"]}`, http.StatusCreated)
	w.want("assigned", path, map[string]any{"comments": 1})
	agree()
	w.send("unassign", http.MethodDelete, path+"/assignees", `{"assignees":["alice"]}`, http.StatusOK)
	w.send("unassign the same", http.MethodDelete, path+"/assignees", `{"assignees":["alice"]}`, http.StatusOK)
	w.send("assign a pull request", http.MethodPost, "/repos/acme/api/issues/3/assignees", `{"assignees":["bob"]}`, http.StatusCreated)
	agree()
	w.send("unassign a pull request", http.MethodDelete, "/repos/acme/api/issues/3/assignees", `{"assignees":["bob"]}`, http.StatusOK)

	restReactions(t, w, agree, path, commentPath, prCommentPath, as)

	reviewCommentReactions(t, w, who)
	peopleMutations(t, w, issue, who)
}

// restReactions is the reaction half of the REST writes: as three viewers a
// new one is 201, the same again 200, one of its own is taken back and
// another's is refused.
func restReactions(t *testing.T, w *issueWriter, agree func(), path, commentPath, prCommentPath string, as func(login, method, p, body string, status int) map[string]any) {
	t.Helper()
	as("alice", http.MethodPost, path+"/reactions", `{"content":"+1"}`, http.StatusCreated)
	as("alice", http.MethodPost, path+"/reactions", `{"content":"+1"}`, http.StatusOK)
	bobs := as("bob", http.MethodPost, path+"/reactions", `{"content":"heart"}`, http.StatusCreated)
	as("dana", http.MethodPost, commentPath+"/reactions", `{"content":"rocket"}`, http.StatusCreated)
	as("dana", http.MethodPost, prCommentPath+"/reactions", `{"content":"rocket"}`, http.StatusCreated)
	as("erin", http.MethodPost, "/repos/acme/api/issues/3/reactions", `{"content":"eyes"}`, http.StatusCreated)
	agree()
	as("dana", http.MethodDelete, fmt.Sprintf("%s/reactions/%v", path, bobs["id"]), "", http.StatusForbidden)
	as("bob", http.MethodDelete, fmt.Sprintf("%s/reactions/%v", path, bobs["id"]), "", http.StatusNoContent)
	agree()
	r := w.send("react to the comment", http.MethodPost, commentPath+"/reactions", `{"content":"laugh"}`, http.StatusCreated)
	w.send("take it back", http.MethodDelete, fmt.Sprintf("%s/reactions/%v", commentPath, r["id"]), "", http.StatusNoContent)
	agree()

}

// reviewCommentReactions is the REST half for a review comment of
// acme/api#3 (pulled forward from milestone 4).
func reviewCommentReactions(t *testing.T, w *issueWriter, who []string) {
	t.Helper()
	comments := w.cl.send(http.MethodGet, "/repos/acme/api/pulls/3/comments", w.alice.Token, "", "")
	items, _ := comments.body.([]any)
	if len(items) == 0 {
		t.Fatalf("the base world's acme/api#3 has no review comments: %s", comments.raw)
	}
	cp := fmt.Sprintf("/repos/acme/api/pulls/comments/%v", obj(items[0])["id"])
	r := w.send("react to a review comment", http.MethodPost, cp+"/reactions", `{"content":"hooray"}`, http.StatusCreated)
	entityAgrees(t, w.en, entityNamed(t, "review comment reactions"), "acme/api#3", who...)
	w.send("take it back", http.MethodDelete, fmt.Sprintf("%s/reactions/%v", cp, r["id"]), "", http.StatusNoContent)
	entityAgrees(t, w.en, entityNamed(t, "review comment reactions"), "acme/api#3", who...)
}

// peopleMutations is the GraphQL half: the three assignee mutations and the
// two reaction ones, on an issue and its comment.
func peopleMutations(t *testing.T, w *issueWriter, issue string, who []string) {
	t.Helper()
	cl := w.cl
	mutate := func(step, query string) map[string]any {
		t.Helper()
		g := cl.graphql(w.alice, query)
		if len(g.errors) > 0 {
			t.Fatalf("%s: %s", step, g.raw)
		}
		return g.data
	}
	number := issue[len("acme/api#"):]
	issueID := str(obj(obj(cl.graphql(w.alice, `{ repository(owner: "acme", name: "api") { issue(number: `+number+`) { id } } }`).data["repository"])["issue"])["id"])
	user := func(login string) string {
		return str(obj(cl.graphql(w.alice, `{ user(login: "`+login+`") { id } }`).data["user"])["id"])
	}
	bob, mia := user("bob"), user("mia")
	agree := func() {
		t.Helper()
		entityAgrees(t, w.en, entityNamed(t, "issue assignees"), issue, who...)
		entityAgrees(t, w.en, entityNamed(t, "issue reactions"), issue, who...)
		entityAgrees(t, w.en, entityNamed(t, "issue"), issue, who...)
	}
	mutate("addAssigneesToAssignable", fmt.Sprintf(`mutation { addAssigneesToAssignable(input: {assignableId: %q, assigneeIds: [%q, %q]}) { assignable { ... on Issue { number } } } }`, issueID, mia, bob))
	agree()
	mutate("removeAssigneesFromAssignable", fmt.Sprintf(`mutation { removeAssigneesFromAssignable(input: {assignableId: %q, assigneeIds: [%q]}) { clientMutationId } }`, issueID, mia))
	agree()
	mutate("replaceActorsForAssignable", fmt.Sprintf(`mutation { replaceActorsForAssignable(input: {assignableId: %q, actorIds: [%q]}) { clientMutationId } }`, issueID, mia))
	agree()
	got := mutate("addReaction", fmt.Sprintf(`mutation { addReaction(input: {subjectId: %q, content: ROCKET}) { reaction { content user { login } } reactionGroups { content viewerHasReacted reactors(first: 5) { totalCount nodes { ... on User { login } } edges { reactedAt } } } subject { ... on Issue { number } } } }`, issueID))
	if groups, _ := obj(got["addReaction"])["reactionGroups"].([]any); len(groups) != 8 {
		t.Errorf("the reaction groups: %v", got)
	}
	agree()
	mutate("removeReaction", fmt.Sprintf(`mutation { removeReaction(input: {subjectId: %q, content: ROCKET}) { clientMutationId } }`, issueID))
	agree()
}
