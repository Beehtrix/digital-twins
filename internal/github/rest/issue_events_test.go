package rest

import (
	"fmt"
	"net/http"
	"slices"
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/world"
)

// Issue events and the timeline over REST (card 099), on a fresh issue of the
// base world's acme/api.

func eventKinds(items []map[string]any) []string {
	out := make([]string, len(items))
	for i, it := range items {
		out[i], _ = it["event"].(string)
	}
	return out
}

func TestIssueEvents(t *testing.T) {
	t.Parallel()
	f := newBase(t)
	r := f.send(http.MethodPost, world.Alice, "/repos/acme/api/issues", `{"title":"Events"}`)
	wantStatus(t, r, http.StatusCreated, "")
	n := num(t, r.object(t), "number")
	path := fmt.Sprintf("/repos/acme/api/issues/%d", n)
	wantStatus(t, f.send(http.MethodPatch, world.Alice, path, `{"title":"Renamed"}`), http.StatusOK, "")
	wantStatus(t, f.send(http.MethodPatch, world.Alice, path, `{"state":"closed","state_reason":"not_planned"}`), http.StatusOK, "")
	wantStatus(t, f.send(http.MethodPost, world.Alice, path+"/comments", `{"body":"hi"}`), http.StatusCreated, "")
	wantStatus(t, f.send(http.MethodPatch, world.Alice, path, `{"state":"open"}`), http.StatusOK, "")

	events := f.get(world.Alice, path+"/events")
	wantStatus(t, events, http.StatusOK, "")
	items := events.list(t)
	if got, want := eventKinds(items), []string{"renamed", "closed", "reopened"}; !slices.Equal(got, want) {
		t.Fatalf("events = %v, want %v", got, want)
	}
	if rn := sub(t, items[0], "rename"); str(t, rn, "from") != "Events" || str(t, rn, "to") != "Renamed" {
		t.Errorf("rename = %v", rn)
	}
	if items[1]["state_reason"] != "not_planned" {
		t.Errorf("closed state_reason = %v", items[1]["state_reason"])
	}

	timeline := f.get(world.Alice, path+"/timeline").list(t)
	if got, want := eventKinds(timeline), []string{"renamed", "closed", "commented", "reopened"}; !slices.Equal(got, want) {
		t.Fatalf("timeline = %v, want %v", got, want)
	}

	repo := f.get(world.Alice, "/repos/acme/api/issues/events").list(t)
	if len(repo) < 3 || repo[0]["event"] != "reopened" || sub(t, repo[0], "issue")["number"] == nil {
		t.Errorf("repository events (newest first, with the issue) = %v", eventKinds(repo))
	}
	one := f.get(world.Alice, fmt.Sprintf("/repos/acme/api/issues/events/%d", int64(num(t, items[0], "id"))))
	wantStatus(t, one, http.StatusOK, "")
	if f.get("", fmt.Sprintf("/repos/acme/api/issues/events/%d", int64(num(t, items[0], "id")))).Status != http.StatusNotFound {
		t.Error("an anonymous caller reads a single event")
	}
	if f.get(world.Alice, path+"/events?per_page=2&page=2").Status != http.StatusOK {
		t.Error("page 2")
	}
	if f.get(world.Alice, "/repos/acme/api/issues/99999/events").Status != http.StatusNotFound {
		t.Error("an issue that doesn't exist")
	}
}
