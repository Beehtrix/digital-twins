# 047: Domain scopes and what 100% means

Depends on: none

## Goal

Each milestone in [milestones.md](../milestones.md) has a written, countable scope: the REST operations (by operationId, both API versions), GraphQL types, fields and mutations, and git transports it covers, what is out because the Free test org can't record it, and how its fidelity is scored. So capture cards 049 to 051 know exactly what to record, and "100%" is a number, not a feeling.

## Context

Jack decided on 2026-12-03 to take one domain at a time to 100%, reads and writes, in this order: organisations and users, issues, the git database, pull requests. Actions, packages and the rest come later and aren't scoped here.

GitHub's REST categories are big (in the 2022-11-28 description: orgs 129 operations, users 55, repos 74, issues 66, git 13, pulls 39, reactions 15, teams 32), and many subcategories can't be recorded on a Free org (attestations, network configurations, rulesets on private repos, enterprise features). The existing domain docs ([domain.md](../../docs/domain.md), [domain-pull-requests.md](../../docs/domain-pull-requests.md)) model a subset of each.

Captures can only be made on Jack's personal machine, so each capture card must cover its whole scope in one pass. This card is offline and can be done anywhere; it should be done before card 049 is run.

## In scope

- One doc, `docs/milestones-scope.md` (or a section per milestone in the domain docs, linked from it): per milestone, the subcategories and operations in scope, each marked in, out (with the reason: plan, enterprise, not a consumer surface) or later.
- The viewers each operation is checked as (anonymous, owner, member with write, read-only member, outside collaborator, non-member, flagged, reader App, writer App), and the error cases worth recording (404, 403, 422 shapes, validation).
- How a milestone is scored: which recordings count, and what "100%" allows (declared divergences that are GitHub's own nondeterminism, "nothing to fix" causes). Whether `mise run fidelity` needs a per-milestone total, and if so a small change to print it.
- Fill in the scope and definition columns of [milestones.md](../milestones.md).

## Out of scope

- Capturing anything (cards 049 to 051).
- Implementing anything.

## Done when

- [ ] Every operation in the in-scope REST subcategories of the four milestones is listed as in, out or later, with a reason for out.
- [ ] Each milestone's "100%" is defined so an agent can tell whether it's met from `mise run fidelity`.
