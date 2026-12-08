package fidelity

// dec02Declarations are the 2026-12-02 captures' divergences whose causes
// earlier scenarios already declared and nothing will fix, and those outside
// the twin's domains. Each card's own are in declarations_0NN_*.go.

const causeNoIssues = "issues that aren't pull requests are outside the twin's domains"

func dec02Declarations() []Declared {
	const (
		weak      = "a token's ETag is strong on GitHub but for a non-empty pulls/list, and this issues/get read was weak, streamed without a Content-Length, where 317 others were strong; no rule tells it apart (docs/rate-limits.md#conditional-requests-observed)"
		issues    = "new-repos opens issue #1 in cap-init to label it; the twin models pull requests, not other issues, so issues/1, its events and timeline are 404 (backlog: issues-domain)"
		mergeable = "GitHub's mergeable was still null 8 s after the fork's second push (04:13:04); in the lab the push reaches #11 2 s later and mergeable is known a second after that, by the 04:13:12 read (cards 023 and 032: the window varies)"
	)
	const etag = "header etag"
	return []Declared{
		{Cause: causeWeakETag, Reason: weak, Scenario: scReviewExtras, Steps: []int{74}, Where: etag, Kind: DivFormat},
		{Cause: causeMergeable, Reason: mergeable, Scenario: scForks, Steps: []int{38}, Where: WhereMergeable, Kind: DivType},
		{Cause: causeNoIssues, Reason: issues, Scenario: scNewRepos, Steps: []int{68, 70, 73, 74, 75}},
	}
}
