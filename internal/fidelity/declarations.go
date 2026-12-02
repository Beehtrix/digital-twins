package fidelity

import (
	"slices"
	"strings"
)

// Root causes of declared divergences. Each names where the fix is tracked:
// a card in tasks/backlog/ or a decision in docs/.
const (
	causeBudgets     = "GitHub's rate-limit counters count traffic outside the capture"
	causeClientID    = "GitHub repeats X-OAuth-Client-Id on pull request reads, inconsistently"
	causeWeakETag    = "GitHub's ETag is weak when it streams the body"
	causeLastMod     = "GitHub's Last-Modified lags updated_at"
	cause304Type     = "Go's net/http drops Content-Type from a 304"
	causeNested      = "fields.txt leaves out nested repository fields"
	causeSpecGap     = "GitHub sends fields its REST description doesn't have"
	causeAsync       = "GitHub's asynchronous writes and bumps"
	causeMergeable   = "GitHub's mergeable window after a push varies"
	causeSortLag     = "GitHub's sort key lags updatedAt for a few seconds"
	causeLatestOrder = "GitHub's latestReviews order once followed no rule"
	causeEdge        = "some errors come from GitHub's edge, with its headers"
	causeTieOrder    = "GitHub's same-second order on repository-wide comment lists follows no rule"
	causeCountTie    = "GitHub's order among issues with the same comment count follows no rule"
	causeMilestones  = "milestone deletion is not modelled"
	causeGitData     = "the Git Data API is not implemented"
	causeFlagged     = "charlie's account is flagged by GitHub"
	causeLegacyNode  = "GitHub gives a commit with an old date a legacy node ID"
	causeInviteTime  = "GitHub's invitation created_at has milliseconds and a local offset"
)

// Declarations is every accepted divergence, grouped by root cause. Each one
// says why it's accepted and where the fix is tracked. Order matters: the
// first match explains a divergence. A declaration that explains nothing is
// stale and fails TestReplay.
func Declarations() []Declared {
	return slices.Concat(
		headerDeclarations(), repoDeclarations(), pullDeclarations(), gitDataDeclarations(), graphQLDeclarations(), scopesDeclarations(),
		// The 2026-12-02 captures (card 029): one file per card that will fix
		// them, so cards 030 to 037 can each remove their own in parallel. A
		// card whose file is left empty deletes it and its line here.
		dec02Declarations(),
		// card 030: declarations_030_validation.go
		validationDeclarations(),
		// card 031: declarations_031_merges.go
		mergeDeclarations(),
		// card 032: declarations_032_push_lag.go
		pushLagDeclarations(),
		// card 033: declarations_033_repos.go
		repoLifecycleDeclarations(),
		// card 034: declarations_034_reviews.go
		reviewExtrasDeclarations(),
		// card 035: declarations_035_orders.go
		ordersDeclarations(),
		// card 036: declarations_036_org.go
		orgReadsDeclarations(),
		// card 037: declarations_037_forks.go
		forksDeclarations(),
	)
}

