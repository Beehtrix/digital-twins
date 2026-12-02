package fidelity

// Card 032 (push visibility lag) removes these: the push-lag capture, and
// the pushes in merge-gate, merge-ok and forks. The earlier captures' push
// lag is under causeAsync in pullDeclarations and lagDeclarations, with
// writes that straddle a second: check which of those this fixes too.

const (
	causePushLag  = "a push reaches GitHub's pull request a second or two after the push"
	causePushedAt = "GitHub's pushed_at is the pushed commit's time, not the push's answer"
)

func pushLagDeclarations() []Declared {
	const (
		lag = "a push through the contents API reached the pull request on GitHub one to two seconds after the commit: a read in between had the old head SHA, commits, additions and mergeable, and REST and GraphQL disagreed, one having it before the other; the twin applies the push in its tick, so the read sees it (card 032). In push-lag the first lagging read (009) binds GitHub's old head SHA to the twin's new one, so every SHA and URL made from one diverges after it"
		at  = "GitHub's repository pushed_at equals the pushed commit's date, a second before the contents API's answer; the lab pushes at the answer, as the earlier chapters do (card 032 settles when each field moves)"
	)
	const (
		shas  = "body.head.sha|body.data.repository.pullRequest.headRefOid|body[*].sha|body[*].parents[*].sha|body.data.repository.pullRequest.commits.nodes[*].commit.oid"
		urls  = "body.statuses_url|body._links.statuses.href|body[*].url|body[*].html_url|body[*].comments_url|body[*].commit.url|body[*].parents[*].url|body[*].parents[*].html_url"
		count = "body.commits|body.additions|body.deletions|body.changed_files"
		times = "body.updated_at|header last-modified|body.data.repository.pullRequest.updatedAt|body[*].commit.author.date|body[*].commit.committer.date"
		merge = "body.mergeable|body.data.repository.pullRequest.mergeable|body.data.repository.pullRequest.mergeStateStatus"
	)
	return []Declared{
		{Cause: causePushLag, Reason: lag, Scenario: scPushLag, Where: shas, Kind: DivIdentity},
		{Cause: causePushLag, Reason: lag, Scenario: scPushLag, Where: urls + "|" + count, Kind: DivValue},
		{Cause: causePushLag, Reason: lag, Scenario: scPushLag, Where: merge},
		{Cause: causePushLag, Reason: lag, Scenario: scPushLag, Where: times, Kind: DivOrder},
		// alpha's head push at 04:03:12: REST read the old head at 04:03:13,
		// GraphQL the new one with a bump at 04:03:14.
		{Cause: causePushLag, Reason: lag, Scenario: scMergeGate, Steps: []int{123}, Where: shas + "|" + urls + "|" + count + "|" + times + "|" + merge},
		{Cause: causePushLag, Reason: lag, Scenario: scMergeGate, Steps: []int{124}, Where: times, Kind: DivOrder},
		// The fork's second push (04:13:04) bumped #11 a second or two later.
		{Cause: causePushLag, Reason: lag, Scenario: scForks, Steps: []int{38}, Where: times, Kind: DivOrder},
		{Cause: causePushedAt, Reason: at, Scenario: scMergeOK, Steps: []int{13}, Where: "body.data.repository.pullRequest.commits.nodes[*].commit.authoredDate", Kind: DivOrder},
		{Cause: causePushedAt, Reason: at, Scenario: scForks, Steps: []int{43}, Where: "body.data.repository.pullRequest.commits.nodes[*].commit.authoredDate", Kind: DivOrder},
	}
}
