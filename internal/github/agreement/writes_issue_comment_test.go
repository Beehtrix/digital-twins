package agreement

import (
	"fmt"
	"net/http"
	"testing"
)

// TestIssueCommentWritesReadBackAcrossAPIs (card 094): REST's comment writes
// and GraphQL's mutations read back the same through both APIs, on a plain
// issue (the issue comments entity) and a pull request (the pull request
// comments entity), for the owner, the writer, a reader, someone outside the
// organisation and anonymously.
func TestIssueCommentWritesReadBackAcrossAPIs(t *testing.T) {
	t.Parallel()
	w := newIssueWriter(t)
	who := []string{"owen", "alice", "dana", "erin", ""}
	agree := func(subject string) {
		t.Helper()
		entityAgrees(t, w.en, entityNamed(t, "issue comments"), subject, who...)
		entityAgrees(t, w.en, entityNamed(t, "pull request comments"), "acme/api#3", who...)
	}

	// REST on a plain issue and on a pull request.
	is := w.send("create issue", http.MethodPost, "/repos/acme/api/issues", `{"title":"Comments agree"}`, http.StatusCreated)
	subject := fmt.Sprintf("acme/api#%v", is["number"])
	path := fmt.Sprintf("/repos/acme/api/issues/%v", is["number"])
	first := w.send("create", http.MethodPost, path+"/comments", `{"body":"A plain comment."}`, http.StatusCreated)
	w.send("create on a pull request", http.MethodPost, "/repos/acme/api/issues/3/comments", `{"body":"On the pull request."}`, http.StatusCreated)
	agree(subject)
	comment := fmt.Sprintf("/repos/acme/api/issues/comments/%v", first["id"])
	w.send("update", http.MethodPatch, comment, `{"body":"An edited comment."}`, http.StatusOK)
	agree(subject)
	w.send("pin", http.MethodPut, comment+"/pin", "", http.StatusOK)
	w.want("pin", comment, map[string]any{"body": "An edited comment."})
	agree(subject)
	w.send("unpin", http.MethodDelete, comment+"/pin", "", http.StatusNoContent)
	agree(subject)
	second := w.send("create again", http.MethodPost, path+"/comments", `{"body":"Another."}`, http.StatusCreated)
	w.send("delete", http.MethodDelete, fmt.Sprintf("/repos/acme/api/issues/comments/%v", second["id"]), "", http.StatusNoContent)
	agree(subject)

	issueCommentGraphQLWrites(t, w, is, subject, agree)
}

// issueCommentGraphQLWrites is the GraphQL half of the test above.
func issueCommentGraphQLWrites(t *testing.T, w *issueWriter, is map[string]any, subject string, agree func(string)) {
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
	issueID := str(obj(obj(cl.graphql(w.alice, fmt.Sprintf(`{ repository(owner: "acme", name: "api") { issue(number: %v) { id } } }`, is["number"])).data["repository"])["issue"])["id"])
	added := mutate("addComment", fmt.Sprintf(`mutation { addComment(input: {subjectId: %q, body: "From GraphQL."}) { commentEdge { node { id } } } }`, issueID))
	id := str(obj(obj(obj(added["addComment"])["commentEdge"])["node"])["id"])
	agree(subject)
	mutate("updateIssueComment", fmt.Sprintf(`mutation { updateIssueComment(input: {id: %q, body: "Edited from GraphQL."}) { clientMutationId } }`, id))
	mutate("pinIssueComment", fmt.Sprintf(`mutation { pinIssueComment(input: {issueCommentId: %q}) { clientMutationId } }`, id))
	agree(subject)
	mutate("minimizeComment", fmt.Sprintf(`mutation { minimizeComment(input: {subjectId: %q, classifier: OFF_TOPIC}) { clientMutationId } }`, id))
	agree(subject)
	mutate("unminimizeComment", fmt.Sprintf(`mutation { unminimizeComment(input: {subjectId: %q}) { clientMutationId } }`, id))
	mutate("unpinIssueComment", fmt.Sprintf(`mutation { unpinIssueComment(input: {issueCommentId: %q}) { clientMutationId } }`, id))
	agree(subject)
	mutate("deleteIssueComment", fmt.Sprintf(`mutation { deleteIssueComment(input: {id: %q}) { clientMutationId } }`, id))
	agree(subject)
}
