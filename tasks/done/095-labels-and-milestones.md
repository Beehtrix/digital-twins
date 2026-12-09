# 095: Labels and milestones, on a repository and on an issue

Depends on: 091, 092

Needs test org: for the writes as an App's installation. The rest is recorded in both versions.

Shared files: a new `internal/github/rest/service_label_write.go` (and `service_label.go`), `internal/eventlog/prdomain/events_meta.go`, `internal/projection/prproj/labels.go` (and a new schema file for deleted milestones), new `graphql/mutation_label.go` and `resolver_milestone.go`, `operations.txt`, `graphql/fields.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, `botWrites`, `mutationWrites`, `fieldScopes`, `WriteEffects`, a new `declarations_095_labels.go`. Card 096 runs beside this one and touches assignees and reactions.

## Goal

A repository's labels and milestones can be created, changed and deleted, an issue's labels added, set, removed and cleared, over REST and GraphQL, on plain issues and pull requests, with the milestone's counts and the label and milestone reads GraphQL lists.

## Context

- Recorded: `issues-rest`'s "setup: labels and milestones", "issue labels" (add, set, remove, remove all), "repository labels" (create, duplicate, get, rename, list, delete), "milestones" (create, edit, close, delete, and what deleting does to an issue); `issues-graphql`'s "labels"; on pull requests, `pr-bumps`' label and milestone writes and `new-repos`' `create-label` and `delete-label`.
- The causes exist: `label_created`, `label_changed`, `label_deleted`, `milestone_created`, `milestone_changed`, and the facet's `issue_labeled` and `issue_milestoned` (card 089). [Labels and milestones](../../docs/domain-pull-requests.md#labels-and-milestones).
- Folded in here from the backlog (card 088 deleted it): `milestone-deletion-bumps`. GitHub deletes a milestone and the twin can't (`issues`' `milestone=1` is a 200, not GitHub's 422, declared "milestone deletion is not modelled"), and milestoning a pull request moves the milestone's own `updated_at` (declared in `pr-bumps`).

## In scope

- REST, both versions: `issues/create-label`, `issues/update-label` (rename, recolour, `new_name`), `issues/delete-label`, `issues/list-labels-on-issue`, `issues/add-labels`, `issues/set-labels`, `issues/remove-label`, `issues/remove-all-labels`, `issues/list-labels-for-milestone`, `issues/list-milestones` (`state`, `sort`, `direction`), `issues/get-milestone`, `issues/create-milestone`, `issues/update-milestone`, `issues/delete-milestone`. Bodies, 201 `Location`, 404 for a missing label, the 422 for a duplicate name, as recorded.
- GraphQL: `createLabel`, `updateLabel`, `deleteLabel`, `addLabelsToLabelable`, `removeLabelsFromLabelable`, `clearLabelsFromLabelable`, with their payloads; `Repository.label`, `Repository.milestone`, `Repository.milestones` (`states`, `orderBy`, `query`), `MilestoneConnection`, `MilestoneEdge`; `Label.repository`; `Milestone.closedIssueCount`, `openIssueCount`, `progressPercentage`, `descriptionHTML`, `repository`, `viewerCanClose`, `viewerCanReopen`.
- New cause `milestone_deleted` (a tombstone and a purge, as `label_deleted` does), and the milestone's `updated_at` moved by milestoning (whether demilestoning, closing or merging a pull request in it does the same is open: check `issues-rest`'s milestone steps); remove both declarations (`causeMilestones` in `declarations.go`, the milestone line in `declarations_033_repos.go`). Counts include pull requests (REST, believed; check the recording).
- `botWrites`, `mutationWrites`, scopes and `WriteEffects` lines; the lab drops the label and milestone acts the replay now sends.
- Agreement: labels and milestones as entities compared both ways; `writes_label_test.go`.

## Out of scope

- Label search (card 098). The timeline's label and milestone events (cards 099, 100).

## Done when

- [x] The 14 REST operations, the six mutations and the fields above are implemented; their recorded steps replay and match, or each remaining divergence is declared with its cause.
- [x] Milestone deletion and the milestone bump are modelled, and the backlog card's two declarations are gone.
- [x] No new unexplained divergence, and `mise run verify` passes.

## Outcome

Done 2026-12-09, offline from `captures/`-derived recordings and the specs. Needs test org (left): the writes as an App's installation (all ten REST writes and six mutations are `unmodelled` for a bot, with their permissions believed); what `POST /labels` makes without a colour (not implemented); what GitHub stores for a milestone's `due_on` and in whose zone (one datum, below); whether closing an issue or merging a pull request in a milestone moves the milestone's `updated_at`; an issue read after its milestone was deleted (the bump is believed); a label of another repository on `addLabelsToLabelable`; GraphQL's answer for a colour that isn't hex; `Repository.label(name:)` and `milestone(number:)` for a missing one (NOT_FOUND, believed); `Milestone.descriptionHTML`, `viewerCanClose` and the counts over GraphQL (believed); the order of an issue's own labels and of a milestone's labels (no capture tells name from creation order); the label and milestone writes as a read-only member and an outside collaborator on a private repository.

- **Model** (`prdomain/events_repo.go`, docs/domain-issues.md#labels-and-milestones). New event `milestone_deleted {repo, number}` (triage). A milestone's number comes from a counter that only rises (`repoState.nextMilestone`; the projection's `gone_milestones` keeps the numbers of deleted ones, as `gone_issues` does), captured: the second version's milestones in issues-rest are 3 and 4 after the first deleted 2, where the old `len+1` and `MAX+1` both gave 2. A milestone title is unique (`ErrExists`, captured as 422 `already_exists`), a label description is at most 100 characters (believed, GitHub's docs). Deleting a milestone takes it off every issue in it. Projection: `milestones.deleted`, set by `milestone_deleted` and purged by a new `deleted_milestones` system after the `updated_at` system has bumped the issues that were in it (believed: GitHub's timeline gives each a demilestoned event), as `label_deleted` does. **The milestone's own `updated_at` now moves** when an issue is opened in it, put in it, or taken out of it (captured: issues-rest 012, 042, 044; pr-bumps 069), done in the apply (`setMilestone`) because by the updated_at system the milestone an issue left is forgotten. The prproj oracles (`TestUpdatedAtFollowsTheDoc`, `TestChildUpdatedAtFollowsTheDoc`) and the story (`deletedMilestone`) cover it.
- **REST** (`service_label_write.go`, `service_milestone.go`, `service_label.go`, `read_milestone.go`): the 14 operations in both versions. `issues/add-labels` and `set-labels` take their body in several shapes (an object, the list, one name), which ogen can't tell apart, so `gen` cuts their schema to any JSON (`anyBodies`, `jx.Raw`) and the handler reads it. Fixes the recordings forced: `GET /labels` is ordered **by name**, not creation (the old order was believed; issues-rest 160 and 161 interleave the defaults with the repository's own); an anonymous GET of an issue's labels is GitHub's 422 "Could not resolve to a node with the global id of 'I_...'" (captured, both versions); the label list answers of add, set and remove carry an ETag and `Cache-Control` as a create's do; `Last-Modified` on a label and a milestone read; a milestone list sorted by `due_on` with the undated first and ties by number (the whole key reversed when descending); a bad `due_on` is 422 "Invalid request.\n\nbogus is not a valid date-time." (`badBody`). **A milestone create stores the day its `due_on` falls on at UTC-8** (`2027-01-31T00:00:00Z` became `2027-01-30T00:00:00Z` in both versions, an update's date was kept): one datum, so believed and in the open questions. A create with no colour, `archived`, and a state or sort outside the documented ones answer not implemented.
- **GraphQL** (`mutation_label.go`, `resolver_milestone.go`): the six mutations, `Repository.label`, `milestone`, `milestones` (`states`, `orderBy`; `query` not implemented), `MilestoneConnection`, `MilestoneEdge`, `Label.repository`, and the milestone's counts, `progressPercentage`, `descriptionHTML`, `repository`, `viewerCanClose` and `viewerCanReopen`. Found by the replay: GitHub writes a Float that is a whole number with a `.0` (`0.0`), so `Float` is bound to `scalar.Float` (`internal/github/graphql/scalar`), which regenerated the exec and model packages. A label mutation by someone without triage is FORBIDDEN even when it would change nothing (captured: charlie, 080).
- **Fixes to cards 092 and 094 that removing `causeMilestoneBind` exposed** (the bind hid the steps for two cards): a blank `addComment` is UNPROCESSABLE "Body cannot be blank" with a null payload (captured: issues-graphql 059; it was not implemented); `render.Plain` allows a hyphen between two letters ("non-member", captured: 057, whose comment answered `bodyText` not implemented and so bound no ID for 062, 063 and 070); `coreFieldsAt` went.
- **Fidelity.** `WriteEffects` has the ten REST writes and six mutations, so the lab no longer tells those acts, and the lab tells the one it couldn't: pr-bumps' cleanup deletion of milestone #1 (03:54:13), so `issues` 31's `milestone=1` is GitHub's 422. `causeMilestones`, `causeMilestoneBump` (two declarations) and `causeMilestoneBind` (four) are gone, and card 050's blanket no longer covers the label and milestone requests of issues-rest (`labelRequests`) or issues-graphql's 73 to 83 and 153. Milestone 2, before and after (`go run ./cmd/fidelity report`):

  ```text
  before  REST operations   65 in scope: 27 implemented
          GraphQL           563 fields in scope, 205 implemented; 38 mutations, 20 implemented
          values            86722 compared: 44221 matched, 507 not implemented, 41639 fixable, 355 nothing to fix, 0 unexplained
  after   REST operations   65 in scope: 41 implemented
          GraphQL           563 fields in scope, 233 implemented; 38 mutations, 26 implemented
          values            86592 compared: 47720 matched, 739 not implemented, 37660 fixable, 473 nothing to fix, 0 unexplained
  ```

  Total 84.9% (4658 steps, 535843 values, 81148 diverged, 0 unexplained); milestone 2's writes 17208 of 22770 matched (75.6%, from 66.0%). New declarations (`declarations_095_labels.go`):
  - `causeMilestoneLeftLate`: the milestone an issue left was bumped by GitHub a second after the issue's own bump (issues-rest 042, read at 267, 270 and the second version's), where the demilestoning (044) was at the event's second: sub-second timing, so the twin ties them.
  - `causeNodeMessage` (existing) for 144 and 484 (the anonymous 422 names the issue's node) and issues-graphql 69 and 83.
  - `causeFlagged` (existing, extended) for the steps where GitHub hid charlie's issue and comment from admin: 39, 40, 62, 63, and the lists 122 to 137 that left charlie's #2 out (each item after it another issue's).
  - `causePrunedWrite`: the replay reformats a write's query when it leaves out fields the twin doesn't implement, so an error's line and column (30, 33) are the reformatted query's. A replay artefact, not a twin difference.
  - `causeTransferLag`: step 165, where GitHub still resolved a transferred issue's old number (`{number: 4}`) two seconds after the transfer; card 092 believed it a transfer under way and the twin answers NOT_FOUND at once. Whether it lasts isn't recorded.
  - `causeM2` (existing) for step 130's assignee filter, which needs card 096's assignees.

- **Agreement.** Entities "repository milestones" (three variants), "milestone" and "labels of an issue, listed" (`milestone_entities.go`; shard `issues`); the repository label entities now read GraphQL `labels` ordered by `NAME`; `cast.milestones`. `issues/list-labels-for-milestone` is in `restUnmatched` and `Repository.label` in `gqlUnmatched`. `writes_label_test.go` sends every write and mutation and compares what each did through both APIs; `bump_test.go` has a `milestone_deleted` case. REST, GraphQL, domain and projection tests: `label_write_test.go`, `labels_test.go`, `milestone_test.go`, the oracles.
- **For later cards.** Card 096's assignee writes remove `causeM2` from step 130; card 098's label search can read `labels`; cards 099 and 100's label and milestone events can read `issue_labels.seq` and a milestone's deletion in `gone_milestones.at`. No later card is made wrong. The backlog has no new idea.
- **Mutants** (`mise run mutants`, 34 of the exhaustive matrix): "The gate passes" (`check` kills every mutant `verify` kills); `scripts/mutants/scores.txt` is updated.
