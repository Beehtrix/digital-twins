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

- [ ] The 14 REST operations, the six mutations and the fields above are implemented; their recorded steps replay and match, or each remaining divergence is declared with its cause.
- [ ] Milestone deletion and the milestone bump are modelled, and the backlog card's two declarations are gone.
- [ ] No new unexplained divergence, and `mise run verify` passes.
