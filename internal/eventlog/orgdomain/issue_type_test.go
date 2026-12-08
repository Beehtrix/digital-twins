package orgdomain_test

import (
	"testing"

	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog"
	"github.com/jay-aye-see-kay/digital-twins/internal/eventlog/orgdomain"
)

// TestIssueTypeRules: a new organisation's defaults, who may write its
// types, and the name and colour rules (card 090).
func TestIssueTypeRules(t *testing.T) {
	t.Parallel()

	w := base(t)
	refused := refuser(t, w)
	for i, d := range orgdomain.DefaultIssueTypes() {
		got, ok := w.org.IssueType("ACME", d.Name)
		if !ok || !got.Enabled || got.Name != d.Name {
			t.Errorf("default %q: IssueType = %+v, %v; want it, enabled", d.Name, got, ok)
		}
		if i > 0 {
			prev, _ := w.org.IssueType("acme", orgdomain.DefaultIssueTypes()[i-1].Name)
			if got.ID <= prev.ID {
				t.Errorf("default %q's ID %d isn't above %q's %d", d.Name, got.ID, prev.Name, prev.ID)
			}
		}
	}
	if _, ok := w.org.IssueType("dave", "Bug"); ok {
		t.Error("a user has an issue type")
	}

	refused("bob", orgdomain.IssueTypeCreated{Org: "acme", Name: "Epic", Enabled: true}, eventlog.ErrNotAllowed, "a member creating a type")
	refused("alice", orgdomain.IssueTypeCreated{Org: "dave", Name: "Epic", Enabled: true}, eventlog.ErrReference, "a type for a user")
	refused("alice", orgdomain.IssueTypeCreated{Org: "acme", Name: "bug", Enabled: true}, eventlog.ErrExists, "a default's name in another case")
	refused("alice", orgdomain.IssueTypeCreated{Org: "acme", Name: "  ", Enabled: true}, eventlog.ErrInvalid, "an empty name")
	refused("alice", orgdomain.IssueTypeCreated{Org: "acme", Name: "Epic", Color: "teal", Enabled: true}, eventlog.ErrInvalid, "a colour GitHub doesn't offer")

	ev := w.do("alice", orgdomain.IssueTypeCreated{Org: "acme", Name: "Epic", Enabled: true})
	epic, ok := w.org.IssueType("acme", "EPIC")
	if !ok || epic.ID != orgdomain.IssueTypeID(ev.Seq) {
		t.Fatalf("Epic: IssueType = %+v, %v; want ID %d", epic, ok, orgdomain.IssueTypeID(ev.Seq))
	}
	if feature, _ := w.org.IssueType("acme", "Feature"); epic.ID <= feature.ID {
		t.Errorf("a created type's ID %d isn't above the defaults' (%d)", epic.ID, feature.ID)
	}
	refused("alice", orgdomain.IssueTypeUpdated{Org: "acme", Type: "Epic", Name: new("Task")}, eventlog.ErrExists, "renaming onto another type")
	refused("alice", orgdomain.IssueTypeUpdated{Org: "acme", Type: "Saga", Name: new("Story")}, eventlog.ErrReference, "updating no type")
	refused("bob", orgdomain.IssueTypeDeleted{Org: "acme", Type: "Epic"}, eventlog.ErrNotAllowed, "a member deleting a type")

	// Renaming to itself in another case is allowed; disabling keeps it.
	w.do("alice", orgdomain.IssueTypeUpdated{Org: "acme", Type: "Epic", Name: new("epic"), Enabled: new(false)})
	if got, ok := w.org.IssueType("acme", "Epic"); !ok || got.Name != "epic" || got.Enabled {
		t.Errorf("after the update: IssueType = %+v, %v; want epic, disabled", got, ok)
	}
	w.do("alice", orgdomain.IssueTypeDeleted{Org: "acme", Type: "EPIC"})
	if _, ok := w.org.IssueType("acme", "epic"); ok {
		t.Error("a deleted type is still there")
	}
	refused("alice", orgdomain.IssueTypeDeleted{Org: "acme", Type: "epic"}, eventlog.ErrReference, "deleting it twice")
}
