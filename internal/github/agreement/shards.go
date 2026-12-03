package agreement

import (
	"slices"
	"testing"
)

// The suite runs as several test packages, one per shard (card 059): go test
// runs each package as a process of its own, side by side, and one process
// can't use more than a few cores (maxProcs). Each shard's package, in
// shards/<name>, runs TestBaseWorldAgrees, TestAgreementUnderChange,
// TestAgreementAtTheSameClockTime and TestRESTVersionsAgree on its entities
// alone. This package's own tests are the checks that need every entity
// (coverage, the sample) and the tests that compare none.
//
// An entity is the unit: it is compared whole in one shard, so a declared
// difference that never applies over its whole matrix is still stale. The
// shards are dealt by measured cost, so that they finish together: each
// shard's serial seconds in a full run (verify) and under -short (check),
// measured with -cpu 1 -parallel 1 (card 059), are in the comments. The
// biggest entity, a repository's pull requests, is a shard alone, and
// the others are dealt to about its cost. Entities that send the same
// requests share a shard, so the memo (memo.go), which is per process,
// still answers the second: a pull request, its labels and its assignees
// all read GET /pulls/{n}; the reviews, each by ID and each one's comments
// all list GET /pulls/{n}/reviews and ask GraphQL the same reviews; and so
// on. Dealt this way, the shards' processes together send only 25 requests
// more than one process did (card 059). TestEveryEntityIsInOneShard fails on an entity in no shard or in two.
//
// A new entity goes in the shard of the entities it shares requests with,
// or the cheapest; a new domain's entities may need a shard of their own.
var shards = []shard{
	{name: "org", entities: []string{ // 5.1 s full, 2.9 s -short
		"collaborator permission", // 1.8, 0.8
		"organization repositories", "user", "user repositories", "repository forks", "collaborators",
		"repository", "membership role", "member check", "members", "viewer repositories",
		"organization private repositories", "viewer's membership", "organization", "organization settings",
		"pending members", "outside collaborators", "public members", "viewer's organisations",
		"viewer's memberships", "installation repositories", "viewer",
	}},
	{name: "pulls", entities: []string{ // 4.1, 3.4
		"repository pull requests",
	}},
	{name: "pull", entities: []string{ // 4.8, 2.9: GET /pulls/{n}
		"pull request", "pull request labels", "pull request assignees",
	}},
	{name: "reviews", entities: []string{ // 4.6, 2.8: GET /pulls/{n}/reviews
		"pull request reviews", "pull request reviews by ID", "comments of each review",
	}},
	{name: "reviewcomments", entities: []string{ // 4.8, 3.2: GET /pulls/{n}/comments
		"pull request review comments", "review comments by ID", "review comment reactions",
	}},
	{name: "comments", entities: []string{ // 5.2, 3.3: GET /issues/{n}/comments, /repos/{o}/{r}/labels
		"pull request comments", "issue comments by ID", "issue comment reactions", "repository issue comments",
		"repository labels", "repository label by name",
	}},
	{name: "issues", entities: []string{ // 4.6, 3.1
		"repository issues", "pull request as an issue", "pull request files",
	}},
	{name: "pullparts", entities: []string{ // 5.1, 3.1
		"repository review comments", "pull request commits", "pull request review requests", "pull request reactions",
	}},
}

// shard is one test package of the suite and the entities it compares.
type shard struct {
	name     string
	entities []string
}

// shardNamed is the shard of that name, or nil.
func shardNamed(name string) *shard {
	for i := range shards {
		if shards[i].name == name {
			return &shards[i]
		}
	}
	return nil
}

// shardEntities are the entities of the shard this test binary runs (Main),
// in allEntities' order.
func shardEntities(t *testing.T) []entity {
	t.Helper()
	sh := shardNamed(running)
	if sh == nil {
		t.Fatalf("this test package runs no shard (%q): only a shard's package compares entities (shards.go)", running)
	}
	var out []entity
	for _, e := range allEntities() {
		if slices.Contains(sh.entities, e.name) {
			out = append(out, e)
		}
	}
	return out
}
