package rest

import (
	"net/http"
	"slices"
	"strings"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// Who can be assigned, and assignee writes over REST (card 096), on the base
// world's acme/api: #14 is dana's open plain issue and #3 alice's pull
// request, which has alice assigned. Everyone in acme is a member, so every
// member can be assigned; dave, with write on billing, only reads api.

func loginsOf(t *testing.T, users []map[string]any) []string {
	t.Helper()
	out := make([]string, len(users))
	for i, u := range users {
		out[i] = str(t, u, "login")
	}
	return out
}

func TestAssignableUsersAndChecks(t *testing.T) {
	f := newBase(t)
	// A viewer who may list the collaborators sees every assignable user; a
	// reader outside acme, and anonymous, those they could see in a member
	// list and the direct collaborators with write (captured: issues-rest
	// 168 to 170).
	all := []string{"owen", "alice", "bob", "dana", "mia", "tom"}
	if got := loginsOf(t, f.get(world.Bob, "/repos/acme/api/assignees").list(t)); !slices.Equal(got, all) {
		t.Errorf("assignees as bob: %v", got)
	}
	for _, who := range []string{world.Erin, ""} {
		if got := loginsOf(t, f.get(who, "/repos/acme/api/assignees").list(t)); !slices.Equal(got, []string{"alice", "bob", "mia"}) {
			t.Errorf("assignees as %q: %v", who, got)
		}
	}
	r := f.get(world.Bob, "/repos/acme/api/assignees?per_page=2")
	if len(r.list(t)) != 2 || !strings.Contains(r.Header.Get("Link"), `rel="next"`) {
		t.Errorf("a page of two: %s %q", r.Raw, r.Header.Get("Link"))
	}
	f.refused(t, http.MethodGet, world.Erin, "/repos/acme/ops/assignees", "", http.StatusNotFound)

	// The check of one user: 204 who can be assigned (a member with write, a
	// member with read), 404 for who can't (an outsider, a pending invitee,
	// an outside collaborator with read here) and for no such user.
	for login, want := range map[string]int{"bob": 204, "dana": 204, "erin": 404, "carol": 404, "dave": 404, "no-such-user": 404} {
		wantStatus(t, f.get(world.Bob, "/repos/acme/api/assignees/"+login), want, "")
		wantStatus(t, f.get(world.Bob, "/repos/acme/api/issues/14/assignees/"+login), want, "")
	}
	r = f.get(world.Bob, "/repos/acme/api/issues/14/assignees/erin")
	wantStatus(t, r, http.StatusNotFound, "User cannot be assigned to this issue.")
	wantStatus(t, f.get(world.Bob, "/repos/acme/api/issues/9999/assignees/bob"), http.StatusNotFound, "Not Found")
	// A pull request is an issue to it.
	wantStatus(t, f.get(world.Bob, "/repos/acme/api/issues/3/assignees/alice"), http.StatusNoContent, "")
}

func TestAssigneeWrites(t *testing.T) {
	f := newBase(t)
	const path = "/repos/acme/api/issues/14/assignees"
	assignees := func() []string {
		t.Helper()
		return loginsOf(t, assigneesOf(t, f.get(world.Bob, "/repos/acme/api/issues/14").object(t)))
	}
	// Added together, kept in user ID order whatever order was sent, and the
	// answer is the issue: 201 with its Location, and without the fields
	// GitHub's newer representation adds (captured: issues-rest 176 and 177).
	r := f.send(http.MethodPost, world.Bob, path, `{"assignees":["dana","alice"]}`)
	wantStatus(t, r, http.StatusCreated, "")
	issue := r.object(t)
	if loc := r.Header.Get("Location"); !strings.HasSuffix(loc, "/repos/acme/api/issues/14") {
		t.Errorf("Location %q", loc)
	}
	for _, k := range []string{"closed_by", "issue_field_values", "status", "type"} {
		if _, ok := issue[k]; ok {
			t.Errorf("the answer has %s: %s", k, r.Raw)
		}
	}
	if got := loginsOf(t, assigneesOf(t, issue)); !slices.Equal(got, []string{"alice", "dana"}) || str(t, mapField(t, issue, "assignee"), "login") != "alice" {
		t.Errorf("after adding dana and alice: %v, assignee %v", got, issue["assignee"])
	}
	// One who has it is kept; one who can't be assigned is a 404 for the
	// whole request, nothing added (captured for a flagged outsider); more
	// than ten are not implemented.
	wantStatus(t, f.send(http.MethodPost, world.Bob, path, `{"assignees":["alice","bob"]}`), http.StatusCreated, "")
	f.refused(t, http.MethodPost, world.Bob, path, `{"assignees":["tom","erin"]}`, http.StatusNotFound)
	if got := assignees(); !slices.Equal(got, []string{"alice", "dana", "bob"}) {
		t.Errorf("after the refused add: %v", got)
	}
	f.refused(t, http.MethodPost, world.Bob, path, `{"assignees":["a","b","c","d","e","f","g","h","i","j","k"]}`, http.StatusNotImplemented)
	// Taken off: 200 with the issue; one who isn't assigned changes nothing.
	r = f.send(http.MethodDelete, world.Bob, path, `{"assignees":["dana","tom"]}`)
	wantStatus(t, r, http.StatusOK, "")
	if got := loginsOf(t, assigneesOf(t, r.object(t))); !slices.Equal(got, []string{"alice", "bob"}) {
		t.Errorf("after removing dana: %v", got)
	}
	// Who may: a reader who sees the issue is 403 (captured: charlie), one
	// who can't see it 404, anonymous 401; a pull request is the same.
	f.refused(t, http.MethodPost, world.Dana, path, `{"assignees":["tom"]}`, http.StatusForbidden)
	f.refused(t, http.MethodDelete, world.Dana, path, `{"assignees":["bob"]}`, http.StatusForbidden)
	f.refused(t, http.MethodPost, world.Erin, "/repos/acme/ops/issues/1/assignees", `{"assignees":["tom"]}`, http.StatusNotFound)
	f.refused(t, http.MethodPost, "", path, `{"assignees":["tom"]}`, http.StatusUnauthorized)
	f.refused(t, http.MethodPost, world.Bob, "/repos/acme/api/issues/9999/assignees", `{"assignees":["tom"]}`, http.StatusNotFound)
	wantStatus(t, f.send(http.MethodPost, world.Bob, "/repos/acme/api/issues/3/assignees", `{"assignees":["bob"]}`), http.StatusCreated, "")
	r = f.send(http.MethodDelete, world.Bob, "/repos/acme/api/issues/3/assignees", `{"assignees":["alice","bob"]}`)
	if got := loginsOf(t, assigneesOf(t, r.object(t))); len(got) != 0 {
		t.Errorf("the pull request's assignees: %v", got)
	}
}

// An assignment bumps the issue only when it leaves one assignee, or none
// (believed, from issues-rest 176 to 183 and pr-bumps 85 and 93).
func TestAssigneeBumps(t *testing.T) {
	f := newBase(t)
	const path = "/repos/acme/api/issues/14"
	updated := func() string { return str(t, f.get(world.Bob, path).object(t), "updated_at") }
	before := updated()
	wantStatus(t, f.send(http.MethodPost, world.Bob, path+"/assignees", `{"assignees":["alice","dana"]}`), http.StatusCreated, "")
	first := updated()
	if first == before {
		t.Errorf("assigning the first moved nothing")
	}
	wantStatus(t, f.send(http.MethodDelete, world.Bob, path+"/assignees", `{"assignees":["alice"]}`), http.StatusOK, "")
	if got := updated(); got != first {
		t.Errorf("taking one of two off moved it: %s to %s", first, got)
	}
	wantStatus(t, f.send(http.MethodDelete, world.Bob, path+"/assignees", `{"assignees":["dana"]}`), http.StatusOK, "")
	if got := updated(); got == first {
		t.Errorf("taking the last off moved nothing")
	}
}

// assigneesOf are the assignees of an issue body.
func assigneesOf(t *testing.T, m map[string]any) []map[string]any {
	t.Helper()
	a, ok := m["assignees"].([]any)
	if !ok {
		t.Fatalf("assignees is not a list in %v", m)
	}
	out := make([]map[string]any, len(a))
	for i, e := range a {
		if out[i], ok = e.(map[string]any); !ok {
			t.Fatalf("assignees[%d] is not an object", i)
		}
	}
	return out
}

func mapField(t *testing.T, m map[string]any, key string) map[string]any {
	t.Helper()
	v, ok := m[key].(map[string]any)
	if !ok {
		t.Fatalf("%q is not an object in %v", key, m)
	}
	return v
}
