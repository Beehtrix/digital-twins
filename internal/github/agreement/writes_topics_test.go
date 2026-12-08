package agreement

import (
	"fmt"
	"net/http"
	"testing"
)

// TestTopicsWritesReadBackAcrossAPIs (card 074): REST's PUT of a
// repository's topics and GraphQL's updateTopics read back the same through
// both APIs, as the repository entity compares them (its topics column), and
// as the write meant.
func TestTopicsWritesReadBackAcrossAPIs(t *testing.T) {
	t.Parallel()
	w := newSettingsWriter(t)
	en, cl, owen := w.en, w.cl, w.owen
	const repo = "acme/ops"
	viewers := []string{"owen", "alice", "tom", "erin", ""}

	if r := cl.send(http.MethodPut, "/repos/"+repo+"/topics", owen.Token, "", `{"names":["Deploy","infra","deploy"]}`); r.status != http.StatusOK {
		t.Fatalf("PUT topics: %d %s", r.status, r.raw)
	}
	w.want("PUT topics", "/repos/"+repo, map[string]any{"topics": []any{"deploy", "infra"}})
	entityAgrees(t, en, repository(), repo, viewers...)

	id := str(obj(cl.graphql(owen, `{ `+gqlRepoRoot(repo)+` { id } }`).data["repository"])["id"])
	w.mutate("updateTopics", fmt.Sprintf(`updateTopics(input: {repositoryId: %q, topicNames: ["infra", "ops"]})`, id), "repository")
	w.want("updateTopics", "/repos/"+repo, map[string]any{"topics": []any{"infra", "ops"}})
	entityAgrees(t, en, repository(), repo, viewers...)
}
