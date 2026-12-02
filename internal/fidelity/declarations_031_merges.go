package fidelity

// Card 031 (merges, the review gate and mergeability) removes these: the
// merge-gate and merge-ok captures, and the test merge commit
// (pullDeclarations).

const (
	causeTestMerge     = "no test merge commit for an open pull request"
	causeBaseFrozen    = "GitHub keeps a pull request's base SHA when its base branch moves"
	causeMergeableBase = "GitHub retests mergeability when the base moves, and keeps a conflict known through a head push"
	causeMergePush     = "GitHub's merge moves the base branch a second before merged_at"
)

func mergeDeclarations() []Declared {
	const (
		frozen = "after a commit to main, REST base.sha and GraphQL baseRefOid kept the SHA main had when the pull request was opened (merge-gate 049 on, and the merged pull requests in pr-orders' lists); the twin's base SHA is the base branch's tip (card 031)"
		retest = "GitHub tests merges itself: a new pull request read null a moment after its 2 s window (merge-gate 008), a base move made mergeable null or UNKNOWN for about a second (050, 051, 081, 082), and a head push that kept the conflict stayed false on REST and was UNKNOWN once on GraphQL (125 to 129); the twin's mergeability is seeded, hidden only after an open or a head move, so it reads null for its 7 s push window (card 031)"
		push   = "on GitHub the merge's commit reached the base branch (base.repo.pushed_at) a second before the pull request's merged_at; the twin moves the branch and merges in one tick (card 031)"
	)
	const (
		mergeable = "body.mergeable|body.data.repository.pullRequest.mergeable|body.data.repository.pullRequest.mergeStateStatus"
		baseSHA   = "body.base.sha|body.data.repository.pullRequest.baseRefOid"
	)
	return []Declared{
		{Cause: causeBaseFrozen, Reason: frozen, Scenario: scMergeGate, FromStep: 49, Where: baseSHA, Kind: DivIdentity},
		{Cause: causeBaseFrozen, Reason: frozen, Scenario: scPROrders, Steps: []int{19, 23, 27, 31}, Where: "body[*].base.sha", Kind: DivIdentity},
		{Cause: causeMergeableBase, Reason: retest, Scenario: scMergeGate, Steps: []int{8, 50, 51, 81, 82, 125, 126, 127, 128, 129}, Where: mergeable},
		{Cause: causeMergePush, Reason: push, Scenario: scMergeOK, Steps: []int{23}, Where: "body.closed_at|body.merged_at|body.updated_at|header last-modified", Kind: DivOrder},
	}
}
