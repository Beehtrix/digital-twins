package fidelity

// Card 071's search: GET /search/users and GET /search/repositories in
// org-users, both versions.

const (
	// causeBestMatch is GitHub's order among results of equal score, which
	// the captures show no rule for.
	causeBestMatch = "GitHub's best-match order among equal scores follows no rule"
)

func searchDeclarations() []Declared {
	const (
		bestMatch = "every result scores 1.0 (the twin has no relevance model, and GitHub's score was 1.0 in every capture), and GitHub's order among them follows no rule the captures show: org:ghtwin-lab gives sandbox-b, private-collab, sandbox-a, private-sandbox (not by ID, name, created, pushed or size), and \"sandbox\" another order of the same three; the twin gives the ID, ascending. Nothing to fix: the items are the same and each is compared in GitHub's order (docs/rest-organisation.md#search)"
		size      = "GitHub's size is the repository's storage on disk, which the twin can't derive (as on the repository lists)"
		flagged   = "GitHub hides the flagged ghtwin-charlie from user search (ghtwin in:login finds the other four, even as charlie), and answers charlie's own repository searches with a 422 \"User flagged as spammy.\"; the twin doesn't model a flagged account, so its list has charlie last (extra, after GitHub's four, which are compared item by item) and total_count is 5"
	)
	const o = scOrgUsers
	// The repository searches with results: org:ghtwin-lab and
	// org:ghtwin-lab sandbox as each member, and org:ghtwin-lab anonymously.
	repoSearches := []int{180, 181, 236, 237, 292, 293, 597, 781, 782, 837, 838, 893, 894, 1198}
	// q=ghtwin in:login as each persona.
	loginSearches := []int{178, 234, 290, 346, 779, 835, 891, 947}
	// charlie's repository searches.
	charlieRepos := []int{348, 349, 949, 950}
	return []Declared{
		{Cause: causeBestMatch, Reason: bestMatch, Scenario: o, Steps: repoSearches, Where: "body.items[*]", Kind: DivTieOrder},
		{Cause: causeStorageSize, Reason: size, Scenario: o, Steps: repoSearches, Where: "body.items[*].size", Kind: DivValue},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: loginSearches, Where: "body.items[4]", Kind: DivExtra},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: loginSearches, Where: "body.total_count", Kind: DivValue},
		{Cause: causeFlagged, Reason: flagged, Scenario: o, Steps: charlieRepos},
	}
}
