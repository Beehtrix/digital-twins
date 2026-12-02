package fidelity

// dec02Declarations are the 2026-12-02 captures' divergences whose causes
// earlier scenarios already declared and nothing will fix, and those outside
// the twin's domains. Each card's own are in declarations_0NN_*.go.

const causeNoIssues = "issues that aren't pull requests are outside the twin's domains"

func dec02Declarations() []Declared {
	const (
		weak      = "GitHub marks an ETag weak when it streams the body, which depends on its servers, not the resource (docs/rate-limits.md)"
		issues    = "new-repos opens issue #1 in cap-init to label it; the twin models pull requests, not other issues, so issues/1, its events and timeline are 404 (backlog: issues-domain)"
		mergeable = "GitHub's mergeable was still null 8 s after the fork's second commit (04:13:04); the lab pushes the stand-in at the contents API's answer (04:13:05), so its 7 s mergeable_push_delay has run out at the 04:13:12 read (card 023: the window varies)"
		spec      = "an owner's GET /orgs/{org} has secret_scanning_validity_checks_enabled, which the pinned REST description doesn't, so the generated server can't send it (backlog: spec-gaps)"
	)
	const etag = "header etag"
	return []Declared{
		{Cause: causeWeakETag, Reason: weak, Scenario: scPROrders, Steps: []int{2, 4, 6, 8, 10, 12, 14, 16, 17, 19, 21, 23, 25, 27, 29, 31, 33, 34}, Where: etag, Kind: DivFormat},
		{Cause: causeWeakETag, Reason: weak, Scenario: scReviewExtras, Steps: []int{74}, Where: etag, Kind: DivFormat},
		{Cause: causeWeakETag, Reason: weak, Scenario: scForks, Steps: []int{7}, Where: etag, Kind: DivFormat},
		{Cause: causeMergeable, Reason: mergeable, Scenario: scForks, Steps: []int{38}, Where: WhereMergeable, Kind: DivType},
		{Cause: causeNoIssues, Reason: issues, Scenario: scNewRepos, Steps: []int{68, 70, 73, 74, 75}},
		{Cause: causeSpecGap, Reason: spec, Scenario: scOrgReads, Steps: []int{2, 74}, Where: "body.secret_scanning_validity_checks_enabled", Kind: DivMissing},
	}
}
