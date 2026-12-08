package agreement

import (
	"net/http"
	"testing"
)

// TestBlocksReadBackAcrossAPIs: a block made through REST takes the
// blocked user's grants, and both APIs stop showing them what the grants
// showed (card 078). GraphQL has no block fields in milestone 1.
func TestBlocksReadBackAcrossAPIs(t *testing.T) {
	t.Parallel()
	en := newEnv(t)
	cl := en.client(t, "", 100)
	wantSeen(t, en, "dave", "acme/billing", true) // an outside collaborator
	wantSeen(t, en, "alice", "frank/notes", true) // a collaborator on a user's repository
	for _, b := range []struct{ path, login string }{
		{"/orgs/acme/blocks/dave", "owen"},
		{"/user/blocks/alice", "frank"},
	} {
		if r := cl.send(http.MethodPut, b.path, viewerNamed(b.login).Token, "", ""); r.status != http.StatusNoContent {
			t.Fatalf("REST PUT %s as %s: %d %s", b.path, b.login, r.status, r.raw)
		}
	}
	wantSeen(t, en, "dave", "acme/billing", false)
	wantSeen(t, en, "alice", "frank/notes", false)
	wantSeen(t, en, "alice", "acme/ops", true) // frank's block is his alone
}
