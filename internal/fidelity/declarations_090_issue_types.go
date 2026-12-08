package fidelity

// Card 090 implemented issue types: their steps in the issue scenarios are
// left out of card 050's scenario-wide cause and compared, and what is left
// of them is the normaliser's.

// issueTypeRequests are issues-rest's issue type requests: the
// organisation's list and writes, the repository's list and the viewer's.
const issueTypeRequests = "* /orgs/ghtwin-lab/issue-types|* /orgs/ghtwin-lab/issue-types/*|GET /repos/*/issue-types|GET /user/issue-types"

// issueTypeGraphQLSteps are issues-graphql's issue type steps: the IDs read
// at the start (the organisation's types, the repository's labels), the
// three mutations, and bravo's read of the organisation's and the
// repository's types. updateIssueIssueType (117, 118) is card 092's.
var issueTypeGraphQLSteps = []int{8, 114, 115, 116, 119, 120, 158} //nolint:gochecknoglobals // a constant list

func issueTypeDeclarations() []Declared {
	const message = "the second deleteIssueType's NOT_FOUND names the deleted type, \"Could not resolve to a node with the global id of '<node ID>'.\", which the twin gives with its own node ID; the normaliser replaces node IDs under id keys, not inside messages (backlog: normalise-ids-in-messages)"
	return []Declared{
		{Cause: causeNodeMessage, Reason: message, Scenario: scIssuesGraphQL, Steps: []int{120}, Where: "body.errors[0].message", Kind: DivValue},
	}
}
