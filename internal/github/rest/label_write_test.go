package rest

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// Label and milestone writes over REST (card 095), on the base world's
// acme/api: #14 is dana's open plain issue, #3 alice's pull request, and
// the repository has milestones 1 (v1.0) and 2 (v1.1). bob has write, dana
// read, erin isn't in acme.

func namesOf(t *testing.T, labels []map[string]any) []string {
	t.Helper()
	out := make([]string, len(labels))
	for i, l := range labels {
		out[i] = str(t, l, "name")
	}
	return out
}

func TestLabelWrites(t *testing.T) {
	f := newBase(t)
	r := f.send(http.MethodPost, world.Bob, "/repos/acme/api/labels", `{"name":"Triaged","color":"fbca04","description":"Seen"}`)
	wantStatus(t, r, http.StatusCreated, "")
	l := r.object(t)
	if loc := r.Header.Get("Location"); loc != l["url"] || !strings.HasSuffix(loc, "/repos/acme/api/labels/Triaged") || l["default"] != false || l["color"] != "fbca04" {
		t.Errorf("created %s, Location %q", r.Raw, loc)
	}
	// A name is taken in any case, a colour is six hex digits (captured).
	for _, c := range []struct{ body, field, code string }{
		{`{"name":"triaged","color":"fbca04"}`, "name", "already_exists"},
		{`{"name":"x","color":"nothex"}`, "color", "invalid"},
	} {
		e := errorsOf(t, f.refused(t, http.MethodPost, world.Bob, "/repos/acme/api/labels", c.body, http.StatusUnprocessableEntity))
		if len(e) != 1 || e[0]["resource"] != "Label" || e[0]["field"] != c.field || e[0]["code"] != c.code {
			t.Errorf("%s: %v", c.body, e)
		}
	}
	// Someone who reads the repository but may not change it is told it isn't
	// there (captured: charlie); a label made without a colour is not
	// implemented.
	f.refused(t, http.MethodPost, world.Dana, "/repos/acme/api/labels", `{"name":"y","color":"fbca04"}`, http.StatusNotFound)
	f.refused(t, http.MethodPost, world.Bob, "/repos/acme/api/labels", `{"name":"y"}`, http.StatusNotImplemented)
	f.refused(t, http.MethodPost, "", "/repos/acme/api/labels", `{"name":"y","color":"fbca04"}`, http.StatusUnauthorized)

	// An update renames, recolours and redescribes; a restated label changes
	// nothing and is still 200.
	r = f.send(http.MethodPatch, world.Bob, "/repos/acme/api/labels/Triaged", `{"new_name":"seen","color":"C5DEF5","description":"Seen it"}`)
	wantStatus(t, r, http.StatusOK, "")
	if l := r.object(t); l["name"] != "seen" || l["color"] != "c5def5" || l["description"] != "Seen it" {
		t.Errorf("updated %s", r.Raw)
	}
	wantStatus(t, f.send(http.MethodPatch, world.Bob, "/repos/acme/api/labels/seen", `{"color":"c5def5"}`), http.StatusOK, "")
	f.refused(t, http.MethodPatch, world.Bob, "/repos/acme/api/labels/nope", `{"color":"c5def5"}`, http.StatusNotFound)
	f.refused(t, http.MethodPatch, world.Bob, "/repos/acme/api/labels/seen", `{"new_name":"bug"}`, http.StatusUnprocessableEntity)
	f.refused(t, http.MethodPatch, world.Bob, "/repos/acme/api/labels/seen", `{"archived":true}`, http.StatusNotImplemented)

	// Deleting takes it off every issue that carried it, and then it is gone.
	wantStatus(t, f.send(http.MethodPost, world.Bob, "/repos/acme/api/issues/14/labels", `{"labels":["seen"]}`), http.StatusOK, "")
	f.refused(t, http.MethodDelete, world.Dana, "/repos/acme/api/labels/seen", "", http.StatusNotFound)
	wantStatus(t, f.send(http.MethodDelete, world.Bob, "/repos/acme/api/labels/seen", ""), http.StatusNoContent, "")
	f.refused(t, http.MethodDelete, world.Bob, "/repos/acme/api/labels/seen", "", http.StatusNotFound)
	if names := namesOf(t, f.get(world.Bob, "/repos/acme/api/issues/14/labels").list(t)); slices.Contains(names, "seen") {
		t.Errorf("a deleted label is still on the issue: %v", names)
	}
}

