package rest

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// Sub-issues, parents and dependencies over REST (card 097), on the base
// world's acme/api#13 and #14 (plain issues), with more opened here, and
// ops#4 in the private repository of the same owner. Alice has write, dana
// only reads, and erin isn't in acme.

// openIssue opens a plain issue as alice and returns its number.
func openIssue(t *testing.T, f *fixture, repo, title string) int {
	t.Helper()
	r := f.send(http.MethodPost, world.Alice, "/repos/"+repo+"/issues", fmt.Sprintf(`{"title":%q}`, title))
	wantStatus(t, r, http.StatusCreated, "")
	return num(t, r.object(t), "number")
}

func databaseID(t *testing.T, f *fixture, path string) int {
	t.Helper()
	return num(t, f.get(world.Alice, path).object(t), "id")
}

func numbersOf(t *testing.T, items []map[string]any) []int {
	t.Helper()
	out := make([]int, len(items))
	for i, it := range items {
		out[i] = num(t, it, "number")
	}
	return out
}

func summaryOf(t *testing.T, o map[string]any, key string) map[string]any {
	t.Helper()
	return sub(t, o, key)
}

const apiIssues = "/repos/acme/api/issues/"

// subWorld is a fresh issue, "Epic", and the plain issues the tests link to
// it: #13 (closed), #14, and ops#4 (closed, in the private repository).
type subWorld struct {
	f                 *fixture
	pPath             string
	id13, id14, idOps int
	parentNumber      int
}

func newSubWorld(t *testing.T) subWorld {
	t.Helper()
	f := newBase(t)
	n := openIssue(t, f, "acme/api", "Epic")
	return subWorld{
		f: f, parentNumber: n, pPath: fmt.Sprintf("%s%d", apiIssues, n),
		id13: databaseID(t, f, apiIssues+"13"), id14: databaseID(t, f, apiIssues+"14"), idOps: databaseID(t, f, "/repos/acme/ops/issues/4"),
	}
}

func (w subWorld) add(t *testing.T, path string, id int, extra string, status int) reply {
	t.Helper()
	r := w.f.send(http.MethodPost, world.Alice, path+"/sub_issues", fmt.Sprintf(`{"sub_issue_id":%d%s}`, id, extra))
	wantStatus(t, r, status, "")
	return r
}

func (w subWorld) list(t *testing.T, who string) []int {
	t.Helper()
	return numbersOf(t, w.f.get(who, w.pPath+"/sub_issues").list(t))
}

// A closed sub-issue is counted completed (captured: issues-rest 222); the
// answer is the parent, 201, with its repository and its URL as the
// Location, and without closed_by; the list is in the order added, with
// parent_issue_url, and a reader who can't see ops lists two.
func TestSubIssuesAdded(t *testing.T) {
	w := newSubWorld(t)
	r := w.add(t, w.pPath, w.idOps, "", http.StatusCreated)
	o := r.object(t)
	if sum := summaryOf(t, o, "sub_issues_summary"); num(t, sum, "total") != 1 || num(t, sum, "completed") != 1 || num(t, sum, "percent_completed") != 100 {
		t.Errorf("summary with a closed sub-issue: %v", sum)
	}
	if _, ok := o["closed_by"]; ok {
		t.Errorf("the answer has closed_by")
	}
	if str(t, sub(t, o, "repository"), "full_name") != "acme/api" || !strings.HasSuffix(r.Header.Get("Location"), w.pPath) {
		t.Errorf("repository or Location: %q %v", r.Header.Get("Location"), o["repository"])
	}
	w.add(t, w.pPath, w.id13, "", http.StatusCreated)
	r = w.add(t, w.pPath, w.id14, "", http.StatusCreated)
	if sum := summaryOf(t, r.object(t), "sub_issues_summary"); num(t, sum, "total") != 3 {
		t.Errorf("three sub-issues: %v", sum)
	}
	list := w.f.get(world.Alice, w.pPath+"/sub_issues").list(t)
	if got := numbersOf(t, list); !slices.Equal(got, []int{4, 13, 14}) || !strings.HasSuffix(str(t, list[0], "parent_issue_url"), w.pPath) {
		t.Errorf("sub-issues: %v, parent_issue_url %v", got, list[0]["parent_issue_url"])
	}
	if got := w.list(t, world.Erin); !slices.Equal(got, []int{13, 14}) {
		t.Errorf("sub-issues as erin, who can't read ops: %v", got)
	}
	if got := w.f.get("", w.pPath+"/sub_issues").list(t); len(got) != 0 {
		t.Errorf("anonymous sub-issues: %v", got) // captured: issues-rest 227
	}
	if lk := w.f.get(world.Alice, w.pPath+"/sub_issues?per_page=1").Header.Get("Link"); !strings.Contains(lk, `rel="next"`) {
		t.Errorf("Link: %q", lk)
	}
}

