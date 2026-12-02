package fidelity

// Card 031 (merges, the review gate and mergeability) made the test merge,
// froze the base SHA and retests on base moves, which removed its earlier
// declarations. What is left is timing: when a push reaches GitHub's pull
// request (card 032's push lag) and how long mergeable stays null after it.

const (
	causeMergeWindow = "GitHub's mergeable_state and merge_commit_sha move with mergeable, whose timing after a push the twin doesn't match"
	causeMergePush   = "GitHub's merge moves the base branch a second before merged_at"
)

func mergeDeclarations() []Declared {
	const (
		window = "mergeable_state (served since card 031) and merge_commit_sha change when mergeable does: unknown while it is null, and the new test merge once it is known. Where the twin's mergeable is declared for a push's timing (the push lag of card 032, a push window shorter or longer than the lab's 7 s), these diverge with it: push-lag's REST reads knew the new test merge 2 to 3 s after each push, pr-bumps' and forks' reads around their pushes, and merge-gate's REST reads in the second after main moved (049, 080) still had the old mergeable, as the head push's GraphQL read (124) was UNKNOWN once where the twin keeps the known conflict"
		push   = "on GitHub the merge's commit reached the base branch (base.repo.pushed_at) a second before the pull request's merged_at; the twin moves the branch and merges in one tick (card 031)"
	)
	const (
		state = "body.mergeable_state|body.merge_commit_sha"
		merge = "body.mergeable|" + state + "|body.data.repository.pullRequest.mergeable|body.data.repository.pullRequest.mergeStateStatus"
	)
	return []Declared{
		{Cause: causeMergeWindow, Reason: window, Scenario: scPushLag, Where: state},
		{Cause: causeMergeWindow, Reason: window, Scenario: scPRBumps, Steps: []int{151, 153, 167, 176}, Where: state},
		{Cause: causeMergeWindow, Reason: window, Scenario: scForks, Steps: []int{38}, Where: state},
		{Cause: causeMergeWindow, Reason: window, Scenario: scMergeGate, Steps: []int{49, 80, 124}, Where: merge},
		{Cause: causeMergePush, Reason: push, Scenario: scMergeOK, Steps: []int{23}, Where: "body.closed_at|body.merged_at|body.updated_at|header last-modified", Kind: DivOrder},
	}
}