func TestIssueLabelWrites(t *testing.T) {
	f := newBase(t)
	labels := func(login string) []string {
		t.Helper()
		return namesOf(t, f.get(login, "/repos/acme/api/issues/14/labels").list(t))
	}
	// Add: a label the repository lacks is made, grey; one the issue has is
	// left alone.
	r := f.send(http.MethodPost, world.Bob, "/repos/acme/api/issues/14/labels", `{"labels":["bug",{"name":"brand-new"}]}`)
	wantStatus(t, r, http.StatusOK, "")
	if got := namesOf(t, r.list(t)); !slices.Contains(got, "bug") || !slices.Contains(got, "brand-new") || len(got) != 3 {
		t.Errorf("after adding (the issue had docs): %v", got)
	}
	if l := f.get(world.Bob, "/repos/acme/api/labels/brand-new").object(t); l["color"] != "ededed" || l["description"] != nil {
		t.Errorf("a label made on the fly: %v", l)
	}
	wantStatus(t, f.send(http.MethodPost, world.Bob, "/repos/acme/api/issues/14/labels", `["bug"]`), http.StatusOK, "")
	// Set replaces, and an empty list clears; remove takes one off.
	wantStatus(t, f.send(http.MethodPut, world.Bob, "/repos/acme/api/issues/14/labels", `{"labels":["documentation"]}`), http.StatusOK, "")
	if got := labels(world.Bob); !slices.Equal(got, []string{"documentation"}) {
		t.Errorf("after setting: %v", got)
	}
	r = f.send(http.MethodDelete, world.Bob, "/repos/acme/api/issues/14/labels/documentation", "")
	wantStatus(t, r, http.StatusOK, "")
	if len(r.list(t)) != 0 {
		t.Errorf("after removing the only label: %s", r.Raw)
	}
	wantStatus(t, f.refused(t, http.MethodDelete, world.Bob, "/repos/acme/api/issues/14/labels/documentation", "", http.StatusNotFound), http.StatusNotFound, "Label does not exist")
	wantStatus(t, f.send(http.MethodPut, world.Bob, "/repos/acme/api/issues/14/labels", `["bug","question"]`), http.StatusOK, "")
	wantStatus(t, f.send(http.MethodDelete, world.Bob, "/repos/acme/api/issues/14/labels", ""), http.StatusNoContent, "")
	if got := labels(world.Bob); len(got) != 0 {
		t.Errorf("after clearing: %v", got)
	}
	// A pull request's conversation is the same operation.
	wantStatus(t, f.send(http.MethodPost, world.Bob, "/repos/acme/api/issues/3/labels", `{"labels":["question"]}`), http.StatusOK, "")

	// Who may: a reader who sees the issue is 403 (captured: charlie), an
	// outsider on a private repository 404, anonymous 401.
	f.refused(t, http.MethodPost, world.Dana, "/repos/acme/api/issues/14/labels", `{"labels":["bug"]}`, http.StatusForbidden)
	f.refused(t, http.MethodPost, "", "/repos/acme/api/issues/14/labels", `{"labels":["bug"]}`, http.StatusUnauthorized)
	f.refused(t, http.MethodPost, world.Bob, "/repos/acme/api/issues/9999/labels", `{"labels":["bug"]}`, http.StatusNotFound)
	f.refused(t, http.MethodPost, world.Erin, "/repos/acme/ops/issues/1/labels", `{"labels":["bug"]}`, http.StatusNotFound)
	// A string as labels is GitHub's schema 422 (captured).
	r = f.refused(t, http.MethodPost, world.Bob, "/repos/acme/api/issues/14/labels", `{"labels":"bug"}`, http.StatusUnprocessableEntity)
	if msg := str(t, r.object(t), "message"); !strings.Contains(msg, `{"labels" => "bug"} is not an array.`) || !strings.HasPrefix(msg, "Invalid request.\n\nNo subschema in \"anyOf\" matched.") {
		t.Errorf("the message: %q", msg)
	}
	f.refused(t, http.MethodPost, world.Bob, "/repos/acme/api/issues/14/labels", `{"labels":[]}`, http.StatusNotImplemented)
}