func headerDeclarations() []Declared {
	const (
		client  = "on pulls/get and pulls/list (and once issues/get) GitHub usually sends X-OAuth-Client-Id twice, and keeps it on a 304 when it does, but not every time for the same persona and operation (alpha's pulls/get: 158 of 186 twice); no rule fits, so the twin sends it once, and never on a 304 (docs/server.md)"
		budgets = "the lab's personas and the capture machine's address spend GitHub's budgets outside the capture (gh, earlier captures), and GitHub keeps two sharded counters per resource with their own windows; the twin's budgets start full when the replay starts and count only its requests, so used, remaining and reset differ while the headers' presence, limits and resources match (docs/rate-limits.md)"
		weak    = "GitHub marks an ETag weak when it streams the body without a Content-Length, which depends on its servers, not the resource; the twin's are always strong, so a weak one sent back (W/) is a 200 on the twin where GitHub's own weak tag is a 304 (docs/rate-limits.md)"
		lastMod = "on GitHub a pull request's Last-Modified sometimes stays at an earlier updated_at for a while after a bump the body already shows; the twin's is the body's updated_at (docs/rate-limits.md)"
		ct304   = "GitHub's cache keeps Content-Type on an anonymous 304; Go's net/http server deletes it from every 304, so the twin can't send it (docs/rate-limits.md)"
	)
	const etag = "header etag"
	return []Declared{
		{Cause: causeClientID, Reason: client, Where: "header x-oauth-client-id", Kind: DivValue},
		{Cause: causeClientID, Reason: client, Scenario: scLimits, Where: "header x-oauth-client-id", Kind: DivMissing},
		{Cause: causeBudgets, Reason: budgets, Scenario: scReads, Steps: []int{48, 49, 50}, Where: "body.rate.*|body.resources.*|body.data.rateLimit.*", Kind: DivValue},
		{Cause: causeBudgets, Reason: budgets, Scenario: scLimits, Where: "body.rate.*|body.resources.*", Kind: DivValue},
		{Cause: causeBudgets, Reason: budgets, Scenario: scLimits, Where: "body.data.rateLimit.used|body.data.rateLimit.remaining", Kind: DivValue},
		{Cause: causeBudgets, Reason: budgets, Scenario: scLimits, Where: "body.data.rateLimit.resetAt", Kind: DivOrder},
		{Cause: causeWeakETag, Reason: weak, Scenario: scReads, Steps: []int{42}, Where: etag, Kind: DivFormat},
		{Cause: causeWeakETag, Reason: weak, Scenario: scTies, Steps: []int{17, 19, 22, 23, 24}, Where: etag, Kind: DivFormat},
		{Cause: causeWeakETag, Reason: weak, Scenario: scLimits, Steps: []int{23}, Where: etag, Kind: DivFormat},
		{Cause: causeWeakETag, Reason: weak, Scenario: scIssues, Steps: []int{50, 65}, Where: etag, Kind: DivFormat},
		{Cause: causeWeakETag, Reason: weak, Scenario: scReviewDecision, Steps: []int{74}, Where: etag, Kind: DivFormat},
		{Cause: causeWeakETag, Reason: weak, Scenario: scLimits, Steps: []int{24}, Where: "status|body|header content-type|header link|header x-github-media-type|header x-oauth-scopes|header x-accepted-oauth-scopes"},
		{Cause: causeLastMod, Reason: lastMod, Scenario: scPRBumps, Steps: []int{22, 30, 38, 46, 86, 94, 134, 167, 184, 360, 405}, Where: "header last-modified", Kind: DivOrder},
		{Cause: cause304Type, Reason: ct304, Scenario: scLimits, Steps: []int{33}, Where: "header content-type", Kind: DivMissing},
		// Bad credentials (401), an unknown route (404), anonymous GraphQL
		// (403, from Varnish) and anonymous GET /rate_limit (fasthttp).
		{Cause: causeEdge, Reason: "GitHub answers these before its API does, with another Access-Control-Expose-Headers list and, from Varnish or fasthttp, other security headers; the twin sends the API's constant headers on every response (backlog: edge-error-headers)",
			Scenario: scReads, Steps: []int{6, 7, 8, 9, 10, 11, 28, 49, 65}, Where: "header *"},
		{Cause: causeEdge, Reason: "GitHub answers an anonymous GET /rate_limit from fasthttp, with its own headers (backlog: edge-error-headers)",
			Scenario: scLimits, Steps: []int{35}, Where: "header *"},
	}
}

func repoDeclarations() []Declared {
	const (
		nested   = "a pull request's head.repo and base.repo are the repository schema, which fields.txt cuts to what the twin models; X-Twin-Omitted-Fields lists top-level fields only (docs/rest-organisation.md)"
		autoInit = "GitHub commits the README of an auto_init repository about 2 s after creating it, and updated_at and pushed_at are that commit's; the twin's RepoCreated makes the commit in the same tick (backlog: auto-init-commit-time)"
	)
	var d []Declared
	for _, f := range []string{"size", "license", "allow_forking", "web_commit_signoff_required", "pull_request_creation_policy"} {
		d = append(d, Declared{Cause: causeNested, Reason: nested, Where: "body*repo." + f, Kind: DivMissing})
	}
	return append(d,
		Declared{Cause: causeAutoInit, Reason: autoInit, Where: "body*repo.updated_at", Kind: DivOrder},
		Declared{Cause: causeAutoInit, Reason: autoInit, Scenario: scReads, Where: "body*updated_at", Kind: DivOrder},
		Declared{Cause: causeAutoInit, Reason: autoInit, Scenario: scReads, Where: "body*pushed_at", Kind: DivOrder},
		Declared{Cause: causeAutoInit, Reason: autoInit, Scenario: scIssues, Steps: []int{2}, Where: "body.updated_at|header last-modified", Kind: DivOrder},
	)
}

