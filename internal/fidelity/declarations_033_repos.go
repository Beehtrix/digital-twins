package fidelity

// Card 033 (repository lifecycle, empty repositories and default labels)
// models what its earlier declarations explained: default labels, label
// deletion, repository deletion, an empty repository's pushed_at and the
// auto_init commit's time. These two are what modelling label deletion
// uncovered in pr-bumps.

const (
	causeLabelBumpLag  = "GitHub's bump for a deleted label landed sooner than the lab's updated_at_delay"
	causeMilestoneBump = "milestoning a pull request moves the milestone's updated_at on GitHub"
)

func repoLifecycleDeclarations() []Declared {
	const (
		labelLag  = "pr-bumps deletes a label on the pull request at 03:48:46; GitHub's delayed bump of its updatedAt was readable a second later (03:48:47, read at 03:48:50), where the lab's updated_at_delay (10 s, the reviews' and dismissals' delay) holds the twin's until 03:48:56 (docs/domain-pull-requests.md updatedAt)"
		milestone = "GitHub's milestone.updated_at moved to the milestoning (03:48:53) when the pull request was added to it; the twin's issue_milestoned bumps the pull request only, and the milestone keeps its creation time (card 095)"
	)
	return []Declared{
		{Cause: causeLabelBumpLag, Reason: labelLag, Scenario: scPRBumps, Steps: []int{67}, Where: "body.data.repository.pullRequest.updatedAt", Kind: DivOrder},
		// Step 69, the milestoning itself, since card 091 replays it (the
		// reads after repeat it).
		{Cause: causeMilestoneBump, Reason: milestone, Scenario: scPRBumps, Steps: []int{69}, Where: "body.milestone.updated_at", Kind: DivOrder},
	}
}