func TestIssueLabelListAnonymously(t *testing.T) {
	f := newBase(t)
	// GitHub's lookup fails to resolve the issue's node for an anonymous
	// caller, a public repository's too (captured: issues-rest 144).
	r := f.refused(t, http.MethodGet, "", "/repos/acme/api/issues/14/labels", "", http.StatusUnprocessableEntity)
	e := errorsOf(t, r)
	if len(e) != 1 || e[0]["resource"] != "Issue" || e[0]["code"] != "unprocessable" || e[0]["field"] != "data" ||
		!strings.HasPrefix(e[0]["message"].(string), "Could not resolve to a node with the global id of 'I_") { //nolint:forcetypeassert // the entry is a message
		t.Errorf("%s", r.Raw)
	}
	wantStatus(t, f.get(world.Erin, "/repos/acme/api/issues/14/labels"), http.StatusOK, "")
}

func TestMilestoneWrites(t *testing.T) {
	f := newBase(t)
	// A create stores the due date as the day it is in the creator's zone
	// (captured: 2027-01-31T00:00:00Z became 2027-01-30T00:00:00Z).
	r := f.send(http.MethodPost, world.Bob, "/repos/acme/api/milestones", `{"title":"v9","description":"Nine","due_on":"2027-01-31T00:00:00Z"}`)
	wantStatus(t, r, http.StatusCreated, "")
	m := r.object(t)
	if m["number"] != float64(3) || m["due_on"] != "2027-01-30T00:00:00Z" || m["state"] != "open" || m["closed_at"] != nil ||
		r.Header.Get("Location") != m["url"] || num(t, m, "open_issues") != 0 {
		t.Errorf("created %s", r.Raw)
	}
	e := errorsOf(t, f.refused(t, http.MethodPost, world.Bob, "/repos/acme/api/milestones", `{"title":"v9"}`, http.StatusUnprocessableEntity))
	if len(e) != 1 || e[0]["resource"] != "Milestone" || e[0]["field"] != "title" || e[0]["code"] != "already_exists" {
		t.Errorf("a taken title: %v", e)
	}
	r = f.refused(t, http.MethodPost, world.Bob, "/repos/acme/api/milestones", `{"title":"v10","due_on":"bogus"}`, http.StatusUnprocessableEntity)
	if msg := str(t, r.object(t), "message"); msg != "Invalid request.\n\nbogus is not a valid date-time." {
		t.Errorf("a bad date: %q", msg)
	}
	f.refused(t, http.MethodPost, world.Dana, "/repos/acme/api/milestones", `{"title":"v10"}`, http.StatusNotFound)
	wantStatus(t, f.send(http.MethodPost, world.Bob, "/repos/acme/api/milestones", `{"title":"Closed from the start","state":"closed"}`), http.StatusCreated, "")

	// An update keeps a due date as sent, closes (closed_at is the time)
	// and reopens.
	r = f.send(http.MethodPatch, world.Bob, "/repos/acme/api/milestones/3", `{"title":"v9.0","description":"","state":"closed","due_on":"2027-02-28T00:00:00Z"}`)
	wantStatus(t, r, http.StatusOK, "")
	if m := r.object(t); m["title"] != "v9.0" || m["state"] != "closed" || m["closed_at"] == nil || m["due_on"] != "2027-02-28T00:00:00Z" || m["description"] != nil {
		t.Errorf("updated %s", r.Raw)
	}
	r = f.send(http.MethodPatch, world.Bob, "/repos/acme/api/milestones/3", `{"state":"open"}`)
	if m := r.object(t); m["state"] != "open" || m["closed_at"] != nil {
		t.Errorf("reopened %s", r.Raw)
	}
	f.refused(t, http.MethodPatch, world.Bob, "/repos/acme/api/milestones/3", `{"title":"v1.0"}`, http.StatusUnprocessableEntity)
	f.refused(t, http.MethodPatch, world.Bob, "/repos/acme/api/milestones/99", `{"title":"x"}`, http.StatusNotFound)

	// An issue in it leaves when it is deleted, and its number isn't used
	// again.
	wantStatus(t, f.send(http.MethodPatch, world.Bob, "/repos/acme/api/issues/14", `{"milestone":3}`), http.StatusOK, "")
	if got := f.get(world.Bob, "/repos/acme/api/milestones/3").object(t); num(t, got, "open_issues") != 1 {
		t.Errorf("the milestone's count: %v", got)
	}
	wantStatus(t, f.send(http.MethodDelete, world.Bob, "/repos/acme/api/milestones/3", ""), http.StatusNoContent, "")
	f.refused(t, http.MethodDelete, world.Bob, "/repos/acme/api/milestones/3", "", http.StatusNotFound)
	f.refused(t, http.MethodGet, world.Bob, "/repos/acme/api/milestones/3", "", http.StatusNotFound)
	if is := f.get(world.Bob, "/repos/acme/api/issues/14").object(t); is["milestone"] != nil {
		t.Errorf("the issue is still in the deleted milestone: %v", is["milestone"])
	}
	r = f.send(http.MethodPost, world.Bob, "/repos/acme/api/milestones", `{"title":"after"}`)
	if m := r.object(t); num(t, m, "number") != 5 {
		t.Errorf("the next milestone is %v, want 5 (4 is the closed one)", m["number"])
	}
}