func pullDeclarations() []Declared {
	const (
		testMerge = "GitHub sends the SHA of its test merge for an open pull request; the twin makes no test merge and sends null (docs/rest-pull-requests.md; backlog: test-merge-commits)"
		labels    = "the lab deletes a label (03:48:46) and labels with GitHub's default \"bug\"; the twin has no label deletion and creates no default labels, so the renamed label stays on the pull request and \"bug\" isn't default (backlog: label-deletion-and-defaults)"
		specGap   = "GitHub sends archived_at on a pull request's labels; the pinned REST description doesn't have it, so the generated server can't (backlog: spec-gaps)"
		async     = "GitHub applies some writes after it answers them, beyond the delays the lab sets (a review's bump readable 10 s late, mergeable null after a change: card 023): a push reaches the pull request about 1 s after pushed_at, a force push didn't bump it at all, and some writes straddle a second; the twin applies each cause in its tick (backlog: push-visibility-lag)"
		mergeable = "after a push to the head GitHub's mergeable read null from 2 to 6 s and was known by 9 s, but once known again at 5 s; the lab's mergeable_push_delay is 7 s, which fits every other read (card 023)"
	)
	var d []Declared
	d = append(d, lagDeclarations(async)...)
	return append(d,
		Declared{Cause: causeMergeable, Reason: mergeable, Scenario: scPRBumps, Steps: []int{153}, Where: "body.mergeable", Kind: DivType},
		// Read within a second of a push, before it reached the pull request
		// on GitHub, mergeable still had the old head's value; the twin has
		// the push, so it reads null.
		Declared{Cause: causeAsync, Reason: async, Scenario: scPRBumps, Steps: []int{151, 167, 176}, Where: "body.mergeable", Kind: DivType},
		Declared{Cause: causeTestMerge, Reason: testMerge, Where: "body*merge_commit_sha", Kind: DivType},
		Declared{Cause: causeSpecGap, Reason: specGap, Where: "body*labels[*].archived_at", Kind: DivMissing},
		Declared{Cause: causeLabels, Reason: labels, Where: "body*labels*", Kind: DivExtra},
		Declared{Cause: causeLabels, Reason: labels, Where: "body*labels[*].default", Kind: DivValue},
		// The push lag shows as the head SHA and the URLs made from it.
		Declared{Cause: causeAsync, Reason: async, Scenario: scPRBumps, Where: "body*head.sha", Kind: DivIdentity},
		Declared{Cause: causeAsync, Reason: async, Scenario: scPRBumps, Where: "body*statuses*", Kind: DivValue},
		Declared{Cause: causeAsync, Reason: async, Scenario: scPRBumps, Steps: []int{151, 167}, Where: "body.commits", Kind: DivValue},
		Declared{Cause: causeAsync, Reason: async, Scenario: scPRBumps, Steps: []int{151, 167}, Where: "body.additions", Kind: DivValue},
		// Read 3 s after the bump: GraphQL DESC put #5 last and REST asc put
		// it first, by its creation time (docs/domain-pull-requests.md).
		Declared{Cause: causeSortLag, Reason: "a list ordered by updated is ordered by a stale value for a few seconds after a bump; the twin orders by the true updatedAt by default, and the lag belongs to a toggle (backlog: delayed-updatedat-bumps)",
			Scenario: scTies, Steps: []int{18, 19}, Kind: DivTieOrder},
		// Within a second, GitHub's order was neither by ID nor reversed by
		// direction: 13:52:30 came back by descending ID in asc and ascending
		// in desc, 13:53:44 ascending in both (edges 116, 117, 119, 123).
		Declared{Cause: causeTieOrder, Reason: "on GET /repos/{o}/{r}/issues/comments with sort=created or sort=updated, comments created in the same second come back in an order that isn't by ID, isn't reversed by direction, and differs from second to second; the twin breaks ties by ID in the sort's direction, as GitHub does on the per-PR list and in GraphQL (docs/domain-pull-requests.md)",
			Scenario: scEdges, Steps: []int{116, 117, 119, 123}, Kind: DivTieOrder},
		// sort=comments: #4 and #5 (one comment each) came 5, 4 both ways,
		// while #1 and #3 (six each) came 3, 1 descending and 1, 3 ascending
		// (issues 012, 013). The twin breaks ties by ID in the direction.
		Declared{Cause: causeCountTie, Reason: "on GET /repos/{o}/{r}/issues?sort=comments, issues with the same count come back in an order that is by ID in one pair and not reversed by direction in another; the twin breaks ties by ID in the sort's direction, as its other keyset orders do",
			Scenario: scIssues, Steps: []int{13}, Where: "body*"},
		// The lab can't delete pr-bumps' milestone #1, which GitHub deleted
		// in its cleanup, so milestone=1 still finds it.
		// review-decision 127 and 135: admin's approval (03:52:48) came before
		// bravo's (03:53:28), though every other latestReviews and every
		// latestOpinionatedReviews read was newest first.
		Declared{Cause: causeLatestOrder, Reason: "latestReviews twice put an older review first (review-decision 127 and 135), where its other reads and every latestOpinionatedReviews read were newest first by submission; the twin orders newest first (prproj.LatestReviews)",
			Scenario: scReviewDecision, Steps: []int{127, 135}, Where: "body.data.repository.pullRequest.latestReviews.nodes*"},
		Declared{Cause: causeMilestones, Reason: "the twin has no milestone_deleted event, so a milestone GitHub deleted (pr-bumps' cleanup) still exists in the lab world and milestone=1 is a 200, not GitHub's 422 (backlog: label-deletion-and-defaults)",
			Scenario: scIssues, Steps: []int{31}, Where: "status|body|header cache-control|header etag|header vary"},
	)
}

