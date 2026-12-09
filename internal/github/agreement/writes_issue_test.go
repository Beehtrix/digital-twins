package agreement

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// TestIssueWritesReadBackAcrossAPIs (card 091): REST's issue writes read
// back the same through both APIs where GraphQL serves what they change: a
// pull request's issue, edited, labelled, milestoned, assigned, closed,
// reopened, locked and unlocked through the issues API, as the pull request
// and its issue facet compare it. A plain issue's create, update and lock
// read back through REST as the write meant, and through GraphQL's
// Repository.issues as the repository plain issues entity compares it (card
// 093).
func TestIssueWritesReadBackAcrossAPIs(t *testing.T) {
	t.Parallel()
	w := newIssueWriter(t)
	const prIssue = "/repos/acme/api/issues/3"
	w.send("edit and facets", http.MethodPatch, prIssue, `{"title":"Rework configuration loading, again","labels":["bug"],"assignees":["bob"],"milestone":1}`, http.StatusOK)
	w.agree()
	w.send("close", http.MethodPatch, prIssue, `{"state":"closed"}`, http.StatusOK)
	w.agree()
	w.send("reopen", http.MethodPatch, prIssue, `{"state":"open","labels":[],"assignees":[],"milestone":null}`, http.StatusOK)
	w.agree()
	w.send("lock", http.MethodPut, prIssue+"/lock", `{"lock_reason":"too heated"}`, http.StatusNoContent)
	w.want("lock", prIssue, map[string]any{"locked": true, "active_lock_reason": "too heated"})
	w.agree()
	w.send("unlock", http.MethodDelete, prIssue+"/lock", "", http.StatusNoContent)
	w.agree()

	is := w.send("create", http.MethodPost, "/repos/acme/api/issues", `{"title":"Agreement issue","labels":["bug"],"type":"Bug"}`, http.StatusCreated)
	path := fmt.Sprintf("/repos/acme/api/issues/%v", is["number"])
	w.send("update", http.MethodPatch, path, `{"state":"closed","state_reason":"not_planned","type":"Task"}`, http.StatusOK)
	w.send("lock", http.MethodPut, path+"/lock", "", http.StatusNoContent)
	w.want("plain issue", path, map[string]any{"state": "closed", "state_reason": "not_planned", "locked": true, "title": "Agreement issue"})
	if typ := obj(obj(w.cl.send(http.MethodGet, path, w.alice.Token, "", "").body)["type"]); typ["name"] != "Task" {
		t.Errorf("the plain issue's type: %v", typ)
	}
	w.agree()
}

// issueWriter sends alice's issue writes and compares what they change.
type issueWriter struct {
	t     *testing.T
	en    *env
	cl    *client
	alice world.Viewer
}

func newIssueWriter(t *testing.T) *issueWriter {
	t.Helper()
	en := newEnv(t)
	return &issueWriter{t: t, en: en, cl: en.client(t, "", 100), alice: viewerNamed("alice")}
}

// agree compares acme/api#3 as a pull request and as an issue, and the
// repository's issues (both lists), as each viewer.
func (w *issueWriter) agree() {
	w.t.Helper()
	who := []string{"owen", "alice", "dana", "erin", ""}
	entityAgrees(w.t, w.en, entityNamed(w.t, "pull request"), "acme/api#3", who...)
	entityAgrees(w.t, w.en, entityNamed(w.t, "pull request as an issue"), "acme/api#3", who...)
	entityAgrees(w.t, w.en, entityNamed(w.t, "repository issues"), "acme/api", who...)
	entityAgrees(w.t, w.en, entityNamed(w.t, "repository plain issues"), "acme/api", who...)
}

func (w *issueWriter) send(step, method, path, body string, status int) map[string]any {
	w.t.Helper()
	r := w.cl.send(method, path, w.alice.Token, "", body)
	if r.status != status {
		w.t.Fatalf("%s: %d %s", step, r.status, r.raw)
	}
	return obj(r.body)
}

// want reads path back as alice and checks fields.
func (w *issueWriter) want(step, path string, fields map[string]any) {
	w.t.Helper()
	got := obj(w.cl.send(http.MethodGet, path, w.alice.Token, "", "").body)
	for k, v := range fields {
		if fmt.Sprint(got[k]) != fmt.Sprint(v) {
			w.t.Errorf("%s: %s %s = %v, want %v", step, path, k, got[k], v)
		}
	}
}
