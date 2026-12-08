# 076: Organisation membership and invitation writes

Depends on: 065, 075

Needs test org: for every recording here. The invitation lifecycle hit GitHub's limit of 50 invitation-type changes per organisation per 24 hours on 2026-12-03, and the personas that would have made it cheap are on hold ([new-personas](../backlog/new-personas.md)). `org-writes.sh` records only the refusals; the lifecycle has to be spread over days or done with `charlie` alone.

## Goal

An organisation's membership can be changed through the API: invitations made and cancelled, roles set, members and outside collaborators removed or converted, public membership set and removed, and an invitation accepted, with GitHub's invitation rate limit modelled.

## Context

- No recording. `org-writes.sh` has "a member's role: owner role given and taken back, a member can't, an unknown user and a bad role are refused", "public membership set by its member, refused for another, removed", and "invitations: only the refusals", plus GraphQL's `removeOutsideCollaborator` for a user who isn't one.
- `docs/raw-captures.md#card-049-progress`: the rate limit's answers were 403 "You have exceeded the organization invitation rate limit of 50 per 24 hours" on create, and 422 "Over invitation rate limit" on a re-invite; a repeated invite answers 201 with the existing invitation; cancelling twice answers 204.
- Events exist: `MemberInvited`, `InvitationAccepted`, `MemberRoleChanged`, `MembershipPublicised`, `MembershipConcealed`, `MemberRemoved`. [Membership](../../docs/domain.md#membership).

## In scope

- `orgs/create-invitation` (by user ID or email, role, team IDs from card 070 if done, else "not implemented" for `team_ids`), `orgs/cancel-invitation`, `orgs/set-membership-for-user` (invite a non-member, or change a member's role; the last owner can't be demoted), `orgs/remove-member`, `orgs/remove-membership-for-user`, `orgs/update-membership-for-authenticated-user` (accept: `state: active`), `orgs/set-public-membership-for-authenticated-user`, `orgs/remove-public-membership-for-authenticated-user`, `orgs/remove-outside-collaborator`, `orgs/convert-member-to-outside-collaborator`, and GraphQL `removeOutsideCollaborator`.
- Removing a member removes their repository access through the organisation, their team memberships and their forks of private repositories (GitHub's documented rule, believed), as derived state.
- The invitation rate limit: a count of invitation-type changes per organisation over a sliding 24 hours on the simulated clock, with the two recorded answers, configurable through `/_twin/` for tests (default 50), documented in [rate limits](../../docs/rate-limits.md).
- Failed invitations (an expired one; `orgs/list-failed-invitations` from card 065 shows them).
- `WriteEffects` lines; the lab drops the membership acts the replay now sends.

## Out of scope

- Enterprise-managed users, SAML and SCIM. Organisation roles beyond the predefined ones.

## Done when

- [ ] The ten REST operations and `removeOutsideCollaborator` are implemented, believed, with tests through the twin and the agreement suite reading changes back.
- [ ] The invitation rate limit is modelled with its recorded answers.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