func TestMilestoneList(t *testing.T) {
	f := newBase(t)
	wantStatus(t, f.send(http.MethodPost, world.Bob, "/repos/acme/api/milestones", `{"title":"undated"}`), http.StatusCreated, "")
	numbers := func(login, query string) []int {
		t.Helper()
		list := f.get(login, "/repos/acme/api/milestones"+query).list(t)
		out := make([]int, len(list))
		for i, m := range list {
			out[i] = num(t, m, "number")
		}
		return out
	}
	// The open ones by due date ascending, the undated first (captured: 267
	// and 269), and by number among equals, the whole key reversed when
	// descending (268). The base world's milestone 1 is closed and 2 has no
	// due date.
	if got := numbers(world.Erin, ""); !slices.Equal(got, []int{2, 3}) {
		t.Errorf("the default order: %v", got)
	}
	if got := numbers(world.Erin, "?direction=desc"); !slices.Equal(got, []int{3, 2}) {
		t.Errorf("descending: %v", got)
	}
	if got := numbers(world.Erin, "?state=closed"); !slices.Equal(got, []int{1}) {
		t.Errorf("closed: %v", got)
	}
	if got := numbers(world.Erin, "?state=all&sort=completeness&direction=desc"); len(got) != 3 {
		t.Errorf("completeness: %v", got)
	}
	r := f.get(world.Erin, "/repos/acme/api/milestones?per_page=1")
	if link := r.Header.Get("Link"); !strings.Contains(link, "/repositories/") || !strings.Contains(link, `/milestones?per_page=1&page=2>; rel="next"`) {
		t.Errorf("Link: %q", link)
	}
	f.refused(t, http.MethodGet, world.Erin, "/repos/acme/api/milestones?state=sideways", "", http.StatusNotImplemented)
}

func TestMilestoneLabels(t *testing.T) {
	f := newBase(t)
	wantStatus(t, f.send(http.MethodPost, world.Bob, "/repos/acme/api/issues/14/labels", `{"labels":["question","bug"]}`), http.StatusOK, "")
	wantStatus(t, f.send(http.MethodPatch, world.Bob, "/repos/acme/api/issues/14", `{"milestone":2}`), http.StatusOK, "")
	r := f.get(world.Erin, "/repos/acme/api/milestones/2/labels")
	wantStatus(t, r, http.StatusOK, "")
	if got := namesOf(t, r.list(t)); !slices.Contains(got, "question") || !slices.IsSorted(got) {
		t.Errorf("the labels of milestone 2's issues, by name: %v", got)
	}
	f.refused(t, http.MethodGet, world.Erin, "/repos/acme/api/milestones/99/labels", "", http.StatusNotFound)
}
