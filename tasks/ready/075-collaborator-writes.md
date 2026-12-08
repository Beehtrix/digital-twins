# 075: Collaborators and repository invitations: writes

Depends on: 072

Needs test org: to record `update-invitation` and `decline-invitation-for-authenticated-user`, and all six in `2026-03-10`. `org-writes.sh` has them ("charlie invited to the repository, declines; invited again, the owner changes and cancels the invitation"), not yet run; the flagged `charlie` may not be able to accept or decline, so mark recordings from it as such.

## Goal

Collaborators can be added, changed and removed, and repository invitations made, changed, cancelled, accepted and declined, through REST, as the command handlers that append the events the reads already show.

## Context

- Recorded in `2022-11-28` only: `repos/add-collaborator` (`org-reads`, `git-rest`, `issues`, `issues-rest`, `issues-graphql`), `repos/remove-collaborator`, `repos/delete-invitation` and `repos/accept-invitation-for-authenticated-user` (`org-reads`). Unrecorded: `repos/update-invitation`, `repos/decline-invitation-for-authenticated-user`.
- Events exist: `CollaboratorInvited`, `CollaboratorInvitationAccepted`, `CollaboratorInvitationRemoved`, `CollaboratorAdded`, `CollaboratorPermissionChanged`, `CollaboratorRemoved`.
- `docs/raw-captures.md#card-049-progress`: on GitHub, a repeated invite answers 201 with the existing invitation, and cancelling twice answers 204 both times.
- GitHub's rules (believed where unrecorded): adding an organisation member to an organisation repository adds them directly (204, no invitation); a non-member gets an invitation (201); changing the permission of an existing collaborator answers 204; an invitation expires after 7 days (a visibility rule on the clock, not a job).
- The read parts of backlog `record-rest-organisation` (deleted by card 065) named these confirmations.

## In scope

- `repos/add-collaborator`, `repos/remove-collaborator`, `repos/update-invitation`, `repos/delete-invitation`, `repos/accept-invitation-for-authenticated-user`, `repos/decline-invitation-for-authenticated-user`: permission (admin on the repository; the invitee for accept and decline), validation and error shapes, idempotence as recorded, invitation expiry, and the events each appends. A decline needs a new event or a reason on `CollaboratorInvitationRemoved`; say which.
- `WriteEffects` lines, so `org-reads`' recorded writes replay as writes.
- The agreement suite reads each change back through GraphQL's collaborator and invitation fields (card 065).

## Out of scope

- Organisation invitations and membership (card 076). Collaborators through teams (card 077).

## Done when

- [ ] The six operations are implemented; the four recorded ones replay as writes and match `org-reads`.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
