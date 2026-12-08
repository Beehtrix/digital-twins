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

- [ ] The eight operations and `changeUserStatus` are implemented, believed, with the status fields in `fields.txt` and the agreement suite.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
