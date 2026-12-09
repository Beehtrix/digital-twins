package agreement

import (
	"fmt"
	"net/http"
	"testing"
)

// TestLabelAndMilestoneWritesReadBackAcrossAPIs (card 095): REST's label and
// milestone writes, and GraphQL's label mutations, read back the same through
// both APIs: a repository's labels and milestones (the lists and each one),
// and an issue's labels and milestone, for the owner, the writer, a reader,
// someone outside the organisation and (but for an issue's list of labels,
// which GitHub answers an anonymous caller 422) anonymously.
func TestLabelAndMilestoneWritesReadBackAcrossAPIs(t *testing.T) {
	t.Parallel()
	w := newIssueWriter(t)
	who := []string{"owen", "alice", "dana", "erin", ""}
	signedIn := []string{"owen", "alice", "dana", "erin"}
	is := w.send("create issue", http.MethodPost, "/repos/acme/api/issues", `{"title":"Labels agree"}`, http.StatusCreated)
	issue := fmt.Sprintf("acme/api#%v", is["number"])
	path := fmt.Sprintf("/repos/acme/api/issues/%v", is["number"])
	agreeLabels := func() {
		t.Helper()
		entityAgrees(t, w.en, entityNamed(t, "repository labels"), "acme/api", who...)
		entityAgrees(t, w.en, entityNamed(t, "repository label by name"), "acme/api", who...)
		entityAgrees(t, w.en, entityNamed(t, "issue labels"), issue, who...)
		entityAgrees(t, w.en, entityNamed(t, "labels of an issue, listed"), issue, signedIn...)
		entityAgrees(t, w.en, entityNamed(t, "issue"), issue, who...)
	}

	// A repository's labels over REST.
	w.send("create label", http.MethodPost, "/repos/acme/api/labels", `{"name":"triaged","color":"fbca04","description":"Seen by someone"}`, http.StatusCreated)
	w.send("update label", http.MethodPatch, "/repos/acme/api/labels/triaged", `{"new_name":"seen","color":"c5def5","description":"Seen"}`, http.StatusOK)
	agreeLabels()
	// An issue's labels over REST: added (one the repository lacks is made),
	// set, one taken off, then all.
	w.send("add labels", http.MethodPost, path+"/labels", `{"labels":["seen","bug","brand-new"]}`, http.StatusOK)
	agreeLabels()
	w.send("set labels", http.MethodPut, path+"/labels", `["documentation","seen"]`, http.StatusOK)
	agreeLabels()
	w.send("remove label", http.MethodDelete, path+"/labels/seen", "", http.StatusOK)
	agreeLabels()
	w.send("remove all labels", http.MethodDelete, path+"/labels", "", http.StatusNoContent)
	w.send("add again", http.MethodPost, path+"/labels", `{"labels":["seen"]}`, http.StatusOK)
	w.send("delete label", http.MethodDelete, "/repos/acme/api/labels/seen", "", http.StatusNoContent)
	agreeLabels()

	milestoneWrites(t, w, issue, path, who)

	labelMutations(t, w, issue, signedIn)
}

// milestoneWrites is the milestone half of the test above: REST's, and an
// issue put in one.
func milestoneWrites(t *testing.T, w *issueWriter, issue, path string, who []string) {
	t.Helper()
	m := w.send("create milestone", http.MethodPost, "/repos/acme/api/milestones", `{"title":"v9","description":"Nine","due_on":"2027-03-01T00:00:00Z"}`, http.StatusCreated)
	milestone := fmt.Sprintf("acme/api#%v", m["number"])
	mpath := fmt.Sprintf("/repos/acme/api/milestones/%v", m["number"])
	agreeMilestones := func() {
		t.Helper()
		entityAgrees(t, w.en, entityNamed(t, "repository milestones"), "acme/api", who...)
		entityAgrees(t, w.en, entityNamed(t, "milestone"), milestone, who...)
		entityAgrees(t, w.en, entityNamed(t, "issue"), issue, who...)
	}
	agreeMilestones()
	w.send("milestone the issue", http.MethodPatch, path, fmt.Sprintf(`{"milestone":%v}`, m["number"]), http.StatusOK)
	agreeMilestones()
	w.send("update milestone", http.MethodPatch, mpath, `{"title":"v9.0","state":"closed","due_on":"2027-04-01T00:00:00Z"}`, http.StatusOK)
	w.want("closed", mpath, map[string]any{"state": "closed", "open_issues": 1})
	agreeMilestones()
	w.send("delete milestone", http.MethodDelete, mpath, "", http.StatusNoContent)
	agreeMilestones()

}

// labelMutations is the GraphQL half of the test above.
func labelMutations(t *testing.T, w *issueWriter, issue string, signedIn []string) {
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
	repoID := str(obj(cl.graphql(w.alice, `{ repository(owner: "acme", name: "api") { id } }`).data["repository"])["id"])
	issueID := str(obj(obj(cl.graphql(w.alice, `{ repository(owner: "acme", name: "api") { issue(number: `+issue[len("acme/api#"):]+`) { id } } }`).data["repository"])["issue"])["id"])
	created := mutate("createLabel", fmt.Sprintf(`mutation { createLabel(input: {repositoryId: %q, name: "from-graphql", color: "0e8a16", description: "Made over GraphQL"}) { label { id } } }`, repoID))
	label := str(obj(obj(created["createLabel"])["label"])["id"])
	other := str(obj(obj(mutate("createLabel", fmt.Sprintf(`mutation { createLabel(input: {repositoryId: %q, name: "second", color: "d73a4a"}) { label { id } } }`, repoID))["createLabel"])["label"])["id"])
	agree := func() {
		t.Helper()
		entityAgrees(t, w.en, entityNamed(t, "repository labels"), "acme/api", append(signedIn, "")...)
		entityAgrees(t, w.en, entityNamed(t, "issue labels"), issue, append(signedIn, "")...)
		entityAgrees(t, w.en, entityNamed(t, "labels of an issue, listed"), issue, signedIn...)
	}
	agree()
	mutate("updateLabel", fmt.Sprintf(`mutation { updateLabel(input: {id: %q, name: "renamed", color: "c5def5"}) { label { id } } }`, label))
	mutate("addLabelsToLabelable", fmt.Sprintf(`mutation { addLabelsToLabelable(input: {labelableId: %q, labelIds: [%q, %q]}) { clientMutationId } }`, issueID, label, other))
	agree()
	mutate("removeLabelsFromLabelable", fmt.Sprintf(`mutation { removeLabelsFromLabelable(input: {labelableId: %q, labelIds: [%q]}) { clientMutationId } }`, issueID, label))
	agree()
	mutate("clearLabelsFromLabelable", fmt.Sprintf(`mutation { clearLabelsFromLabelable(input: {labelableId: %q}) { clientMutationId } }`, issueID))
	mutate("deleteLabel", fmt.Sprintf(`mutation { deleteLabel(input: {id: %q}) { clientMutationId } }`, label))
	agree()
}
