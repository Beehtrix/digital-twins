package fidelity

// Card 031 (merges, the review gate and mergeability) made the test merge,
// froze the base SHA and retests on base moves, which removed its earlier
// declarations. Card 032's push lag removed most of what was left: timing,
// now one read of forks (declarations_032_push_lag.go has the others).

const (
	causeMergeWindow = "GitHub's mergeable_state and merge_commit_sha move with mergeable, whose timing after a push the twin doesn't match"
	causeMergePush   = "GitHub's merge moves the base branch a second before merged_at"
)

func mergeDeclarations() []Declared {
	const (
		window = "mergeable_state (served since card 031) and merge_commit_sha change when mergeable does: unknown while it is null, and the new test merge once it is known. forks' read 8 s after its second push (38) still had mergeable null, where the lab's has run out (declarations_dec02.go), so these diverge with it"
		push   = "on GitHub the merge's commit reached the base branch (base.repo.pushed_at) a second before the pull request's merged_at; the twin moves the branch and merges in one tick (card 031)"
	)
	const state = "body.mergeable_state|body.merge_commit_sha"
	return []Declared{
		{Cause: causeMergeWindow, Reason: window, Scenario: scForks, Steps: []int{38}, Where: state},
		{Cause: causeMergePush, Reason: push, Scenario: scMergeOK, Steps: []int{23}, Where: "body.closed_at|body.merged_at|body.updated_at|header last-modified", Kind: DivOrder},
	}
}
