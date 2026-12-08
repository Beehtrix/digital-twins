# 097: Sub-issues, dependencies and pinned issues

Depends on: 091, 092

Needs test org: to record `issues/list-dependencies-blocking` in `2026-03-10` (card 050's anonymous budget ran out; ask as `admin` or `bravo`). That is the only milestone 2 operation without a recorded call in both versions, so MET waits on it.

Shared files: a new `internal/eventlog/prdomain/events_issue_links.go`, a new `internal/projection/prproj/schema_issue_links.go` and `read_issue_links.go`, a new `internal/github/rest/service_sub_issue.go`, new `graphql/mutation_issue_links.go` and `resolver_issue_links.go`, `rep_pr.go` (the two summaries), `operations.txt`, `graphql/fields.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, `botWrites`, `mutationWrites`, `fieldScopes`, `WriteEffects`, a new `declarations_097_links.go`. Card 098 runs beside this one and touches search.

## Goal

An issue can have sub-issues (added, removed, reprioritised), be blocked by other issues, and be pinned to its repository, over REST and GraphQL, with the summaries both APIs show.

## Context

- Recorded: `issues-rest`'s "sub-issues and dependencies" (6,099 values diverged, the second largest section after the timeline), `issues-graphql`'s "sub-issues, blocked-by, pinned issues".
- GitHub's documented rules (believed until the recordings say): a sub-issue has one parent; up to 100 sub-issues per parent and 8 levels; a sub-issue may be in another repository of the same owner; `replace_parent` moves it; `after_id`/`before_id` reprioritise. Dependencies are "blocked by" links, listed both ways; up to 50 each way. A repository pins up to 3 issues (believed).

## In scope

- New causes in `prdomain`: `sub_issue_added`, `sub_issue_removed`, `sub_issue_reprioritized`, `blocked_by_added`, `blocked_by_removed`, `issue_pinned`, `issue_unpinned`, with their checks (write on the parent, believed; cycles refused) and refusals as recorded.
- REST, both versions: `issues/add-sub-issue`, `issues/remove-sub-issue`, `issues/reprioritize-sub-issue`, `issues/list-sub-issues`, `issues/get-parent`, `issues/add-blocked-by-dependency`, `issues/remove-dependency-blocked-by`, `issues/list-dependencies-blocked-by`, `issues/list-dependencies-blocking`. The issue body's `sub_issues_summary` (`total`, `completed`, `percent_completed`) and `issue_dependencies_summary` (`blocked_by`, `blocking`, `total_blocked_by`, `total_blocking`), replacing card 089's constants.
- GraphQL: `addSubIssue`, `removeSubIssue`, `reprioritizeSubIssue`, `addBlockedBy`, `removeBlockedBy`, `pinIssue`, `unpinIssue` with their payloads; `Issue.parent`, `subIssues`, `subIssuesSummary`, `blockedBy`, `blocking`, `issueDependenciesSummary`, `isPinned`; `SubIssuesSummary`, `IssueDependenciesSummary`; `Repository.pinnedIssues`, `PinnedIssue`, `PinnedIssueConnection`, `PinnedIssueEdge`.
- `updated_at` bumps of parent and child as recorded.
- `botWrites`, `mutationWrites`, scopes and `WriteEffects` lines; agreement (`writes_issue_links_test.go`) comparing the links and summaries both ways.

## Out of scope

- The timeline's sub-issue, parent, blocking, blocked-by and pin events (cards 099, 100). `relates_to` (later) and tracked issues (card 101).

## Done when

- [ ] The nine REST operations, the seven mutations and the fields above are implemented; their recorded steps replay and match, or each remaining divergence is declared with its cause.
- [ ] No new unexplained divergence, and `mise run verify` passes.
