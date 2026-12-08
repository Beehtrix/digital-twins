# 080: Profile, keys, social accounts, email and status writes

Depends on: 067, 068, 072

Needs test org: to record every write here. `org-writes.sh` doesn't have them yet: add a block (as `alpha`, restoring the profile after) and say so in the Outcome. Adding a key or social account to a persona is harmless; mark any recording from `charlie` as flagged.

## Goal

A user can change their own profile, keys, social accounts, email visibility and status through the API: eight REST operations and `changeUserStatus`, with `UserStatus` in GraphQL.

## Context

- Unrecorded: `users/update-authenticated`, `users/set-primary-email-visibility-for-authenticated-user`, `users/create-public-ssh-key-for-authenticated-user`, `users/delete-public-ssh-key-for-authenticated-user`, `users/create-ssh-signing-key-for-authenticated-user`, `users/delete-ssh-signing-key-for-authenticated-user`, `users/add-social-account-for-authenticated-user`, `users/delete-social-account-for-authenticated-user`; GraphQL `changeUserStatus`.
- Events exist for the profile (`UserProfileChanged`); card 068 adds keys and social accounts; card 067 the emails.
- [Milestone scopes](../../docs/milestones-scope.md#milestone-1-organisations-and-users): adding and deleting emails are out (mail to addresses the lab doesn't control).

## In scope

- The eight operations: each the viewer's own (`self`), scopes as the docs say (`user`, `write:public_key`, `write:ssh_signing_key`), validation (a malformed key, a duplicate key, a key used as another kind: 422 shapes from the docs), and `WriteEffects` lines.
- User status: an event `user_status_changed` (emoji, message, `limitedAvailability`, `expiresAt` as a visibility rule on the clock, organisation scope), `changeUserStatus`, `User.status`, `UserStatus*`, `UserStatusConnection` and `Edge`, `Organization.memberStatuses`.
- `updated_at` on the user for each change (believed until recorded).

## Out of scope

- Adding and deleting emails (out). GPG keys (later).

## Done when

- [x] The eight operations and `changeUserStatus` are implemented, believed, with the status fields in `fields.txt` and the agreement suite.
- [x] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.

## Outcome

Done 2026-12-09, offline from `captures/` and the specs. Nothing recorded a profile write, so every write, refusal and effect is believed, labelled `believed` in the code.

- **Model** (`internal/eventlog/orgdomain`).
  - New: `user_email_visibility_set` (`{login, visibility}`: the user's own primary address made `public` or `private`; no primary address is `ErrReference`) and `user_status_changed` (`{login, emoji, message, limited_availability, expires_at, org}`, replacing the status; one with no emoji, message or limited availability clears it and may name no organisation or expiry; a message over 80 characters, or an organisation the user isn't an active member of, is `ErrInvalid`; an unknown organisation `ErrReference`). The domain now keeps each user's primary address.
  - Changed: `social_account_added` and `social_account_removed` carry `urls` (a list) instead of `url`, since REST's writes take several at once and the pattern is one write, one event. None twice in a list, at most four in all. The seeds were regenerated (`mise run -f gen`).
- **Projection.** A `user_statuses` table (one per user; a clearing event, or one already expired, deletes it; otherwise expiry is hidden by `projection.ReadNow`). `social_accounts` gains `ord` (seq × 4 + place) so accounts added together keep their order. Bumps: both new events bump nothing (believed); keys and social accounts keep card 068's bumps.
- **New SQL reads** (`read_profile.go`), none using `ViewerJoin`:
  - `Status` is keyed off the user. A status limited to an organisation is shown to the user, or else through `seesConcealedMembers`, which binds `AccessKey`.
  - `MemberStatuses` is keyed off the organisation (`requireOrg`) and `seesConcealedMembers` (which binds `AccessKey`): public members and public statuses only, unless the viewer sees concealed members.
  - `StatusByID` looks up the status's user by ID and then goes through `Status`.
- **REST** (`service_profile_write.go`, both versions; [REST organisation: profile writes](../../docs/rest-organisation.md#profile-writes)). The eight operations, each the viewer's own (`selfWriter`: the write gate, then `requireScope`, a 404 without it). The bot is `refused` in `botWrites`, `accepted_permissions.txt` marks them permissionless, and `accepted_scopes.txt` has the docs' scopes. Conservative choices:
  - `PATCH /user` appends only what differs, and nothing if nothing does. A public `email` must be a verified address (422; checked in REST only, as the seeds set profile emails before addresses). It answers `GET /user`'s shape. `private-user` stays `unserved` in `fields.txt`, so `X-Twin-Omitted-Fields` doesn't list the plan fields (questionable).
  - A key without `title` is 501, because GitHub's default title isn't known. `gen/trim.go` now strips `pattern` from request bodies so a malformed key gets the handler's 422 and not ogen's 400. The key creates send `Location`. `write.go`'s JSON body handling now covers DELETE, because `DELETE /user/social_accounts` has a body.
  - Unlinking a URL that isn't linked is a 422 (the docs name no answer).
- **GraphQL.** `changeUserStatus` (`mutation_profile.go`; `user` scope, the bot refused in `mutationWrites`), `User.status`, `Organization.memberStatuses` (in `needMembers` for installations), `UserStatus` (node prefix `US_`, believed), `UserStatusConnection` and `Edge`. `emojiHTML` isn't served. `fields.txt` gains the block.
- **Replay and agreement.**
  - `WriteEffects` gains nine lines. The lab's mojombo profile act moved from `org-users`' chapter into the setup (`mojomboProfile`), because `user_profile_changed` is now a write's event and an act of it in a chapter would be left out of the replay.
  - `TestProfileWritesReadBackAcrossAPIs` sends all eight REST writes and `changeUserStatus`, and compares the user, viewer, public key and social account entities after each.
  - The bump test gains the two event types, and `change.go`'s social events use `urls`.
  - `gqlUnmatched` gains `User.status` and `Organization.memberStatuses` (GraphQL only, tested in `internal/github/graphql`). No `restUnmatched` line was added.
  - **Selection, sampling and skips are unchanged:** the card adds a standalone write test, bump cases and two `gqlUnmatched` lines, and no entity, column, shard, sampler or skip. mutants: run by the orchestrator after merge.
- **Tests.** Domain: `TestRejectedProfileEvents` and `TestProfileRules`, plus profile steps in the story. Projection: `TestStatuses`, `TestSocialAccountsAddedAtOnce` and `TestEmailVisibility`, plus the orgproj story. REST: `TestProfileUpdate`, `TestEmailVisibilityWrite`, `TestKeyWrites` and `TestSocialAccountWrites`. GraphQL: `TestChangeUserStatus`.
- **Recording tool.** `org-writes.sh` gains `profile_pass`, which runs in both versions as `alpha` and saves her profile and email visibility first. `restore_profile` restores them after each pass and from the EXIT trap. A GraphQL `changeUserStatus` block follows. charlie's reads of alpha's org-limited status are flagged. The key writes need alpha's token refreshed with `admin:public_key,admin:ssh_signing_key,user`. **The block is not run: there is no test org on this machine.**
- **Fidelity** (`mise run fidelity`, exit 0), milestone 1 after rebasing onto main at 079:
  - before: REST 131 of 139, GraphQL 357 of 501 fields, 18 of 19 mutations;
  - after: REST 139 of 139 (recorded 93 and 84), GraphQL 376 of 501 fields, 19 of 19 mutations;
  - values unchanged (no scenario records these writes): 155,492 compared, 154,213 matched, 8 not implemented, 420 fixable, 851 nothing to fix, 0 unexplained;
  - `org-users` 99.2%, total 78.2%, 0 unexplained;
  - not MET.
- **Checks.** `mise run check` ran once: every test passed, and lint found 8 issues. They were fixed, and `golangci-lint` then reported 0 issues on the changed packages. `mise run verify` passes. `mise run fidelity` exits 0.
