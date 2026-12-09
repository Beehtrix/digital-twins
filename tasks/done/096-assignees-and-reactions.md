# 096: Assignees and reactions

Depends on: 091, 092

Needs test org: for the writes as an App's installation (a bot as an assignee and as a reactor). The rest is recorded in both versions.

Shared files: new `internal/github/rest/service_assignee.go` and `service_reaction_write.go`, `internal/eventlog/prdomain` (the reaction and assignee checks), new `graphql/mutation_reaction.go`, `mutation_assignee.go` and `resolver_reaction.go`, `operations.txt`, `graphql/fields.txt`, `accepted_scopes.txt`, `accepted_permissions.txt`, `botWrites`, `mutationWrites`, `fieldScopes`, `WriteEffects`, a new `declarations_096_people.go`. Card 095 runs beside this one and touches labels and milestones.

## Goal

Issues and pull requests can be assigned and unassigned, who can be assigned can be checked, and reactions can be added and removed on issues and issue comments over REST and on any reactable through GraphQL, with the reaction reads GraphQL lists.

## Context

- Recorded: `issues-rest`'s "assignees" (add, remove, the assignable checks) and "reactions" (create, duplicate, invalid, delete, list, on issues and comments); `issues-graphql`'s "assignees" and "reactions"; on pull requests, `pr-bumps`' `add-assignees`, `remove-assignees`, `reactions/create-for-issue`, `create-for-issue-comment`, `delete-for-issue`, `delete-for-issue-comment` and `addReaction`.
- The causes exist: `issue_assigned`, `issue_unassigned` (card 089), `reaction_added`, `reaction_removed` ([reactions](../../docs/domain-pull-requests.md#reactions): one per actor, subject and content; 200 for an existing one, 201 for a new one, believed until the recording says).
- Card 082 served `Repository.assignableUsers` and `suggestedActors` (users with write, and the organisation's members who can read; [GraphQL organisation](../../docs/graphql-organisation.md#the-remaining-repository-fields)); it notes `prdomain`'s `checkPerson` lets anyone who can read be assigned, which is looser. Settle it from the recorded checks and use one rule for both.

## In scope

- REST, both versions: `issues/list-assignees`, `issues/check-user-can-be-assigned`, `issues/check-user-can-be-assigned-to-issue`, `issues/add-assignees`, `issues/remove-assignees` (at most 10 assignees, believed from the docs), `reactions/create-for-issue`, `reactions/create-for-issue-comment`, `reactions/delete-for-issue`, `reactions/delete-for-issue-comment`.
- GraphQL: `addAssigneesToAssignable`, `removeAssigneesFromAssignable`, `replaceActorsForAssignable`, `addReaction`, `removeReaction` (on issues, issue comments, pull requests and the review side where `prdomain` already has the reaction, so `pr-bumps`' `addReaction` replays), with their payloads; `Issue.assignees`, `Issue.assignedActors`, `Issue.suggestedActors`, `AssigneeConnection`, `AssigneeEdge`; `Issue.reactions`, `Issue.reactionGroups`, `Reaction.reactable`, `ReactionConnection.viewerHasReacted`, `ReactionGroup.subject`, `ReactionGroup.viewerHasReacted`, `ReactorConnection` and `ReactorEdge` beyond `totalCount` (the `reactionGroups` item of [graphql-pull-request-extras](../backlog/graphql-pull-request-extras.md), which card 088 pointed here).
- A reaction bumps nothing (captured); an assignment bumps the issue as recorded.
- `botWrites`, `mutationWrites`, scopes and `WriteEffects` lines; the lab drops the acts the replay now sends.
- Agreement: `writes_people_test.go`, reading each write back through the other API.

## Out of scope

- `reactions/delete-for-pull-request-comment` and review comment reactions over REST (milestone 4). The timeline's assignment events (cards 099, 100).

## Done when

- [x] The nine REST operations, the five mutations and the fields above are implemented; their recorded steps in `issues-rest`, `issues-graphql` and `pr-bumps` replay and match, or each remaining divergence is declared with its cause.
- [x] One assignable rule serves the checks, the writes and `assignableUsers`.
- [x] No new unexplained divergence, and `mise run verify` passes.

## Outcome

Done 2026-12-09, offline from `captures/`-derived recordings and the specs. Needs test org (left): the writes as an App's installation (the nine REST writes, the two pulled-forward ones and the five mutations are `unmodelled` for a bot, their permissions believed), a bot as an assignee and as a reactor (`assignedActors` with a bot, `Reaction.user` for one), what an add that names a user who can't be assigned, and isn't flagged, answers (the twin 404s, from the one capture where the user was also hidden), what a removal of the first of several assignees does to `updated_at`, whether an admin may take back another's reaction, what a locked conversation or an archived repository does to a reaction, what GitHub does with more than ten assignees, and every GraphQL read this card adds that no capture selects (`assignedActors`, `suggestedActors`, `ReactionGroup.reactors` and `viewerHasReacted`, `ReactionConnection.viewerHasReacted`, `Reaction.reactable`, `replaceActorsForAssignable(actorLogins:)`).

- **One assignable rule** (`orgdomain.CanBeAssigned`, `AssignableAtLeast`): write on the repository, or an active member of its organisation, and able to read it. The domain's `checkAssignable`, the projection's `Unassignable` and `orgproj.RepoUsers` (REST's list and checks, `assignableUsers`, `suggestedActors`, an issue's) all read it from there. The recorded checks settled the two ends (bravo, a collaborator with write, can; charlie, who reads a public repository, can't: `issues-rest` 015, 171, 172, 175) and GitHub's docs the middle, so **triage no longer counts** (the domain had it). The lists narrow it to who the viewer may see, and the capture added a case: charlie and an anonymous caller saw bravo, the one direct collaborator, and not admin and alpha, so `repoUserVisible` adds the direct collaborators for the assignable users (believed beyond that datum; it changed `assignableUsers`' answers for an outsider and an installation, and card 082's tests).
- **REST** (`service_assignee.go`, `service_reaction_write.go`): the nine operations in both versions, and **two pulled forward from milestone 4** (`reactions/create-for-pull-request-review-comment`, `delete-for-pull-request-comment`): the lab's review comment reaction shares the event type with the others, so the replay claiming `reaction_added` without them dropped the act and shifted every later sequence number (the replay failed on a dismissed review's ID); they share the handlers. Answers as recorded: the add's 201 and the removal's 200 are the issue **without `closed_by`, `issue_field_values`, `status` and `type`** and with `assignee` in both versions; new assignees go on in user ID order; an unassignable user makes the add a 404 with an empty `X-Accepted-OAuth-Scopes`; a reaction create is 201, or 200 with the first for the same one, a bad content is GitHub's schema 422 (`reactionBodyRule`), a delete of another's reaction 403 and of a gone one 404.
- **GraphQL** (`mutation_assignee.go`, `mutation_reaction.go`, `resolver_assignee.go`, `resolver_reaction.go`): the five mutations; `Issue.assignees`, `assignedActors`, `suggestedActors`, `reactions`, `reactionGroups`; `Reaction.reactable`, `ReactionConnection.viewerHasReacted`, `ReactionGroup.subject`, `viewerHasReacted` and `reactors` (edges, nodes, `reactedAt`); `addReaction` and `removeReaction` reach issues, pull requests, issue comments, reviews and review comments through one `reactTargetOfNode`. A reaction group now holds its subject (the model it hangs off), which its `reactors` resolver reads its target from. Found by the replay: the variable error for a bad enum names the field inside an input (`... invalid value for content (Expected ...)`, graphql-ruby's wording, now in `invalidValueMessage`; card 092's believed tests for nested paths changed), and GitHub lists `ReactionContent` in its own order, not the schema's alphabetical one (`runtimeEnumOrder`).
- **`updated_at`.** An assignment bumps only when it leaves one assignee, a removal when it leaves none (captured: adding two, taking the first off and taking the last off in both versions of `issues-rest`; one assignee added and removed in `pr-bumps`; the rule about the count is believed, "the first assignee changed" fits as well). The bump table, the prproj oracle, `bump_test.go` and both docs changed. Reactions bump nothing (as before).
- **Fidelity.** `WriteEffects` has the eleven REST writes and five mutations, so the lab no longer tells the assignee and reaction acts the replay sends. Milestone 2, before and after (`go run ./cmd/fidelity report`):

  ```text
  before  REST operations   65 in scope: 41 implemented
          GraphQL           563 fields in scope, 233 implemented; 38 mutations, 26 implemented
          values            86592 compared: 47720 matched, 739 not implemented, 37660 fixable, 473 nothing to fix, 0 unexplained
          writes            22770 compared: 17208 matched (75.6%)
  after   REST operations   65 in scope: 50 implemented
          GraphQL           563 fields in scope, 268 implemented; 38 mutations, 31 implemented
          values            86477 compared: 49759 matched, 264 not implemented, 35965 fixable, 489 nothing to fix, 0 unexplained
          writes            22652 compared: 18696 matched (82.5%)
  ```

  Total 85.3% (4658 steps, 535698 values, 78676 diverged, 0 unexplained); milestone 4's REST count went from 13 to 15 with the pulled-forward writes. Card 095's `causeM2` for step 130's assignee filter is gone (the lab's #4 is assigned by step 87's replay now). New declarations (`declarations_096_people.go`):
  - `causeHiddenReactions` (nothing to fix): GitHub left the reactions of charlie (flagged) and admin (which looks flagged too) out of every list and count, admin's own read included (192 to 196, 203, 204, 532 to 535, 542; issues-graphql 93, 96).
  - `causeHiddenAssignee`: GitHub hid admin's assignment of issue #1 from bravo and charlie (issues-graphql 143, 144).
  - `causeStampSkew`: bravo's comment on issue 7 was created a second before its response's Date and the issue's `updated_at` landed at the Date, so the replay ties them where GitHub's differ (532 and what repeats it).
  - `causeBravoRefused` (card 091's) extended to bravo's check of admin against an issue (174, 514) and the assignee state of two reads (192, 532); `causeHiddenAccounts` (card 094's) to the comment counts on the assignee writes' answers; `causeNodeMessage` to the node ID in 088's message and in 095's echoed variable value.

- **Agreement.** New entities "assignable users" (REST list against `Repository.assignableUsers`, every viewer), "issue assignees" and "issue reactions" (`people_entities.go`, shard `issues`); the plain issue columns now compare the reaction rollup; `Repository.assignableUsers` left `gqlUnmatched`, and the two checks of one user joined `restUnmatched`. `writes_people_test.go` sends every write and mutation (the review comment's too) and compares what each did through both APIs. REST, GraphQL, domain and projection tests: `assignee_test.go`, `reaction_write_test.go`, `people_test.go`, the assignable rule's cases in `issue_lifecycle_test.go`, `ViewerReacted` in the hidden-everywhere test, the oracle.
- **For later cards.** Card 099's and 100's `assigned` and `unassigned` events read `issue_assignees.seq`, and the reaction events the reactions' sequences. Card 101's `viewerCanAssign` and `viewerCanReact` can use `CanBeAssigned` and the comment rule (write only when locked, none when archived, believed). `PullRequest.assignedActors` and `suggestedActors` (milestone 4) are the issue's resolvers on another model. No later card is made wrong. The `reactionGroups` item of the backlog's `graphql-pull-request-extras` is done here (`reactors`, `viewerHasReacted`, `subject`); `ReactionGroup.users` (deprecated) still isn't served. The backlog has no new idea.
- **Mutants** (`mise run mutants`): 34 of the exhaustive matrix: "The gate passes" (`check` kills every mutant `verify` kills); `scripts/mutants/scores.txt` is updated, and `gql-reactions-total-page`'s text follows the resolver's new `ViewerHasReacted` field.
