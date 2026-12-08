# 078: Blocks

Depends on: 072

Needs test org: to record a block and its effects (`org-writes.sh` deliberately left blocks out: blocking a persona would break later captures, so run it last and unblock at once). Only the reads are recorded, all empty.

## Goal

An organisation or a user can block a user, and the twin models what a block does to the blocked user's access, over the 8 REST operations.

## Context

- Recorded in `org-users`, both versions: `orgs/list-blocked-users`, `orgs/check-blocked-user`, `users/list-blocked-by-authenticated-user`, `users/check-blocked` (empty lists and 404s; `orgs/list-blocked-users` needs an owner). Unrecorded: `orgs/block-user`, `orgs/unblock-user`, `users/block`, `users/unblock`.
- [Raw captures](../../docs/raw-captures.md#card-049-progress): blocks were deliberately not run.
- GitHub's documented effects of an organisation block (believed): the blocked user is removed from the organisation and its teams, loses collaborator access to its repositories, can't be invited, star, watch, fork, comment or open issues and pull requests there. A user block is narrower: the blocked user can't follow, invite or collaborate with the blocker. Blocking a member of the organisation is refused (422).

## In scope

- Events `user_blocked` and `user_unblocked`, the blocker an organisation or a user, each recording its actor (an owner for an organisation).
- The four reads and four writes, with error shapes from the docs, and `WriteEffects` lines.
- The effects as derived state or as refusals in the handlers that exist by then (collaborator and organisation invitations, follows, stars, watches); each write card after this one checks blocks. Effects on milestones 2 and 4's writes (comments, issues, pull requests) are listed in [domain](../../docs/domain.md) for those milestones to apply.
- GraphQL has no block fields in milestone 1's list; check, and gate any that appear.

## Out of scope

- Interaction limits and temporary blocks' expiry beyond what `block-user` takes (none on REST).

## Done when

- [x] The eight operations are implemented (the four reads matching `org-users`), with the effects tested in the twin.
- [x] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.

## Outcome

Done 2026-12-08, offline from `captures/` and the specs. No block was ever captured (only `org-users`' empty lists and 404s), so every write, refusal and effect is believed, labelled `believed` in the code, and listed below for a machine with the test org.

- **Model** (`internal/eventlog/orgdomain/events_block.go`). `user_blocked` and `user_unblocked`, each `{blocker, user}`. The blocker is an organisation, whose actor must be an active owner, or a user, who must be the actor. The rules:
  - Refused: the blocked account isn't a user (`ErrReference`); the user is themselves or an active member of the organisation, owners included (`ErrInvalid`); the user is already blocked (`ErrExists`). An unblock of a user who isn't blocked is `ErrReference`.
  - What a block does is applied with the event, by both the domain index and the projection (`apply_block.go`):
    - an organisation's block removes the user's direct grants and pending repository invitations on its repositories, and cancels their pending invitation to join;
    - a user's block removes the blocked user's grants and invitations on the blocker's own repositories, and the blocker's invitations to the blocked user's.
  - Unblocking restores nothing. Neither event bumps `updated_at`.
  - Later refusals, so the block holds (`ErrInvalid` wrapped with the new `orgdomain.ErrBlocked`):
    - `member_invited` and `invitation_accepted`, when the organisation or any active owner has blocked the invitee;
    - `collaborator_added` and `collaborator_invited`, when the repository's owner has blocked the user, or the actor and the user have blocked each other.
  - `Domain.Blocked(blocker, login)` is exported for later domains. The edits to existing events are one line each in the `check` functions, so they should conflict little with cards 075 and 076.
- **Projection.** A `blocks` table (`schema_block.go`) and `Reader.Blocked` and `IsBlocked` (`read_block.go`). The story in `orgproj_test.go` gains blocks, so `TestPermissionsAgreeWithOrgdomain` and the rebuild test cover the effects.
- **REST, both versions** (`service_blocks.go`; see [REST organisation: blocks](../../docs/rest-organisation.md#blocks)). The eight operations:
  - Organisation reads are for owners only: anyone else gets a 404 (captured), and an anonymous caller a 401 (believed).
  - `/user/blocks*` needs the `user` scope; without it the answer is a 404 (captured).
  - A write's refusals are mapped through `service.command`'s `refusals`. Believed: "Organization members cannot be blocked", "Blocked user has already been blocked", "You can't block yourself", and a 404 for an unblock of a user who isn't blocked. A token's scope uses `x.requireScope` (`admin:org` for organisation writes, believed).
  - `accepted_scopes.txt` has the eight lines: the reads' values are captured, the writes' believed.
- **One extension to 072's pattern.** The two lists' generated operations return `[]SimpleUser` with no headers, because GitHub's description declares no `Link` for them. They still take `page` and `per_page`. So `exchange.pageLink` holds a page's `Link`, and `finish` sends it. This is two lines in `problem.go` and `conditional.go`, and is believed: GitHub sends `Link` on its other lists.
- **GraphQL.** Checked: milestone 1 has no block fields. `UserBlockedEvent` is an issue timeline item in milestone 2's scope, and `Org(Un)BlockUserAuditEntry` is Enterprise. All of them are already gated.
- **Effects for later cards** are listed in [domain: blocks](../../docs/domain.md#blocks):
  - follows (068 and 079) and `User.viewerCanFollow`;
  - stars and watches (069);
  - milestone 2's and 4's issues, comments, reactions, assignments and pull requests.
- **Replay and agreement.**
  - `WriteEffects` gains the four writes. No scenario records one, and no lab act tells a block.
  - `TestBlocksReadBackAcrossAPIs` blocks through REST and checks that both APIs stop showing what the grants showed.
  - `restUnmatched` gains the eight operations. The bump test gains the two events, and `orgSafe` (constants) lists them.
  - Selection, sampling and skips are unchanged: the card adds `restUnmatched` entries and an agreement test, and changes no scenario, sampler or skip (also after rebasing). Mutants: run by the orchestrator after merge.
- **Tests.** `TestBlockRules` (domain) and, in `internal/github/rest`, `TestOrgBlocks`, `TestOrgBlockRefusals` and `TestUserBlocks`. The REST tests use `twintest.WantAppended` and `WantNothingAppended`.
- **Recording tool.** `org-writes.sh` gains `block_pass`, run last in each version's pass and undone by the EXIT trap. It records:
  - the organisation's refusals (a member, a non-owner, an unknown user, an anonymous caller);
  - bravo blocking and unblocking charlie (this needs bravo's token refreshed with `user`);
  - the organisation blocking `BLOCK_TARGET`, only when that is set to a throwaway non-member such as the delta persona. Charlie is never blocked by the organisation, because that would cancel his invitation.
- **Believed, to confirm with the test org** by running `org-writes.sh`'s block chapter:
  - every write's status and body;
  - each 422's wording, and whether a repeated block is a 422 or an idempotent 204;
  - the 204 of a check and the list's order and `Link`;
  - the writes' scopes and answers without them, and an anonymous caller on the organisation's reads;
  - what a block does to grants and invitations, and that unblocking restores nothing;
  - that blocking a pending invitee is allowed and cancels the invitation;
  - that an owner's personal block keeps the user out of the organisation.
- **Fidelity.** Milestone 1, before (after 067 and 072), then after:
  - REST: 43 of 139 implemented before, 51 after;
  - GraphQL: unchanged at 167 of 501 fields and 1 of 19 mutations;
  - values: 144,543 of 156,704 matched before, 144,673 of 156,672 after, with 11,010 not implemented (from 11,172), 396 fixable and 593 nothing to fix (both unchanged), and 0 unexplained;
  - `org-users`: 92.2% before, 92.3% after;
  - the total stays at 75.5%, 0 unexplained;
  - not MET.
  - Recomputed after rebasing onto main (066, 070, 075 and review fixes): REST 68 of 139 implemented (60 before), GraphQL 231 of 501 fields and 1 of 19 mutations; values 145,842 of 156,500 matched (145,712 of 156,532 before), 9,559 not implemented, 396 fixable, 703 nothing to fix, 0 unexplained; `org-users` 93.2%, total 76.5%; not MET.
- **Checks.**
  - `RecordingVersion` was not bumped: it is still 7.
  - `mise run verify` passes gen, `golangci-lint fmt`, `go mod tidy`, golangci-lint (0 issues) and oxfmt.
  - The machine was shared, with a load average of 50 to 75. Under that load, the agreement shards and `cmd/github-twin` hit `go test`'s 10-minute timeout. Run again with `-timeout 45m`, all of them passed, `TestGhCLI` included.
  - `mise run check` passes, and `mise run fidelity` exits 0.

For later cards:

- Cards 068, 069, 075, 076 and 079: check `Domain.Blocked` in each new write's rule, as [domain: blocks](../../docs/domain.md#blocks) lists. The collaborator and invitation events already refuse a blocked user, with `ErrInvalid` and `ErrBlocked`. Card 075's `repos/add-collaborator` now maps it to a 422 "User is blocked" (believed; added when rebasing onto 075), and a block also cancels the invitations a blocked admin collaborator sent, as `CollaboratorRemoved` does. Teams (card 070) need no rule, since a team's members are active members, who can't be blocked; card 076's invitations and the other believed interplays are in [block effects extras](../backlog/block-effects-extras.md).
- Card 066 touches `orgproj`'s schema and `Domain`. This card adds its own files and only one line each to `schema.go`, `module.go`, `bump.go` and `state.go`'s `Payloads` and `New`.