// gitDataDeclarations are the diff captures' setup: they build each commit
// through the Git Data API, reading the parent commit by a SHA that came from
// git/get-ref. The twin doesn't implement those reads, so it never gave the
// SHA the request sends. Only these steps, so an unbound request elsewhere
// still fails.
func gitDataDeclarations() []Declared {
	const reason = "the diff captures read git/commits/{sha} with the SHA git/get-ref answered; the twin implements neither (both answer not implemented), so it has no value to bind (backlog: repository-contents-api)"
	return []Declared{
		{Cause: causeGitData, Reason: reason, Scenario: scDiffs, Steps: []int{17, 47}, Where: WhereRequest, Kind: DivUnbound},
		{Cause: causeGitData, Reason: reason, Scenario: scDiffLines, Steps: []int{8, 30}, Where: WhereRequest, Kind: DivUnbound},
	}
}

func graphQLDeclarations() []Declared {
	const validation = "gqlgen validates queries with graphql-js's messages; GitHub has its own wording, a path naming the operation, and extensions (backlog: graphql-validation-errors)"
	return []Declared{
		{Cause: causeValidation, Reason: validation, Scenario: scReads, Where: "body.errors*"},
	}
}

// lagDeclarations are the timestamp orders GitHub's asynchronous writes
// change, each at the read steps where it first shows (a moment read again
// later is a repeat, explained with its first). Only timestamps, only
// these steps: a bump the twin makes where GitHub makes none, such as on a
// reaction, still fails.
func lagDeclarations(async string) []Declared {
	const labelLag = "the lab can't delete a label (03:48:46), whose delayed bump moves the PR's updatedAt on GitHub (backlog: label-deletion-and-defaults)"
	const times = "body*updatedAt|body*updated_at|body*pushed_at|body*submitted_at|body*createdAt|body*publishedAt|body*submittedAt"
	lag := func(cause, reason, scenario string, steps ...int) []Declared {
		return []Declared{{Cause: cause, Reason: reason, Scenario: scenario, Steps: steps, Where: times, Kind: DivOrder}}
	}
	return slices.Concat(
		lag(causeLabels, labelLag, scPRBumps, 67, 70),
		// Pushes reach the PR about 1 s after pushed_at (contents API, the
		// 2021 fast-forward); the force push didn't bump it at all.
		lag(causeAsync, async, scPRBumps, 151, 152, 167, 168, 172, 176, 181, 184),
		// The issue comment edit (03:50:50), read a second later, unseen.
		lag(causeAsync, async, scPRBumps, 192),
		// Writes that straddle a second: the review whose updatedAt is a
		// second after its createdAt (251), the reply's bump a second after
		// the reply (253), the review body edit's (285). The reviews' 10 s
		// delay itself is modelled (the lab's updated_at_delay).
		lag(causeAsync, async, scPRBumps, 249, 251, 253, 285),
		// The head branch deleted 8 s after the merge, read before it showed.
		lag(causeAsync, async, scPRBumps, 397),
		// A review created a second before it was submitted (29), and the
		// pushes that reached the PR a second after pushed_at (57, 106).
		lag(causeAsync, async, scReviewDecision, 29, 57, 106),
		// A review of three comments that straddled a second: the first's
		// updated_at and the third's created_at a second after the first's
		// created_at and the review's submitted_at.
		[]Declared{{Cause: causeAsync, Reason: async, Scenario: scDiffs, Steps: []int{62}, Where: "body[*].created_at|body[*].updated_at", Kind: DivOrder}},
		// The same review's comments, read again by the limits capture.
		[]Declared{{Cause: causeAsync, Reason: async, Scenario: scLimits, Steps: []int{21}, Where: "body[*].created_at|body[*].updated_at", Kind: DivOrder}},
	)
}

