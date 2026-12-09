package fidelity

import "slices"

// Card 091 implemented an issue's create, update, close, reopen and lock
// over REST: their steps in issues-rest are left out of card 050's
// scenario-wide cause and compared, and what is left of them is declared
// here.

// issueWriteSteps are issues-rest's steps card 091 answers, in both
// versions: the creates and their reads, the edits, the state changes, the
// locks, the type's set and clear, and the issue's reads by each viewer.
// The comments among them (77, 78 and the b-version's) stay card 050's, and
// so do the viewers' reads that find the issue (320 to 323, 647 to 649):
// the later sections, whose writes the twin doesn't make yet, commented on
// it, labelled it and reacted to it before.
var issueWriteSteps = slices.Concat( //nolint:gochecknoglobals // a constant list
	stepRange(12, 21), stepRange(23, 30), stepRange(32, 52), stepRange(54, 73), []int{75, 76}, stepRange(79, 90),
	[]int{259, 260, 263}, stepRange(324, 326),
	stepRange(352, 361), stepRange(363, 370), stepRange(372, 392), stepRange(394, 413), []int{415, 416}, stepRange(419, 430),
	stepRange(650, 652),
)

// stepRange is the steps from first to last.
func stepRange(first, last int) []int {
	out := make([]int, 0, last-first+1)
	for n := first; n <= last; n++ {
		out = append(out, n)
	}
	return out
}

// causeBravoRefused is GitHub refusing bravo, who has write, two writes the
// twin allows; causeCreateBump a bump GitHub made after a create the twin
// doesn't model; causeOAuthScopes404 a 404's X-Accepted-OAuth-Scopes
// differing by why it's a 404.
const (
	causeBravoRefused   = "GitHub refused bravo (write) closing admin's issue and assigning admin, for no reason the captures show"
	causeOAuthScopes404 = "GitHub's X-Accepted-OAuth-Scopes on an issue create's 404 differs for a hidden repository and a missing one"
	causeCreateBump     = "GitHub's issue opened with labels, assignees and a milestone read updated a second after its creation"
)

func issueWriteDeclarations() []Declared {
	const (
		flagged = "charlie's account is flagged, so GitHub hides its issues from everyone else: admin's read of charlie's issue is a 404 (issues-rest 020, 070, 360, 410), which the twin serves"
		bravo   = "bravo has write on the repository, yet GitHub answered bravo's close of admin's issue 404 (062, 402) and bravo's assigning admin 422 (040, 380), where the twin closes and assigns. No capture shows why (a block, a hidden rule?), and a guessed rule wasn't recorded; the issue reads after them show the assignment the twin made (backlog: issue-write-unknowns)"
		hidden  = "charlie's create in private-sandbox, a repository it can't see, sent X-Accepted-OAuth-Scopes \"\" with its 404, where a 404 for a repository that doesn't exist sent repo (030, 370), as the twin does for both (accepted_scopes.txt)"
		created = "bravo's issue, opened with labels, an assignee and a milestone, answered the create with updated_at its created_at (012, 352), and read 17 seconds later with updated_at a second after it (019, 359); one issue per version shows it, and nothing in the create says which part moved it (the labels given at creation didn't in new-repos 068), so the twin keeps the created_at (backlog: issue-write-unknowns)"
		bump    = "GitHub's milestone.updated_at moved when an issue was opened in it or added to it; the twin's milestone keeps its creation time (card 095)"
	)
	assigned := slices.Concat(stepRange(41, 45), []int{49, 76, 81, 83, 86}, stepRange(381, 385), []int{389, 416, 421, 423, 426})
	return []Declared{
		{Cause: causeFlagged, Reason: flagged, Scenario: scIssuesREST, Steps: []int{20, 70, 360, 410}},
		{Cause: causeBravoRefused, Reason: bravo, Scenario: scIssuesREST, Steps: []int{40, 62, 380, 402}},
		{Cause: causeBravoRefused, Reason: bravo, Scenario: scIssuesREST, Steps: assigned, Where: "body.assignee*"},
		{Cause: causeBravoRefused, Reason: bravo, Scenario: scIssuesREST, Steps: []int{41, 381}, Where: whereUpdated, Kind: DivOrder},
		{Cause: causeCreateBump, Reason: created, Scenario: scIssuesREST, Steps: []int{19, 359}, Where: whereUpdated, Kind: DivOrder},
		{Cause: causeOAuthScopes404, Reason: hidden, Scenario: scIssuesREST, Steps: []int{28, 368}, Where: "header x-accepted-oauth-scopes", Kind: DivValue},
		{Cause: causeMilestoneBump, Reason: bump, Scenario: scIssuesREST, Steps: issueWriteSteps, Where: "body.milestone.updated_at", Kind: DivOrder},
	}
}