// Reprioritised before and after another, and the parent over get-parent.
func TestSubIssuesPriorityAndParent(t *testing.T) {
	w := newSubWorld(t)
	for _, id := range []int{w.idOps, w.id13, w.id14} {
		w.add(t, w.pPath, id, "", http.StatusCreated)
	}
	prio := func(body string) {
		t.Helper()
		wantStatus(t, w.f.send(http.MethodPatch, world.Alice, w.pPath+"/sub_issues/priority", body), http.StatusOK, "")
	}
	prio(fmt.Sprintf(`{"sub_issue_id":%d,"before_id":%d}`, w.id14, w.idOps))
	prio(fmt.Sprintf(`{"sub_issue_id":%d,"after_id":%d}`, w.idOps, w.id13))
	if got := w.list(t, world.Alice); !slices.Equal(got, []int{14, 13, 4}) {
		t.Errorf("after reprioritising: %v", got)
	}
	r := w.f.get(world.Alice, apiIssues+"13/parent")
	wantStatus(t, r, http.StatusOK, "")
	if num(t, r.object(t), "number") != w.parentNumber {
		t.Errorf("parent: %s", r.Raw)
	}
	wantStatus(t, w.f.get(world.Alice, w.pPath+"/parent"), http.StatusNotFound, "No parent issue found")
	// Neither or both anchors, and issues that aren't sub-issues, aren't implemented.
	w.f.refused(t, http.MethodPatch, world.Alice, w.pPath+"/sub_issues/priority", fmt.Sprintf(`{"sub_issue_id":%d}`, w.id13), http.StatusNotImplemented)
}

// The 422s have GitHub's message (captured), a reader is a 404 (captured:
// charlie) and anonymous a 401, and a cycle, a pull request and an ID that
// finds nothing aren't implemented.
func TestSubIssueRefusals(t *testing.T) {
	w := newSubWorld(t)
	w.add(t, w.pPath, w.id13, "", http.StatusCreated)
	const prefix = "An error occurred while adding the sub-issue to the parent issue. "
	dup := prefix + "Issue may not contain duplicate sub-issues and Sub issue may only have one parent"
	wantStatus(t, w.add(t, w.pPath, w.id13, "", http.StatusUnprocessableEntity), http.StatusUnprocessableEntity, dup)
	other := fmt.Sprintf("%s%d", apiIssues, openIssue(t, w.f, "acme/api", "Another epic"))
	wantStatus(t, w.add(t, other, w.id13, "", http.StatusUnprocessableEntity), http.StatusUnprocessableEntity, dup)
	self := databaseID(t, w.f, w.pPath)
	wantStatus(t, w.add(t, w.pPath, self, "", http.StatusUnprocessableEntity), http.StatusUnprocessableEntity, prefix+"Sub issue cannot be the same as the parent issue")
	body := fmt.Sprintf(`{"sub_issue_id":%d}`, w.id14)
	w.f.refused(t, http.MethodPost, world.Dana, other+"/sub_issues", body, http.StatusNotFound)
	w.f.refused(t, http.MethodPost, "", other+"/sub_issues", body, http.StatusUnauthorized)
	w.f.refused(t, http.MethodPost, world.Alice, apiIssues+"13/sub_issues", fmt.Sprintf(`{"sub_issue_id":%d}`, self), http.StatusNotImplemented)
	w.f.refused(t, http.MethodPost, world.Alice, w.pPath+"/sub_issues", `{"sub_issue_id":1}`, http.StatusNotImplemented)
	w.f.refused(t, http.MethodPost, world.Alice, apiIssues+"3/sub_issues", fmt.Sprintf(`{"sub_issue_id":%d}`, w.id13), http.StatusNotImplemented)
}

// replace_parent moves a sub-issue, and removing answers the parent as it
// was (captured), then 404 for what isn't a sub-issue.
func TestSubIssuesReplacedAndRemoved(t *testing.T) {
	w := newSubWorld(t)
	w.add(t, w.pPath, w.id13, "", http.StatusCreated)
	w.add(t, w.pPath, w.id14, "", http.StatusCreated)
	other := fmt.Sprintf("%s%d", apiIssues, openIssue(t, w.f, "acme/api", "Another epic"))
	w.add(t, other, w.id13, `,"replace_parent":true`, http.StatusCreated)
	if got := w.list(t, world.Alice); !slices.Equal(got, []int{14}) {
		t.Errorf("sub-issues after replacing a parent: %v", got)
	}
	r := w.f.send(http.MethodDelete, world.Alice, w.pPath+"/sub_issue", fmt.Sprintf(`{"sub_issue_id":%d}`, w.id14))
	wantStatus(t, r, http.StatusOK, "")
	if sum := summaryOf(t, r.object(t), "sub_issues_summary"); num(t, sum, "total") != 1 {
		t.Errorf("the answer to a removal is the parent before it: %v", sum)
	}
	wantStatus(t, w.f.send(http.MethodDelete, world.Alice, w.pPath+"/sub_issue", fmt.Sprintf(`{"sub_issue_id":%d}`, w.id14)), http.StatusNotFound, "Not Found")
	if sum := summaryOf(t, w.f.get(world.Alice, w.pPath).object(t), "sub_issues_summary"); num(t, sum, "total") != 0 {
		t.Errorf("after the removal: %v", sum)
	}
}