// scopesDeclarations are what the scopes capture (card 028) shows the twin
// can't know or doesn't model yet, beyond the causes other scenarios share.
func scopesDeclarations() []Declared {
	const (
		budgets  = "the lab's personas spend GitHub's budgets outside the capture, so used, remaining and reset differ (docs/rate-limits.md)"
		weak     = "GitHub marks an ETag weak when it streams the body, which depends on its servers, not the resource (docs/rate-limits.md)"
		autoInit = "GitHub commits the README of an auto_init repository about 2 s after creating it; the twin makes it in the same tick (backlog: auto-init-commit-time)"
		specGap  = "an owner's GET /orgs/{org} has secret_scanning_validity_checks_enabled, which the pinned REST description doesn't, so the generated server can't send it (backlog: spec-gaps)"
		flagged  = "GitHub flagged ghtwin-charlie at sign-up (docs/test-org.md): its rate limits are lower than a normal account's on every resource but core and graphql, and its pending invitation, which REST's invitations list shows, is missing from GraphQL's pendingMembers for everyone; the twin has no flagged accounts, and charlie can't be replaced (no new accounts)"
		legacy   = "GitHub gave the lab's commit dated 2020-01-02 a legacy MDY6 node ID and its 2026 commits next-generation C_ IDs, in the same repository; the cutoff date isn't known, so the twin gives every commit the new format (backlog: graphql-legacy-node-ids)"
		invite   = "GitHub sends an invitation's created_at with milliseconds and a +11:00 offset, unlike every other timestamp; which offset (the inviter's, a server's) isn't known (docs/rest-organisation.md)"
	)
	// The resources whose limit is lower for charlie; core and graphql
	// aren't.
	resources := []string{
		"actions_runner_registration", "audit_log", "audit_log_streaming", "code_scanning_autofix", "code_search",
		"copilot_usage_records", "dependency_sbom", "dependency_snapshots", "enterprise_token_inventory", "scim", "search", "source_import",
	}
	lowered := make([]string, 0, 2*len(resources))
	for _, r := range resources {
		lowered = append(lowered, "body.resources."+r+".limit", "body.resources."+r+".remaining")
	}
	return []Declared{
		{Cause: causeFlagged, Reason: flagged, Scenario: scScopes, Steps: []int{140}, Where: strings.Join(lowered, "|"), Kind: DivValue},
		{Cause: causeFlagged, Reason: flagged, Scenario: scScopes, Steps: []int{169, 174, 175, 182}, Where: "body.data.*.pendingMembers.totalCount", Kind: DivValue},
		{Cause: causeFlagged, Reason: flagged, Scenario: scScopes, Steps: []int{174}, Where: "body.data.organization.pendingMembers.nodes*", Kind: DivExtra},
		// alpha's pendingMembers behind a fragment: GitHub's 0 is the hidden
		// invitation too, but the twin's 1 shows as the whole organisation.
		{Cause: causeFlagged, Reason: flagged, Scenario: scScopes, Steps: []int{163}, Where: "body.data.repositoryOwner.pendingMembers.totalCount", Kind: DivValue},
		{Cause: causeBudgets, Reason: budgets, Scenario: scScopes, Steps: []int{48, 94, 140}, Where: "body.rate.*|body.resources.*.used|body.resources.*.remaining|body.resources.*.reset", Kind: DivValue},
		{Cause: causeWeakETag, Reason: weak, Scenario: scScopes, Steps: []int{26, 118, 142, 143, 145}, Where: "header etag", Kind: DivFormat},
		{Cause: causeAutoInit, Reason: autoInit, Scenario: scScopes, Steps: []int{19, 20, 21}, Where: "body*updated_at|body*pushed_at|header last-modified", Kind: DivOrder},
		{Cause: causeSpecGap, Reason: specGap, Scenario: scScopes, Steps: []int{53}, Where: "body.secret_scanning_validity_checks_enabled", Kind: DivMissing},
		{Cause: causeLegacyNode, Reason: legacy, Scenario: scScopes, Steps: []int{31, 77, 123}, Where: "body[*].node_id", Kind: DivValue},
		{Cause: causeInviteTime, Reason: invite, Scenario: scScopes, Steps: []int{63}, Where: "body[*].created_at", Kind: DivFormat},
	}
}
