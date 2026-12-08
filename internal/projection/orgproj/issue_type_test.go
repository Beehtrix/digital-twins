package orgproj_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
	"github.com/jay-aye-see-kay/digital-twins/internal/projection/orgproj"
)

// TestIssueTypesProject: a new organisation's defaults two seconds after it,
// a created type after them, an update moving updated_at, and a delete
// (card 090).
func TestIssueTypesProject(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	w := newWorld(t, time.Second).base()
	rd := orgproj.NewReader(w.proj)
	acme, err := rd.Org(ctx, "alice", "acme")
	if err != nil {
		t.Fatal(err)
	}
	got, err := rd.IssueTypes(ctx, acme.ID, false)
	if err != nil {
		t.Fatal(err)
	}
	defaults := orgdomain.DefaultIssueTypes()
	if len(got) != len(defaults) {
		t.Fatalf("a new organisation's types: %d, want %d", len(got), len(defaults))
	}
	for i, d := range defaults {
		g := got[i]
		if g.Name != d.Name || g.Description == nil || *g.Description != d.Description || g.Color != d.Color || !g.Enabled {
			t.Errorf("default %d: %+v, want %+v", i, g, d)
		}
		if want := acme.CreatedAt.Add(2 * time.Second); !g.CreatedAt.Equal(want) || !g.UpdatedAt.Equal(want) {
			t.Errorf("default %q made at %s, want %s", d.Name, g.CreatedAt, want)
		}
	}

	ev := w.do("alice", orgdomain.IssueTypeCreated{Org: "acme", Name: "Epic", Enabled: true})
	epic, err := rd.IssueTypeByName(ctx, acme.ID, "EPIC")
	if err != nil || epic.ID != orgdomain.IssueTypeID(ev.Seq) || epic.Color != orgdomain.DefaultIssueTypeColor || epic.Description != nil {
		t.Fatalf("Epic: %+v, %v", epic, err)
	}
	up := w.do("alice", orgdomain.IssueTypeUpdated{Org: "acme", Type: "Epic", Description: new("Large"), Color: new(orgdomain.IssueTypeGreen), Enabled: new(false)})
	epic, err = rd.IssueTypeByID(ctx, acme.ID, epic.ID)
	if err != nil || epic.Name != "Epic" || epic.Description == nil || *epic.Description != "Large" || epic.Color != orgdomain.IssueTypeGreen || epic.Enabled {
		t.Fatalf("Epic updated: %+v, %v", epic, err)
	}
	if !epic.UpdatedAt.Equal(up.At) || !epic.CreatedAt.Equal(ev.At) {
		t.Errorf("Epic's times: %s and %s, want %s and %s", epic.CreatedAt, epic.UpdatedAt, ev.At, up.At)
	}
	if enabled, err := rd.IssueTypes(ctx, acme.ID, true); err != nil || len(enabled) != len(defaults) {
		t.Errorf("enabled types: %d, %v; want the %d defaults", len(enabled), err, len(defaults))
	}
	if all, err := rd.IssueTypes(ctx, acme.ID, false); err != nil || all[len(all)-1].ID != epic.ID {
		t.Errorf("all types: %+v, %v; want Epic last", all, err)
	}
	w.do("alice", orgdomain.IssueTypeDeleted{Org: "acme", Type: "epic"})
	if _, err := rd.IssueTypeByID(ctx, acme.ID, epic.ID); !errors.Is(err, orgproj.ErrNotFound) {
		t.Errorf("a deleted type: %v, want ErrNotFound", err)
	}
}
