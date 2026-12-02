package fidelity

// Card 033 (repository lifecycle, empty repositories and default labels)
// removes these: the new-repos capture, the two repositories it leaves in
// the lab, and pushed_at. The earlier captures' auto_init and label
// declarations (repoDeclarations, pullDeclarations, lagDeclarations,
// scopesDeclarations) use causeAutoInit and causeLabels too: check them.

const (
	causeAutoInit     = "auto_init's commit lands 2 s after the repository on GitHub"
	causeLabels       = "label deletion and default labels are not modelled"
	causeEmptyRepo    = "an empty repository's reads are not GitHub's"
	causeRepoDeleted  = "repository deletion is not modelled"
	causeRefPushedAt  = "deleting a branch moves GitHub's pushed_at"
	causeContentsRoot = "the twin doesn't route contents/ with an empty path"
)

func repoLifecycleDeclarations() []Declared {
	const (
		autoInit = "GitHub commits the README of an auto_init repository a second or two after creating it, and updated_at and pushed_at are that commit's; the twin's RepoCreated makes the commit in the same tick (card 033)"
		labels   = "GitHub gives every new repository its ten default labels (accessibility, bug, documentation, duplicate, enhancement, good first issue, help wanted, invalid, question, wontfix); the twin makes none (card 033)"
		empty    = "an empty repository: GitHub sets pushed_at and updated_at two seconds after created_at with no commit, and answers contents/ with 404 \"This repository is empty.\" and a docs.github.com/v3 documentation_url; the twin has pushed_at null, which REST's schema can't hold (repos/get answers 500), and GraphQL reads null (card 033)"
		contents = "GET /repos/{o}/{r}/contents/ (the root, an empty path) matches no route in the twin, so it is an unknown route's 404 rather than repos/get-content's not implemented: the route table wants a path (card 033 reads it for the empty repository; backlog: repository-contents-api)"
		deleted  = "new-repos deletes both its repositories (04:04:53); the twin has no repository deletion, so they stay in the lab: still readable after, counted in the organisation's repository counts, and listed in every repository list after them, which shifts the lists (card 033)"
		refPush  = "deleting a branch through the git refs API moved the repository's pushed_at on GitHub (sandbox-a's to push-lag's deletion at 04:05:02, and to review-extras' at 04:10:39; sandbox-b's to merge-ok's last at 04:07:01, seen first in pr-orders' popularity lists); the twin's head_ref_deleted doesn't (card 033)"
	)
	const times = "body*updated_at|body*pushed_at|body*updatedAt|body*pushedAt|header last-modified"
	return []Declared{
		// The empty public repository, before and after its first commit.
		{Cause: causeEmptyRepo, Reason: empty, Scenario: scNewRepos, Steps: []int{3, 4, 28, 29}},
		{Cause: causeEmptyRepo, Reason: empty, Scenario: scNewRepos, Steps: []int{7, 32}, Where: "body.message|body.documentation_url", Kind: DivValue},
		{Cause: causeContentsRoot, Reason: contents, Scenario: scNewRepos, Steps: []int{7, 32}, Kind: DivMissing},
		{Cause: causeEmptyRepo, Reason: empty, Scenario: scNewRepos, Steps: []int{13, 38, 54, 55, 64}, Where: times},
		{Cause: causeEmptyRepo, Reason: empty, Scenario: scNewRepos, Steps: []int{50, 51}, Where: times, Kind: DivType},
		{Cause: causeContentsRoot, Reason: contents, Scenario: scNewRepos, Steps: []int{20, 43, 58}},
		// The auto_init repository.
		{Cause: causeAutoInit, Reason: autoInit, Scenario: scNewRepos, Steps: []int{16, 17, 26}, Where: times, Kind: DivOrder},
		{Cause: causeAutoInit, Reason: autoInit, Scenario: scNewRepos, Steps: []int{50, 51}, Where: "body[*].updated_at|body[*].pushed_at|body.data.organization.repositories.nodes[*].pushedAt|body.data.organization.repositories.nodes[*].updatedAt", Kind: DivOrder},
		{Cause: causeAutoInit, Reason: autoInit, Scenario: scOrgReads, Steps: []int{10, 70}, Where: times, Kind: DivOrder},
		{Cause: causeLabels, Reason: labels, Scenario: scNewRepos, Steps: []int{9, 22, 34, 45, 60}},
		{Cause: causeRepoDeleted, Reason: deleted, Scenario: scNewRepos, Steps: []int{79, 80, 81, 82}},
		{Cause: causeRepoDeleted, Reason: deleted, Scenario: scOrgReads, Steps: []int{2, 3, 4, 74}, Where: "body.public_repos|body.total_private_repos|body.owned_private_repos", Kind: DivValue},
		{Cause: causeRepoDeleted, Reason: deleted, Scenario: scOrgReads, Steps: []int{70}, Where: WhereItems},
		{Cause: causeRepoDeleted, Reason: deleted, Scenario: scForks, Steps: []int{11}, Where: WhereItems},
		{Cause: causeRefPushedAt, Reason: refPush, Scenario: scPROrders, Steps: []int{8, 19, 21}, Where: "body[*].closed_at|body[*].updated_at", Kind: DivOrder},
	}
}
