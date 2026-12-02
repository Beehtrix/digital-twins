package fidelity

// Card 037 (pull requests from forks) removes these: the forks capture,
// whose #11 is told with a same-repository stand-in head (lab/forks.go).

const (
	causeForkHead = "a pull request whose head is in a fork is not modelled"
	causeForkRepo = "a fork's own fields are not GitHub's"
)

func forksDeclarations() []Declared {
	const (
		head = "the twin can't open a pull request from a fork, so the lab opens #11 from a branch of the same name in sandbox-a, pushed with the fork's commits: head.label, head.repo, head.user, maintainer_can_modify (the twin's is false), isCrossRepository and headRepository name sandbox-a, sandbox-a's pushed_at moves with the stand-in's pushes, and after the fork is deleted (no event) GitHub's head.repo and headRepository are null while the twin's remain (card 037)"
		fork = "GitHub's fork has issues off (has_issues false), and its parent and source are the full repository without permissions; the twin's fork has has_issues true and parent and source cut as nested repositories are, with the viewer's permissions (card 037)"
	)
	const prHead = "body.head*|body.maintainer_can_modify|body.base.repo.pushed_at|body.base.repo.forks|body.base.repo.forks_count|body.data.repository.pullRequest.headRepository*|body.data.repository.pullRequest.isCrossRepository"
	return []Declared{
		{Cause: causeForkRepo, Reason: fork, Scenario: scForks, Steps: []int{3, 6, 7}, Where: "body.has_issues|body.parent*|body.source*"},
		{Cause: causeForkRepo, Reason: fork, Scenario: scForks, Steps: []int{10, 11}, Where: "body[*].has_issues", Kind: DivValue},
		{Cause: causeForkHead, Reason: head, Scenario: scForks, FromStep: 18, Where: prHead},
		{Cause: causeForkHead, Reason: head, Scenario: scForks, Steps: []int{33}},
	}
}
