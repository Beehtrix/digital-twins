package fidelity

// Card 033 (repository lifecycle, empty repositories and default labels)
// models what its earlier declarations explained: default labels, label
// deletion, repository deletion, an empty repository's pushed_at and the
// auto_init commit's time. This is what modelling label deletion uncovered in
// pr-bumps (a second one, a milestone's updated_at, is modelled by card 095).

const (
	causeLabelBumpLag = "GitHub's bump for a deleted label landed sooner than the lab's updated_at_delay"
)

func repoLifecycleDeclarations() []Declared {
	const (
		labelLag = "pr-bumps deletes a label on the pull request at 03:48:46; GitHub's delayed bump of its updatedAt was readable a second later (03:48:47, read at 03:48:50), where the lab's updated_at_delay (10 s, the reviews' and dismissals' delay) holds the twin's until 03:48:56 (docs/domain-pull-requests.md updatedAt)"
	)
	return []Declared{
		{Cause: causeLabelBumpLag, Reason: labelLag, Scenario: scPRBumps, Steps: []int{67}, Where: "body.data.repository.pullRequest.updatedAt", Kind: DivOrder},
	}
}