func TestDependencySummaries(t *testing.T) {
	f := newBase(t)
	id13 := databaseID(t, f, apiIssues+"13")
	// 14 is blocked by 13, which is closed in the base world, so it counts in
	// the total and not among the open ones (captured: issues-rest 237 counted
	// an open blocker in both); the answer is 14, 201.
	r := f.send(http.MethodPost, world.Alice, apiIssues+"14/dependencies/blocked_by", fmt.Sprintf(`{"issue_id":%d}`, id13))
	wantStatus(t, r, http.StatusCreated, "")
	if sum := summaryOf(t, r.object(t), "issue_dependencies_summary"); num(t, sum, "blocked_by") != 0 || num(t, sum, "total_blocked_by") != 1 || num(t, sum, "blocking") != 0 {
		t.Errorf("14's summary: %v", sum)
	}
	if !strings.HasSuffix(r.Header.Get("Location"), apiIssues+"14") {
		t.Errorf("Location %q", r.Header.Get("Location"))
	}
	wantStatus(t, f.send(http.MethodPatch, world.Alice, apiIssues+"13", `{"state":"open"}`), http.StatusOK, "")
	if sum := summaryOf(t, f.get(world.Alice, apiIssues+"14").object(t), "issue_dependencies_summary"); num(t, sum, "blocked_by") != 1 {
		t.Errorf("14's summary with 13 open: %v", sum)
	}
	// A closed blocked issue isn't counted open (captured: 238).
	wantStatus(t, f.send(http.MethodPatch, world.Alice, apiIssues+"14", `{"state":"closed"}`), http.StatusOK, "")
	if sum := summaryOf(t, f.get(world.Alice, apiIssues+"13").object(t), "issue_dependencies_summary"); num(t, sum, "blocking") != 0 || num(t, sum, "total_blocking") != 1 {
		t.Errorf("13's summary with 14 closed: %v", sum)
	}
}

// The lists, both ways, and empty for an anonymous caller (captured: issues-rest 239).
func TestDependencyLists(t *testing.T) {
	f := newBase(t)
	id13 := databaseID(t, f, apiIssues+"13")
	wantStatus(t, f.send(http.MethodPost, world.Alice, apiIssues+"14/dependencies/blocked_by", fmt.Sprintf(`{"issue_id":%d}`, id13)), http.StatusCreated, "")
	if got := numbersOf(t, f.get(world.Alice, apiIssues+"14/dependencies/blocked_by").list(t)); !slices.Equal(got, []int{13}) {
		t.Errorf("14 is blocked by %v", got)
	}
	if got := numbersOf(t, f.get(world.Alice, apiIssues+"13/dependencies/blocking").list(t)); !slices.Equal(got, []int{14}) {
		t.Errorf("13 blocks %v", got)
	}
	if got := f.get("", apiIssues+"14/dependencies/blocked_by").list(t); len(got) != 0 {
		t.Errorf("anonymous: %v", got)
	}
}

// The same twice is a 422 (captured), a cycle isn't implemented, a reader is
// a 404; taking it off answers the issue after, 200, and again changes
// nothing.
func TestDependencyRefusalsAndRemoval(t *testing.T) {
	f := newBase(t)
	id13, id14 := databaseID(t, f, apiIssues+"13"), databaseID(t, f, apiIssues+"14")
	wantStatus(t, f.send(http.MethodPost, world.Alice, apiIssues+"14/dependencies/blocked_by", fmt.Sprintf(`{"issue_id":%d}`, id13)), http.StatusCreated, "")
	wantStatus(t, f.send(http.MethodPost, world.Alice, apiIssues+"14/dependencies/blocked_by", fmt.Sprintf(`{"issue_id":%d}`, id13)), http.StatusUnprocessableEntity,
		"An error occurred while adding the blocking issue to the issue. Validation failed: Target issue has already been taken")
	f.refused(t, http.MethodPost, world.Alice, apiIssues+"13/dependencies/blocked_by", fmt.Sprintf(`{"issue_id":%d}`, id14), http.StatusNotImplemented)
	f.refused(t, http.MethodPost, world.Dana, apiIssues+"13/dependencies/blocked_by", fmt.Sprintf(`{"issue_id":%d}`, id14), http.StatusNotFound)
	for range 2 {
		r := f.send(http.MethodDelete, world.Alice, fmt.Sprintf("%s14/dependencies/blocked_by/%d", apiIssues, id13), "")
		wantStatus(t, r, http.StatusOK, "")
		if sum := summaryOf(t, r.object(t), "issue_dependencies_summary"); num(t, sum, "total_blocked_by") != 0 {
			t.Errorf("after removing: %v", sum)
		}
	}
}
