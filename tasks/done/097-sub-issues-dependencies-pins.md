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

- [x] The nine REST operations, the seven mutations and the fields above are implemented; their recorded steps replay and match, or each remaining divergence is declared with its cause.
- [x] No new unexplained divergence, and `mise run verify` passes.

## Outcome

Done 2026-12-10, offline from `captures/`-derived recordings and the specs. Needs test org (left): `issues/list-dependencies-blocking` in `2026-03-10` (the one operation with no recorded call in both versions, so milestone 2's MET waits on it: record it as `admin` or `bravo`, with a non-anonymous reader too); every other read and write of this card with a viewer the captures don't have: what a signed-in reader without write (charlie, dana) sees in the three lists (only an anonymous caller's empty lists were recorded), who may add a sub-issue or a dependency (triage is believed; only charlie's 404 was recorded) and who may pin (write, believed), what GitHub answers a cycle, the limits (100 sub-issues, 8 levels, 50 dependencies each way, 3 pins), another owner's issue, a pull request, a `sub_issue_id` that finds nothing, a reprioritize with neither or both anchors, GraphQL's removal of what isn't a sub-issue, a pin of a pinned issue, an unpin of one that isn't and a fourth pin; the order of a dependency list with more than one item (newest first is GraphQL's default, believed for REST), how `percent_completed` rounds a third, what a transfer does to links and pins (the twin drops them), `Repository.pinnedIssues` and `PinnedIssue` (no capture selects them; the node ID's prefix is believed), `issueDependenciesSummary` over GraphQL, `after_id`, `replace_parent` and a sub-issue in another repository over REST, and the writes as an App's installation (all seven `unmodelled` for a bot, their permissions believed).

- **Model.** Seven causes in `prdomain/events_issue_links.go` (`sub_issue_added` with `replace_parent`, `sub_issue_removed`, `sub_issue_reprioritized` with `before` or `after`, `blocked_by_added`, `blocked_by_removed`, `issue_pinned`, `issue_unpinned`). The domain keeps links as pointers between issues (parent, sub-issues in order, blockers, blocked) and pins per repository; a deleted or transferred issue and a deleted repository leave them (`unlink`, `prune`). Triage on the parent (links), write (pins), one owner, plain issues only, 100 sub-issues, 8 levels, 50 each way, 3 pins and no cycles are **believed** from GitHub's docs, except the captured refusals (a duplicate, a second parent, an issue under itself, a dependency twice, charlie refused). Projection: `sub_issues`, `issue_blocks` and `pinned_issues` (`schema_issue_links.go`, `apply_issue_links.go`, `read_issue_links.go`), each row cascading with either issue, and a transfer deleting the issue's links. **None of the seven bumps `updated_at`** (captured for the five links: the parent, the sub-issues and the blocked issue read the same value after, `issues-rest` 222 to 244; pins believed); `linkBumpRules`. Recorded in [domain-issues](../../docs/domain-issues.md#sub-issues-dependencies-and-pins).
- **REST** (`service_sub_issue.go`): the nine operations in both versions. Captured quirks, all kept: every answer is the issue as `GET` gives it **without `closed_by` and with its `repository`**; adding is 201 with the issue's URL as `Location`; **removing a sub-issue answers the parent as it was before the removal** (its summary still counts the one taken out) while removing a dependency answers the issue after, 200 also when it wasn't blocking; a list of sub-issues has `parent_issue_url` and a list of dependencies doesn't; **an anonymous caller's lists are empty** whatever the issue has; the removals' 200s carry an `ETag` and `Cache-Control` as a write's (`linkRemoveOp`). The summaries replace card 089's constants (`sub_issues_summary`: total, completed (closed), percent; `issue_dependencies_summary`: open blockers and open blocked issues, and the totals of both).
- **GraphQL** (`mutation_issue_links.go`, `resolver_issue_links.go`): the seven mutations with their payloads read after the change, and `Issue.parent`, `subIssues`, `subIssuesSummary`, `blockedBy`, `blocking` (with `orderBy`), `issueDependenciesSummary`, `isPinned`, `Repository.pinnedIssues` and `PinnedIssue`, by position. A duplicate sub-issue and a dependency twice are VALIDATION errors beside a null payload (a new type, `validation`). The whole GraphQL step list (100 to 112, and the issue reads that select the new fields) matches.
- **Fidelity.** `WriteEffects` has the twelve operations; the lab told none of them, so no act moved. Milestone 2, before and after (`go run ./cmd/fidelity report`):

  ```text
  before  REST operations   65 in scope: 50 implemented
          GraphQL           563 fields in scope, 268 implemented; 38 mutations, 31 implemented
          values            86477 compared: 49759 matched, 264 not implemented, 35965 fixable, 489 nothing to fix, 0 unexplained
          writes            22652 compared: 18696 matched (82.5%)
  after   REST operations   65 in scope: 59 implemented
          GraphQL           563 fields in scope, 314 implemented; 38 mutations, 38 implemented
          values            86323 compared: 54849 matched, 139 not implemented, 30810 fixable, 525 nothing to fix, 0 unexplained
          writes            22548 compared: 21716 matched (96.3%)
  ```

  Total 86.3% (4658 steps, 535544 values, 73432 diverged, 0 unexplained). The sub-issue and dependency steps (`issues-rest` 222 to 244 and 558 to 578, `issues-graphql` 100 to 112) are carved out of card 050's `causeM2` (`linkRESTSteps`, `linkGraphQLSteps`, `linkRequests`), and what is left of them is declared in `declarations_097_links.go`, each to an existing cause but one:
  - `causeBravoRefused` (card 091's) for the issue the answers carry: bravo's refused assignment of admin left the twin's issue #1 and #7 with admin as the assignee, and bravo's refused close of admin's issue left the twin's sub-issue #6 and #12 closed, so a parent's `completed` and `percent_completed`, and a sub-issue's state, close time, reason, planning status and update time differ;
  - `causeHiddenAccounts` (card 094's) for issue #3's and #9's comments count, and `causeHiddenReactions` (card 096's) for the rocket of admin on issue #1;
  - `causeListHidden` (card 093's) for the `repository.open_issues` and `open_issues_count` these answers now carry, and `causeStorageSize` for `repository.size`;
  - **new `causeRepoUpdated`**: GitHub moved the lab repository's `updated_at` once, to 15:25:15, between the second version's writes (first seen at step 569, the remove-sub-issue answer, and on every later read that carries the repository), though no write of the capture bumps it and the same sequence in the first version, 222 to 236, left it. No cause is known; it is one step, so the declaration names the step and the later reads are repeats (`issue-write-unknowns` in the backlog is the nearest idea; nothing new was added).

- **Agreement.** New entities "issue sub-issues", "issue blocked by" and "issue blocking" (`link_entities.go`, shard `issues`), the plain issue columns now compare both summaries, and a sub-issue's `parent` is a column (REST's `parent_issue_url` against `parent.number`). REST's anonymous lists are empty where the stand-in non-member's aren't, a declared difference (`anonymousListsEmpty`, optional: the base world links nothing). `issues/get-parent` and `Repository.pinnedIssues` (and `Issue.isPinned`) are in `restUnmatched` and `gqlUnmatched`; `writes_issue_links_test.go` sends the five writes and seven mutations, compares each link through both APIs for five viewers, compares the parent both ways and checks the pinned issues as every viewer. `bump_test.go` has the seven bump rules (`issueLinkCases`). Tests: domain (`issue_links_test.go`), projection (`read_issue_links_test.go`, the story's `linkedIssues`), REST (`sub_issue_test.go`), GraphQL (`issue_links_test.go`), and the story builder (`internal/story/issue_links.go`).
- **For later cards.** Card 099's and 100's `sub_issue_added`, `sub_issue_removed`, `parent_issue_added`, `parent_issue_removed`, `blocked_by_added`, `blocked_by_removed`, `blocking_added`, `blocking_removed`, `pinned` and `unpinned` events read `sub_issues.seq`, `issue_blocks.seq` and `pinned_issues.id` (each the sequence of its event), and a transfer deletes the rows the events would read, so the timeline of a transferred issue loses them (believed). Card 101's tracked issues and `viewerCanSetFields`-like flags don't touch these. No later card is made wrong.
- **Mutants.** `mise run mutants` over the 34 of the exhaustive matrix: "The gate passes" (`check` kills every mutant `verify` kills). The new entities, the summary columns and the declared anonymous-list difference changed what the suite selects, so `scripts/mutants/scores.txt` is updated (three lines).
