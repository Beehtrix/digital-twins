package ids

import (
	"errors"
	"testing"
)

// The observed pairs are real node IDs read from the ghtwin-lab test org on
// 2026-11-29 (GraphQL id, databaseId).
func TestNodeMatchesObservedGitHubIDs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		kind Kind
		db   int64
		want string
	}{
		{Organization, 362307611, "O_kgDOFZhgGw"},
		{User, 362317378, "U_kgDOFZiGQg"},
		{User, 362305765, "U_kgDOFZhY5Q"},
		{Repository, 1475519025, "R_kgDOV_KiMQ"},
		{Repository, 1475568571, "R_kgDOV_Njuw"},
	}
	for _, tt := range tests {
		if got := Node(tt.kind, tt.db); got != tt.want {
			t.Errorf("Node(%s, %d) = %q, want %q", tt.kind, tt.db, got, tt.want)
		}
	}
}

func TestNodeRoundTripsAtEveryWidth(t *testing.T) {
	t.Parallel()

	for _, db := range []int64{0, 1, 127, 128, 255, 256, 65535, 65536, 1<<32 - 1, 1 << 32, 1<<53 + 7} {
		kind, got, err := ParseNode(Node(Bot, db))
		if err != nil {
			t.Fatalf("ParseNode(Node(%d)): %v", db, err)
		}
		if kind != Bot || got != db {
			t.Errorf("round trip of %d gave %s %d", db, kind, got)
		}
	}
}

func TestNodeIsDeterministicAndOrdered(t *testing.T) {
	t.Parallel()

	first, second := Node(User, Database(5)), Node(User, Database(5))
	if first != second {
		t.Error("the same sequence gave different node IDs")
	}
	if Database(5) >= Database(6) {
		t.Error("database IDs must rise with the sequence")
	}
}

func TestParseNodeRejectsMalformedIDs(t *testing.T) {
	t.Parallel()

	for _, id := range []string{"", "nounderscore", "_kgDOFZhgGw", "O_!!!", "O_", "O_kg", "MDEwOlJlcG9zaXRvcnkx", "O_kgDOFZhgGwAA"} {
		if _, _, err := ParseNode(id); !errors.Is(err, ErrNodeID) {
			t.Errorf("ParseNode(%q) error = %v, want ErrNodeID", id, err)
		}
	}
}

func TestInvitationNodeMatchesObservedGitHubID(t *testing.T) {
	t.Parallel()
	// Observed 2026-11-29: invitation 82956863 of organisation 362307611.
	if got, want := InvitationNode(362307611, 82956863), "OI_kwDOFZhgG84E8dI_"; got != want {
		t.Errorf("InvitationNode = %q, want %q", got, want)
	}
}
