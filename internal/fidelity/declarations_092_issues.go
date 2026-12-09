package fidelity

import "slices"

// Card 092 implemented the issue mutations and the Issue type's core fields:
// their steps in issues-graphql are left out of card 050's scenario-wide
// cause and compared. What is left of them is charlie's flagged account and
// the normaliser (the milestone the steps start from was a write card 095
// implemented).

// issueGraphQLSteps are issues-graphql's steps for card 092: the issue
// mutations (not addComment, 48 and 49), updateIssueIssueType, the reads of
// one issue (Repository.issue, node and nodes), and the transfer and
// deletes.
func issueGraphQLSteps() []int {
	var out []int
	for n := 11; n <= 54; n++ {
		if n != 48 && n != 49 {
			out = append(out, n)
		}
	}
	return slices.Concat(out, []int{117, 118, 142, 143, 144, 145, 146, 147, 159, 160, 161, 162, 163, 164, 165, 166, 167, 168, 169, 170})
}

func issueGraphQLDeclarations() []Declared {
	const (
		flagged = "GitHub hides the flagged ghtwin-charlie's issue from others (card 050): admin's reopenIssue of it (41) answered NOT_FOUND; the twin doesn't model a flagged account and reopens it"
		message = "deleteIssue's NOT_FOUND names the issue, \"Could not resolve to a node with the global id of '<node ID>'.\", which the twin gives with its own node ID; the normaliser replaces node IDs under id keys, not inside messages (backlog: normalise-ids-in-messages)"
	)
	return []Declared{
		{Cause: causeFlagged, Reason: flagged, Scenario: scIssuesGraphQL, Steps: []int{41}},
		{Cause: causeNodeMessage, Reason: message, Scenario: scIssuesGraphQL, Steps: []int{166, 167, 170}, Where: whereFirstMessage, Kind: DivValue},
	}
}
