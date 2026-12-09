package fidelity

import (
	"slices"
	"strings"
)

// Card 092 implemented the issue mutations and the Issue type's core fields:
// their steps in issues-graphql are left out of card 050's scenario-wide
// cause and compared. What is left of them is one write card 095 implements,
// which the rest follow from, charlie's flagged account, and the normaliser.

// causeMilestoneBind is the REST milestone create the issue steps start
// from. Card 095 implements it, and removes it.
const causeMilestoneBind = "the milestone the issue steps start from is created over REST, which the twin doesn't implement yet (card 095)"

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

// coreFieldsAt is a Where glob for the core fields of the issue at path
// that the reads of one issue ask for.
func coreFieldsAt(path string) string {
	fields := strings.Fields(`author.login authorAssociation body closed closedAt createdAt databaseId id
		issueType labels.* lastEditedAt state stateReason title updatedAt viewerDidAuthor`)
	for i, f := range fields {
		fields[i] = path + "." + f
	}
	return strings.Join(fields, "|")
}

func issueGraphQLDeclarations() []Declared {
	const (
		milestone = "step 7 creates the milestone with REST's issues/create-milestone, which the twin answers 501 (card 095): the lab makes the milestone, but its node ID is never bound, so step 11's createIssue (bravo's #1, in the milestone) is sent with a stand-in ID and refused. Every issue created after it has a number one lower than GitHub's (number and url), the steps on #1 have no ID (unbound), and the reads of #1 by number get #2 (charlie's)"
		flagged   = "GitHub hides the flagged ghtwin-charlie's issue from others (card 050): admin's reopenIssue of it (41) answered NOT_FOUND; the twin doesn't model a flagged account and reopens it"
		atMessage = "body.errors[0].message"
		message   = "deleteIssue's NOT_FOUND names the issue, \"Could not resolve to a node with the global id of '<node ID>'.\", which the twin gives with its own node ID; the normaliser replaces node IDs under id keys, not inside messages (backlog: normalise-ids-in-messages)"
	)
	return []Declared{
		{Cause: causeFlagged, Reason: flagged, Scenario: scIssuesGraphQL, Steps: []int{41}},
		{Cause: causeNodeMessage, Reason: message, Scenario: scIssuesGraphQL, Steps: []int{166, 167, 170}, Where: atMessage, Kind: DivValue},
		{Cause: causeMilestoneBind, Reason: milestone, Scenario: scIssuesGraphQL, Steps: []int{
			11, 12, 13, 14, 15, 16, 17, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 42, 43, 46, 47,
			50, 51, 52, 53, 54, 117, 118, 159, 160,
		}, Where: "request|body.data.*.issue.number|body.data.*.issue.url"},
		// The reads of #1: its core fields are #2's; what the twin doesn't
		// implement stays counted as that.
		{Cause: causeMilestoneBind, Reason: milestone, Scenario: scIssuesGraphQL, Steps: []int{142, 143, 144}, Where: coreFieldsAt("body.data.repository.issue")},
	}
}
