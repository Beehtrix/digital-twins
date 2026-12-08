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

- [ ] The eight operations are implemented (the four reads matching `org-users`), with the effects tested in the twin.
- [ ] This card's share of milestone 1's divergences is fixed or declared, no new unexplained divergence appears, and `mise run verify` passes.
