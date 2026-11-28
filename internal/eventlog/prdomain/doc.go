// Package prdomain is the pull request domain of the event log (card 017):
// the causes of docs/domain-pull-requests.md and the rules that decide whether
// one is allowed now. It follows the organisation domain's pattern
// (internal/eventlog/orgdomain) and takes it as a dependency, to ask whether
// an actor exists, what they may do on a repository and whether the
// repository is archived.
//
// Events record causes: a comment posted, a review submitted, commits pushed.
// Derived fields (updatedAt, counts, reviewDecision, mergeable, outdated
// threads, changed files) are the projection's. The index kept here only
// answers "is this cause allowed now": which pull requests, comments,
// reviews and threads exist, who wrote them, and the commits and branches the
// pull requests are made of, held in a gitmodel.Store per repository so a
// push, a merge base and a merge are the same code the projection runs.
//
// # Identifiers
//
// Events refer to repositories by "owner/name", pull requests by their number
// and branches by name, as fixtures are written by people. Comments, reviews,
// threads and reactions have no natural key, so they are referred to by
// database ID: the sequence of the event that created them, or ids.Child of
// it for the second and later comments of one review. A thread's ID is its
// first comment's. The builder returns these IDs as it appends.
//
// # Who may act
//
// Every event's actor must exist and be able to see the repository (a hidden
// repository is "unknown", as on GitHub), and the table in
// docs/domain-pull-requests.md says what else each cause needs: write to push
// or merge, triage for labels, the author or write to close, and so on. An
// archived repository is read-only. Rules the doc marks as believed are
// labelled "believed:" here.
package prdomain
