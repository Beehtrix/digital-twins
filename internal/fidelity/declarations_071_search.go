package fidelity

// Card 071's search: GET /search/users and GET /search/repositories in
// org-users, both versions.

const (
	// causeBestMatch is GitHub's order among results of equal score, which
	// the captures show no rule for.
	causeBestMatch = "GitHub's best-match order among equal scores follows no rule"
	// causeDocsVersionID is the normaliser reading the 3 of GitHub's /v3/
	// documentation URLs as GitHub's account 3, which org-users' GET
	// /users?since=3 bound to another twin ID.
	causeDocsVersionID = "the normaliser took the 3 in a /v3/ documentation URL for an account ID"
)

func searchDeclarations() []Declared {
	const (
		bestMatch = "every result scores 1.0 (the twin has no relevance model, and GitHub's score was 1.0 in every capture), and GitHub's order among them follows no rule the captures show: org:ghtwin-lab gives sandbox-b, private-collab, sandbox-a, private-sandbox (not by ID, name, created, pushed or size), and \"sandbox\" another order of the same three; the twin gives the ID, ascending. Nothing to fix: the items are the same and each is compared in GitHub's order (docs/rest-organisation.md#search)"
		size      = "GitHub's size is the repository's storage on disk, which the twin can't derive (as on the repository lists)"
		flagged   = "GitHub hides the flagged ghtwin-charlie from user search (ghtwin in:login finds the other four), and answers charlie's own repository searches with a 422 \"User flagged as spammy.\"; the twin doesn't model a flagged account"
		docs      = "GitHub's 422 without q links https://docs.github.com/v3/search, which the twin sends; the normaliser replaced the 3 with GitHub's account 3 (org-users' GET /users?since=3), which the replay bound to that account's twin ID (backlog: normalise-docs-urls)"
	)
	const o = scOrgUsers
	// The repository searches with results: org:ghtwin-lab and
	// org:ghtwin-lab sandbox as each member, and org:ghtwin-lab anonymously.
	repoSearches := []int{180, 181, 236, 237, 292, 293, 597, 781, 782, 837, 838, 893, 894, 1198}
	// q=ghtwin in:login as each persona.
	loginSearches := []int{178, 234, 290, 346, 779, 835, 891, 947}
	// charlie's repository searches, and every persona's without q.
	charlieRepos := []int{348, 349, 949, 950}
	noQuery := []int{182, 238, 294, 350, 783, 839, 895, 951}
	return []Declared{
		{Cause: causeBestMatch, Reason: bestMatch, Scenario: o, Steps: repoSearches, Where: "body.items[*]", Kind: DivTieOrder},
		{Cause: causeStorageSize, Reason: size, Scenario: o, Steps: repoSearches, Where: "body.items[*].size", Kind: DivValue},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: loginSearches, Where: "body.items*|body.total_count"},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: charlieRepos},
		{Cause: causeDocsVersionID, Reason: docs, Scenario: o, Steps: noQuery, Where: "body.documentation_url", Kind: DivValue},
	}
}
